"""Ночная пересборка витрины показаний «Энергосбыт».

Показания копятся в кластере: поток грузит Kafka (семинар 5). Витрины
на семинаре 6 наполнялись через materialized view: новая вставка в факт
автоматически денормализуется.
Но MV видит только новые вставки, не умеет пересобирать витрину заново,
а расписания, логов и ретраев у него нет.
Airflow пересобирает витрину mart_readings каждую ночь:
витрина — снимок, который всегда актуален, и каждый прогон виден в UI.
"""

from datetime import datetime, timedelta
from zoneinfo import ZoneInfo

import clickhouse_connect
from airflow.exceptions import AirflowException
from airflow.sdk import dag, task
from airflow.sdk.bases.hook import BaseHook

# Connection с реквизитами ClickHouse: заведён через `airflow connections import`
# и виден в UI (Admin → Connections). Код DAG паролей не хранит.
CONN_ID = "energosbyt_ch"

# Расписание считаем по Москве.
TIMEZONE = ZoneInfo("Europe/Moscow")


def ch_client():
    """Клиент ClickHouse из реквизитов connection-а Airflow."""
    conn = BaseHook.get_connection(CONN_ID)
    # Поля connection-а опциональны.
    # Если админ завёл connection без хоста или порта, задача падает
    # с понятной ошибкой, а не таймаутом.
    if conn.host is None or conn.port is None:
        raise AirflowException(
            f"connection «{CONN_ID}» задан не полностью: host={conn.host}, port={conn.port}"
        )
    return clickhouse_connect.get_client(
        host=conn.host,
        port=conn.port,
        username=conn.login or "default",
        password=conn.password or "",
        database=conn.schema or "energosbyt",
    )


@dag(
    # Идентификатор DAG'а в Airflow.
    # По этому имени будем его находить в UI и обращаться, например, в sh-скриптах.
    dag_id="energosbyt_mart",
    # Краткое описание того, что делает DAG.
    description="Ночная пересборка витрины показаний «Энергосбыт»",
    # Расписание запуска в формате crontab-строки
    schedule="0 2 * * *",
    # Якорь истории прогонов start_date — фиксированная дата, намеренно.
    #
    # Файл DAG-а перечитывается каждые ~30 секунд:
    # «плывущий» start_date (now()) сдвигал бы окно расписания на каждом парсинге
    # и ломал бы догон истории.
    #
    # «Начать с текущего момента» выражается не здесь, а через catchup=False.
    start_date=datetime(2026, 12, 1, tzinfo=TIMEZONE),
    # catchup определяет, нужно ли "догонять" состояние
    # и запустить все пропущеные прогоны от start_date.
    catchup=False,
    # Можно запустить только один.
    #
    # Чтобы прогоны не накладывались друг на друга: витрина — снимок,
    # её пересобирают целиком, двое параллельно только мешают друг другу.
    max_active_runs=1,
    # Cловарь общих параметров, который передаётся во все задачи внутри него,
    # чтобы не дублировать настройки.
    default_args={
        "retries": 2,
        "retry_delay": timedelta(seconds=15),
    },
)
def energosbyt_mart():

    @task
    def refresh_mart() -> int:
        """Пересобирает витрину mart_readings целиком и возвращает число строк.

        Витрина — снимок факта показаний, а не журнал событий:
        сначала очищаем её на кластере, потом заливаем показания заново —
        с адресами объектов и моделями счётчиков.

        TRUNCATE ON CLUSTER выполняется на всех узлах синхронно:
        когда команда вернулась, витрина пуста везде, и вставка
        не гоняется с очисткой. GLOBAL в джойнах — правило батчей
        семинара 6: запрос разлетается по шардам, и без GLOBAL ClickHouse
        запрещает джойн двух Distributed-таблиц. insert_quorum = 2 —
        вставка ждёт обе реплики шарда: без кворума чтение сразу после
        вставки может попасть на отстающую реплику и потерять строки.
        """
        client = ch_client()
        client.command(
            "TRUNCATE TABLE energosbyt.mart_readings ON CLUSTER energosbyt",
        )
        client.command(
            "INSERT INTO energosbyt.mart_readings_dist "
            "SETTINGS insert_distributed_sync = 1, insert_quorum = 2 "
            "SELECT "
            "r.reading_month, "
            "r.realty_id, "
            "d.address, "
            "d.number, "
            "d.type, "
            "g.name AS gauge_name, "
            "r.day_kw, "
            "r.night_kw "
            "FROM energosbyt.fact_meter_readings_dist AS r "
            "GLOBAL LEFT JOIN energosbyt.dim_realty_dist AS d ON d.id = r.realty_id "
            "GLOBAL LEFT JOIN energosbyt.dim_gauges_dist AS g ON g.id = r.gauge_id"
        )
        rows = client.query(
            "SELECT count() FROM energosbyt.mart_readings_dist"
        ).result_rows[0][0]
        client.close()
        print(f"витрина mart_readings пересобрана: {rows} строк")
        return rows

    @task
    def validate_mart(mart_rows) -> dict:
        """Проверяет пересобранную витрину и возвращает счётчики проблем.

        Две проверки:

        * показания без объекта — строке витрины не нашлось адреса (LEFT JOIN промахнулся):
          прислали показания объекта, которого нет в справочнике;
        * витрина отстала от факта — строк в витрине меньше (или больше), чем показаний в факте.

        Любая проблема валит задачу: прогон краснеет, счётчики видны в логе.
        """
        client = ch_client()
        orphans = client.query(
            "SELECT count() FROM energosbyt.mart_readings_dist WHERE address = ''"
        ).result_rows[0][0]
        fact_rows = client.query(
            "SELECT count() FROM energosbyt.fact_meter_readings_dist"
        ).result_rows[0][0]
        client.close()
        bad = {
            "orphan_readings": orphans,
            "fact_rows": fact_rows,
            "mart_rows": mart_rows,
        }
        print(f"витрина: {mart_rows} строк, проблем качества: {bad}")
        if orphans > 0 or fact_rows != mart_rows:
            raise AirflowException(f"плохая витрина mart_readings: {bad}")
        return bad

    @task
    def notify(mart_rows, bad) -> None:
        """Печатает сводку — на проде, она улетала бы дежурному в мессенджер."""
        print("=" * 48)
        print("Ночная витрина показаний «Энергосбыта» готова")
        print(f"  строк в витрине:     {mart_rows}")
        print(f"  показаний в факте:   {bad['fact_rows']}")
        print(f"  показаний-сирот:    {bad['orphan_readings']}")
        print("=" * 48)

    # Зависимости вытекают из потока данных: каждая задача получает на вход
    # результаты тех, кого должна дождаться.
    mart_rows = refresh_mart()
    bad = validate_mart(mart_rows)
    notify(mart_rows, bad)


energosbyt_mart()
