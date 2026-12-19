# Свой первый DAG за пять минут

> [!IMPORTANT]
> Прочитайте [ликбез по Python](PYTHON_CRASH_COURSE.md) если не работали с Python ранее

Airflow периодически сканирует папку `dags/`: **любой новый `.py`-файл
с DAG внутри подхватывается сам**, без регистрации и перезапуска.
Создайте `dags/hello_energosbyt.py`:

```python
"""Первый DAG: два шага и одно сообщение в логе."""

from datetime import datetime, timedelta, timezone

from airflow.sdk import dag, task


@dag(
    dag_id="hello_energosbyt",
    schedule=None,
    start_date=datetime(2026, 12, 1, tzinfo=timezone.utc),
    catchup=False,
    default_args={"retries": 1, "retry_delay": timedelta(seconds=10)},
)
def hello_energosbyt():

    @task
    def greeting(name) -> str:
        text = f"Привет, {name}! Это твой первый DAG."
        print(text)
        return text

    @task
    def shout(text) -> None:
        print(text.upper())

    # shout получает результат greeting: зависимость и XCom создаются сами.
    shout(greeting("Энергосбыт"))


hello_energosbyt()
```

Три части файла:

* **`@dag(...)`** — декоратор превращает функцию в описание конвейера:
  `dag_id` (имя в UI), `schedule` (`None` — запуск только по кнопке),
  `start_date`, ретраи. Для Java-разработчика знакомая аналогия —
  аннотация, которая превращает метод в конфигурацию бина;
* **вызов `hello_energosbyt()` внизу обязателен**: Airflow исполняет файл
  при сканировании, как `main()` при импорте. Уберёте вызов — DAG
  не зарегистрируется и не появится в списке;
* **`@task`** — функция становится задачей, а её аргументы — поток данных:
  `shout(greeting(...))` значит «сначала выполни greeting, её результат
  уедет в shout через XCom». Граф зависимостей Airflow рисует сам.

Дальше:

1. Сохраните файл и подождите: **новый файл подхватывается до ~5 минут**
   (правки уже известного DAG-а видны за ~30–60 секунд).
2. Обновите список DAG: появился `hello_energosbyt`. Снимите паузу —
   переключатель слева от имени.
3. **Trigger** → Grid → два зелёных квадрата.
4. Клик по `shout` → лог задачи:

   ```text
   ПРИВЕТ, ЭНЕРГОСБЫТ! ЭТО ТВОЙ ПЕРВЫЙ DAG.
   ```

`print()` в задаче — это её лог, главный инструмент отладки: что напечатали, то и видно в UI.
Ошибку в Python (опечатка, плохой импорт) Airflow покажет как ошибку разбора файла,
и DAG не появится — чините и ждите следующего сканирования.

Поиграли — уберите за собой: удалите файл из `dags/`, а запись и прогоны
сотрите из базы Airflow:

```sh
docker exec energosbyt_airflow airflow dags delete hello_energosbyt -y
```

(тот же смысл имеет кнопка удаления в меню DAG-а в UI; `make airflow-reset`
очищает всё разом).
