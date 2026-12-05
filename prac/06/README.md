# Семинар 6

Тема: витрины данных и Apache Superset.

Кластер ClickHouse из прошлых семинаров хранит «сырые» факты:
показания, счета, оплаты.
Руководству нужны не сырые таблицы, а готовые ответы, например,
сколько потребили за месяц, кто платит, а кто копит долг.

Витрина данных — плоская денормализованная таблица «под один аналитический кейс»,
а [Apache Superset](https://superset.apache.org/) — BI-инструмент, который рисует по витринам дашборды без кода.

```text
┌────────────────────────────── ClickHouse-кластер ───────────────────────────────┐
│                                                                                 │
│  dim_realty, dim_tariffs…     fact_invoice, fact_meter_readings, fact_payments  │
│  (справочники)                (сырые факты, Replicated + Distributed)           │
│         └────────────┬──────────────┘                                           │
│                      ▼                                                          │
│              mart_*  (витрины: денормализованные, под аналитику)                │
└────────────────────────────────────┬────────────────────────────────────────────┘
                                     │ SQLAlchemy (clickhouse-connect)
                                     ▼
                          Apache Superset — чарты и дашборды
```

## С чего начать

### Запуск

**Запуск контейнеров:**

```sh
make run
```

Поднимается кластер из 6 узлов ClickHouse (3 шарда по 2 реплики), ClickHouse Keeper,
Kafka, Prometheus, Grafana и **Apache Superset** — BI-слой этого семинара.

> Стек вместе со Superset требует ~6–8 ГБ памяти, выделенной Docker Desktop.
> Первый запуск Superset инициализирует БД и админа 1–2 минуты — проверьте готовность:
>
> ```sh
> make superset-wait
> ```

**Apache Superset развёрнут на** http://localhost:8088 (admin/admin)

### Настройка и прогрев

**Полная настройка:**

```sh
make setup
```

Сгенерирует датасеты, создаст схему БД на кластере и загрузит данные в таблицы.
Работает с чистого клона репозитория.

Если потребуется выполнить шаги настройки отдельно,
как в семинарах [prac/04](/prac/04/) и [prac/05](/prac/05/):
`make schema`, `make gen-datasets`, `make load-datasets`.

## Подключаем ClickHouse к Superset

В отличие от PostgreSQL, коннектора к ClickHouse в Superset **нет из коробки** —
нужен Python-драйвер.
Он уже добавлен в наш образ: см. [build/superset/Dockerfile](./build/superset/Dockerfile)
(устанавливает `clickhouse-connect`, который регистрирует SQLAlchemy-диалект
`clickhousedb://`).

1. Откройте http://localhost:8088 и войдите под **admin/admin**.
2. **Settings → Database Connections → + Database**.
3. В списке выберите **ClickHouse Connect** (появляется только при установленном драйвере).
4. Заполните:

   | Поле | Значение |
   | --- | --- |
   | HOST | `energosbyt_ch1` |
   | PORT | `8123` |
   | DATABASE | `energosbyt` |
   | USERNAME | `default` |
   | PASSWORD | *(пусто)* |

5. Раскройте **Advanced → Other** и добавьте к SQLAlchemy URI параметр
   `prefer_column_name_to_alias=1`:

   ```plaintext
   clickhousedb://default@energosbyt_ch1:8123/energosbyt?prefer_column_name_to_alias=1
   ```

   (если заполняли форму, в поле будет URI вида `clickhousedb+connect://…` —
   просто допишите к нему суффикс `?prefer_column_name_to_alias=1`);

6. **Test Connection** → **Connect**.

Подключаемся к одному узлу ch1, но читаем весь кластер: Superset не знает про шарды —
он видит обычные SQL-таблицы, а Distributed-обёртки `*_dist` сами собирают данные
со всех узлов.

**Зачем `?prefer_column_name_to_alias=1`.**

Это хак для работы чарта с ClickHouse, когда на оси Х размещаем время.
Superset называет временную ось чарта
алиасом с именем колонки: `dateTrunc('MONTH', toDateTime(month)) AS month`.
В ClickHouse алиас затеняет одноимённую колонку, и GROUP BY перестаёт совпадать
с `SELECT` и запрос падает с ошибкой. Настройка говорит
ClickHouse «в GROUP BY/ORDER BY идентификатор разрешать в колонку, а не в алиас».

Суффикс в URI **обязателен**:
драйвер `clickhouse-connect` отправляет собственное
значение этой настройки в каждом запросе, поэтому включить её только на стороне
ClickHouse недостаточно — она должна быть прямо в URI подключения.

## Демо-витрина «Месячное потребление»

Витрина `mart_monthly_consumption` — плоская таблица «месяц × объект»:
к каждому счёту приклеены адрес, площадь, тип объекта, тариф
и готовая подпись `realty_label` («адрес, кв. N» или «адрес, нежилое»),
чтобы оси BI-чартов строились по одной колонке без склеек на лету.

Создаётся за три шага:

```sh
make demo-mart
```

Что делает цель (SQL — в [script/sql/](/prac/06/script/sql)):

1. **Таблица витрины** — [mart_monthly_consumption.table.sql](/prac/06/script/sql/ddl/mart_monthly_consumption.table.sql):
   `ReplicatedMergeTree` на кластере + [Distributed-обёртка](/prac/06/script/sql/ddl/mart_monthly_consumption.dist.table.sql);
2. **Материализованное представление** — [mv_mart_monthly_consumption.sql](/prac/06/script/sql/ddl/mv_mart_monthly_consumption.sql):
   каждая новая вставка в `fact_invoice` автоматически денормализуется и падает в витрину.
   Факты и справочники шардированы согласованно (по `realty_id` / `id`), поэтому
   объект джойнится локально на своём шарде; исключение — маленький справочник
   тарифов: он не ко-лоцирован с фактами, поэтому подтягивается через
   `dim_tariffs_dist`.
3. **Батч-догрузка истории** — [backfill](/prac/06/script/sql/dml/backfill/mart_monthly_consumption.sql):
   MV видит только новые вставки, а датасеты уже загружены, поэтому историю
   досыпаем прямо в витрину одним `INSERT … SELECT`. Обратите внимание на
   `GLOBAL LEFT JOIN`: запрос разлетается по шардам, и `GLOBAL` раздаёт справочники
   на шарды временными таблицами — без него ClickHouse запрещает джойн двух
   Distributed-таблиц.

Проверьте витрину в **SQL Lab** (меню **SQL → SQL Lab**):

```sql
SELECT count() FROM mart_monthly_consumption_dist;   -- столько же строк, сколько счетов
SELECT * FROM mart_monthly_consumption_dist LIMIT 10; -- атрибуты заполнены
```

**Убедитесь, что MV живой:** вставьте синтетический счёт за ноябрь 2026 прямо в факт
(запрос 9 из [script/sql/demo/06.datamarts.sql](/prac/06/script/sql/demo/06.datamarts.sql))
и повторите `SELECT count()` — витрина вырастет без всякого батча.

## Задание

Группы распределяются по **двум темам** — каждая становится командой аналитики
со своим бизнес-кейсом: витрина в ClickHouse и дашборд в Superset.

- [Общие правила и варианты](tasks/)
- [01. Аналитика трендов потребления](tasks/01/)
- [02. Аналитика платежей и дебиторки](tasks/02/)

Работа — групповая (витрину и SQL проектируете вместе), сдача —
**индивидуальная**: каждый поднимает стек у себя и в конце занятия присылает
скрин своего дашборда и SQL витрины в чат звонка.

Демо-витрина из показа **в задании не участвует**: собирать её у себя не
обязательно — можно сразу строить свою. Если хотите иметь образец под рукой —
`make demo-mart`.

## Стример (для любопытных)

Демо и задания работают на статичных датасетах 2019–2026, и обе темы строят
витрины на счетах и оплатах — стример для них не нужен. Если хочется
воспроизвести живой поток семинара 5 — новые показания будут автоматически
попадать в `fact_meter_readings`:

```sh
make kafka-schema
make streamer-start
```

## Конфиги

Все конфиги лежат в [configs/](/prac/06/configs) и монтируются контейнерам через `docker-compose.yml`.

**ClickHouse — [configs/clickhouse/](/prac/06/configs/clickhouse):**

- [remote-servers.xml](/prac/06/configs/clickhouse/remote-servers.xml) — топология кластера
  `energosbyt` (3 шарда по 2 реплики) и подключение к трём узлам ClickHouse Keeper;
- [macros/1.xml … 6.xml](/prac/06/configs/clickhouse/macros) — макросы каждого узла ch1…ch6;
- [prometheus.xml](/prac/06/configs/clickhouse/prometheus.xml) — встроенный экспортер метрик.

**ClickHouse Keeper — [configs/keeper/](/prac/06/configs/keeper):** конфиги трёх узлов (raft-кворум).

**Prometheus — [configs/prometheus/prometheus.yml](/prac/06/configs/prometheus/prometheus.yml):**
собирает метрики со всех узлов ClickHouse и Keeper каждые 5 секунд.

**Grafana — [configs/grafana/](/prac/06/configs/grafana):** автоподключение Prometheus
и дашборд метрик кластера.

**Superset — [build/superset/](/prac/06/build/superset):**

- [Dockerfile](/prac/06/build/superset/Dockerfile) — образ `apache/superset:6.1.0`
  с драйвером `clickhouse-connect` (диалект `clickhousedb://`);
- [init.sh](/prac/06/build/superset/init.sh) — при первом запуске создаёт БД
  и админа (admin/admin), дальше просто поднимает сервер.

**Kafka — [docker-compose.yml](/prac/06/docker-compose.yml):** брокер в режиме KRaft,
Kafka UI на порту 8080, экспортер метрик для Prometheus.

**Стример — [app/energosbyt/streamer.yml](/prac/06/app/energosbyt/streamer.yml):**
подключение к ClickHouse и Kafka-брокеру (подробности — README семинара 5).

## SQL

Все скрипты смотрите в [script/sql/](/prac/06/script/sql).

Скрипты витрины:

- [mart_monthly_consumption.table.sql](/prac/06/script/sql/ddl/mart_monthly_consumption.table.sql) — таблица витрины;
- [mart_monthly_consumption.dist.table.sql](/prac/06/script/sql/ddl/mart_monthly_consumption.dist.table.sql) — Distributed-обёртка;
- [mv_mart_monthly_consumption.sql](/prac/06/script/sql/ddl/mv_mart_monthly_consumption.sql) — MV на новые вставки;
- [backfill/mart_monthly_consumption.sql](/prac/06/script/sql/dml/backfill/mart_monthly_consumption.sql) — догрузка истории.

Демо вживую — в [script/sql/demo/](/prac/06/script/sql/demo): запросы чартов
демо-дашборда и живая проверка MV ([06.datamarts.sql](/prac/06/script/sql/demo/06.datamarts.sql)).

## Troubleshooting

**Superset не открывается на :8088:**

```sh
# Первая инициализация занимает 1–2 минуты — подождите и проверьте логи
make superset-wait
docker logs -f energosbyt_superset
```

**Test Connection в Superset падает:**

- Стек должен быть поднят: `docker ps | grep energosbyt_ch1`;
- HOST именно `energosbyt_ch1`, а не localhost: Superset ходит по сети Docker,
  localhost внутри контейнера Superset — это сам Superset;
- Драйвер установлен в образе: если меняли Dockerfile — пересоберите
  `docker compose build energosbyt_superset`.

**ClickHouse Connect нет в списке баз данных:** драйвер не установился —
смотрите `docker logs energosbyt_superset` и пересоберите образ.

**Чарты строятся, но пустые:**

- Проверьте витрину в SQL Lab: `SELECT count() FROM <ваша_витрина>_dist`
  (или `mart_monthly_consumption_dist`, если собрали демо);
- Если ноль — батч-догрузка истории не выполнялась: запустите её ещё раз
  (для демо-витрины — `make demo-mart`);
- В чартах агрегируйте метрики (SUM, COUNT), а не «сырые» колонки.

**Line-чарт по месяцам падает с `Code 215 NOT_AN_AGGREGATE`:**

- В подключении нет обязательного суффикса — вернитесь к шагу 5 раздела
  «Подключаем ClickHouse к Superset» и допишите `?prefer_column_name_to_alias=1`
  к URI подключения.

**«Column not found» при вставке Custom SQL в X-Axis:**

- Известная особенность связки: Superset пробует тип adhoc-выражения нулевым
  запросом, а драйвер на нулевых строках не возвращает описание колонок.
  Оси стройте по готовой колонке витрины (`realty_label`) или Calculated
  Column в датасете — правило №5 в [задании](tasks/).

**В списках чартов нет новой колонки витрины:**

- Датасет хранит снимок колонок на момент создания: Datasets → витрина →
  Edit → **Sync columns from source**.

**Полный сброс стека:**

```sh
make teardown
make demo-reset
make demo-mart
```
