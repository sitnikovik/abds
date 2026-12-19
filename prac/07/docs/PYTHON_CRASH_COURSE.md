# Python: ликбез перед первым DAG

> [!TIP]
> Этот документ будет полезен этим людям,
> кто пришёл из Go, Java или другого ЯП и с Python раньше не работал.

### Где в семинаре нужен Python

| Где исполняется | Что именно | Что нужно поставить |
| --- | --- | --- |
| Контейнер `energosbyt_airflow` | сам DAG (`dags/*.py`) | ничего: всё уже внутри образа |
| Ваш ноутбук | генераторы датасетов (`make setup`) | любой Python 3.10+, только стандартная библиотека |
| Ваш ноутбук (опционально) | подсказки IDE по коду DAG | `make venv` — окружение `.venv` |

### Установка Python

Python — интерпретируемый язык: без сборки и компиляции, сохранили файл —
код уже исполняется.

- **macOS:** `brew install python`
- **Windows:** установщик с [python.org](https://www.python.org/downloads/) →
на первом экране отметьте галочку **Add python.exe to PATH**
- **Linux:** обычно уже есть.

Проверка — в терминале должно ответить `Python 3.1x.x`:

```sh
python3 --version   # macOS и Linux
python --version    # Windows
```

> [!CAUTION]
> На Windows команды `python3` нет — там `python` или лаунчер `py`.
> Если `make setup` ругается на `python3: command not found`,
> укажите интерпретатор цели через переменную:
>
> ```sh
> make setup PYTHON=py   # Windows: py — официальный лаунчер Python
> ```

## Что такое venv и зачем он

В Go зависимости проекта живут в `go.mod`, в Java — в `pom.xml`,
а глобально на машину ставится только тулчейн.
В Python исторически наоборот: `pip install`
по умолчанию кладёт пакеты в общий каталог интерпретатора
— как если бы `go get` сваливал модули всех проектов в одну кучу.

> [!IMPORTANT]
> Два проекта с разными версиями одной библиотеки ломают друг друга.

**venv** (virtual environment) — копия интерпретатора со своим набором пакетов и зависимостей,
живущая в папке проекта.

**Аналогии с другими ЯП:**

| Python | Go | Java |
| --- | --- | --- |
| `pip` — ставит пакеты из PyPI | `go get` | Maven Central |
| `requirements.txt` — список зависимостей | `go.mod` | `pom.xml` |
| `.venv/` — изолированное окружение проекта | module cache | локальный репозиторий проекта |

Механика — три команды:

```sh
python3 -m venv .venv              # создать окружение (папка .venv)
source .venv/bin/activate          # активация venv: python и pip теперь используются из него
pip install -r requirements.txt    # пакеты ставятся только внутрь .venv
```

> [!IMPORTANT]
> На Windows скрипт активации лежит в `.venv\Scripts\`.

Активация меняет режим терминала, `deactivate` — возвращает как было.

> [!TIP]
> Активировать не обязательно. IDE и make умеют указывать на `.venv` напрямую.

**Наш вариант:**

`make venv` делает всё сразу — создаёт `prac/07/.venv` и ставит версии из [requirements.txt](../requirements.txt).

> [!TIP]
> Это окружение, по большому счёту, **только для подсказок в IDE**, не для запуска.

**Выбираем окружение в IDE:**

VS Code просит не папку, а **файл интерпретатора** внутри неё (Cmd+Shift+P → **Python: Select Interpreter** →
**Enter interpreter path...**):

```text
prac/07/.venv/bin/python           # macOS и Linux
prac/07\.venv\Scripts\python.exe   # Windows
```
