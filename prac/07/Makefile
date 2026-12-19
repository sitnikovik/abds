.PHONY: run \
	rund \
	stop \
	airflow-wait \
	setup \
	schema \
	load-datasets \
	gen-datasets \
	kafka-schema \
	build-streamer \
	streamer-start \
	streamer-stop \
	teardown \
	demo-reset \
	demo-fail \
	demo-fix \
	airflow-reset \
	venv \
	superset-wait

# Интерпретатор Python для локальных скриптов.
# На Windows команды python3 обычно нет: запускайте цели с PYTHON=py.
PYTHON ?= python3

# Запускает проект в фоновом режиме.
run:
	@echo "🐳 🔕 Запускаю проект в фоновом режиме..."
	docker compose up -d --build

# Запускает проект в режиме отладки с просмотром всех логов.
rund:
	@echo "🐳 📣 Запускаю проект..."
	docker compose up --build

# Останавливает проект (контейнеры остаются, данные не теряются).
stop:
	@echo "⏹️  Останавливаю проект..."
	docker compose stop

# Ждёт готовности Airflow.
#
# При первом старте миграции базы занимают до минуты.
airflow-wait:
	@echo "⏳ Ждём готовности Airflow..."
	@until curl -sf http://localhost:8081/healthz >/dev/null 2>&1; do \
		echo "Airflow ещё не готов, жду..."; \
		sleep 5; \
	done
	@echo "✅ Airflow готов: http://localhost:8081 (admin/admin)"

# Ждёт готовности Superset: при первом запуске инициализация занимает 1-2 минуты.
superset-wait:
	@echo "⏳ Ждём готовности Superset..."
	@until curl -sf http://localhost:8088/health >/dev/null 2>&1; do \
		echo "Superset ещё не готов, жду..."; \
		sleep 5; \
	done
	@echo "✅ Superset готов: http://localhost:8088 (admin/admin)"

# Настройка и прогрев системы.
#
# Сгенерирует датасеты, создаст схему БД на кластере и загрузит данные в таблицы.
# Работает с чистого клона: датасеты генерируются локально на Python.
setup: gen-datasets schema load-datasets

# Полная очистка перед семинаром: данные и Airflow с нуля.
#
# Airflow, сознательно, пересоздаётся ПЕРВЫМ.
# Контейнеры стартуют и мигрируют в фоне, пока make пересобирает данные на кластере.
# Так целиком занимает меньше времени.
# В конце убеждаемся, что миграции завершились.
demo-reset: airflow-reset .up-airflow teardown setup airflow-wait
	@echo "✅ Демо готово: данные загружены, Airflow чист, DAG на паузе."
	@echo "   Снимите паузу в UI — и Airflow сам отработает последнюю ночь."

# Поднимает контейнеры Airflow после airflow-reset.
.up-airflow:
	@docker compose up -d energosbyt_airflow energosbyt_airflow_db

# Готовит фейл-демо: Добавляем показания объекта, которого нет в справочнике.
demo-fail:
	@echo "🚨 Добавляем показания объекта, которого нет..."
	@./script/sh/run_sql.sh \
		script/sql/dml/demo/orphan_reading.sql
	@echo "Готово. Запустит DAG energosbyt_mart: задача validate_mart найдёт сироту"

# Лечение фейл-демо: убирает показания объекта, которого нет, мутацией.
demo-fix:
	@echo "🩹 Убираем показания объекта, которого нет..."
	@./script/sh/run_sql.sh \
		script/sql/dml/demo/orphan_fix.sql
	@echo "Готово. Clear refresh_mart в UI: витрина пересоберётся из чистого факта"

# Создаёт схему реплицируемого кластера.
schema:
	@echo "Создаём таблицы на кластере..."
	@./script/sh/run_sql.sh \
		script/sql/ddl/dim_gauges.table.sql \
		script/sql/ddl/dim_realty.table.sql \
		script/sql/ddl/dim_tariff.table.sql \
		script/sql/ddl/dim_users.table.sql \
		script/sql/ddl/fact_gauge_bindings.table.sql \
		script/sql/ddl/fact_invoice.table.sql \
		script/sql/ddl/fact_meter_readings.table.sql \
		script/sql/ddl/fact_payments.table.sql \
		script/sql/ddl/dim_gauges.dist.table.sql \
		script/sql/ddl/dim_realty.dist.table.sql \
		script/sql/ddl/dim_tariff.dist.table.sql \
		script/sql/ddl/dim_users.dist.table.sql \
		script/sql/ddl/fact_gauge_bindings.dist.table.sql \
		script/sql/ddl/fact_invoice.dist.table.sql \
		script/sql/ddl/fact_meter_readings.dist.table.sql \
		script/sql/ddl/fact_payments.dist.table.sql \
		script/sql/ddl/mart_readings.table.sql \
		script/sql/ddl/mart_readings.dist.table.sql

# Генерирует большие датасеты в data/.
gen-datasets:
	@mkdir -p data
	@$(PYTHON) script/py/gen_dim_users.py > data/dim_users.dataset.csv
	@$(PYTHON) script/py/gen_energosbyt.py

# Создаёт таблицу Kafka и материализованное представление.
kafka-schema:
	@echo "Создаём Kafka интеграцию..."
	@./script/sh/run_sql.sh \
		script/sql/ddl/kafka_gauge_readings.table.sql \
		script/sql/ddl/mv_kafka_to_meter_readings.sql

# Загружает датасеты во все таблицы через Distributed-обёртки.
# Данные размазываются по шардам и реплицируются внутри шарда.
load-datasets:
	@for t in dim_users dim_realty dim_gauges dim_tariffs fact_gauge_bindings fact_meter_readings fact_invoice fact_payments; do \
		echo "Загружаем $$t..."; \
		docker exec -i energosbyt_ch1 clickhouse-client --user default --database energosbyt \
			--query "$$(cat script/sql/dml/load/$$t.sql)" < data/$$t.dataset.csv || exit 1; \
	done
	@echo "Проверяем распределение фактов по шардам..."
	@docker exec energosbyt_ch1 clickhouse-client --user default --database energosbyt \
		--query "SELECT _shard_num, n FROM cluster('energosbyt', view(SELECT hostName() AS host, count() AS n FROM energosbyt.fact_invoice)) ORDER BY _shard_num"

# Полный сброс Airflow 
# (база метаданных и логи создаются заново).
airflow-reset:
	@echo "♻️  Сбрасываю Airflow (база метаданных и логи будут пересозданы)..."
	@docker compose rm -sf energosbyt_airflow energosbyt_airflow_db
	@rm -rf volume/airflow volume/airflow-db
	@mkdir -p volume/airflow volume/airflow-db

# Локальное виртуальное окружение Python.
venv:
	@$(PYTHON) -m venv .venv
	@.venv/bin/pip install --no-cache-dir --no-deps --ignore-requires-python \
		apache-airflow-core==3.1.0 apache-airflow-task-sdk==1.1.0
	@.venv/bin/pip install --no-cache-dir clickhouse-connect==0.8.8
	@echo "✅ Окружение .venv готово. В VS Code: Python: Select Interpreter →"
	@echo "   Enter interpreter path... → prac/07/.venv/bin/python"

# Очистка системы.
#
# Удаляет все таблицы на кластере, чистит Keeper и сбрасывает очередь Kafka.
# Порядок важен: rmr в Keeper выполняется последним, иначе отстающая фоновая
# очистка DROP TABLE удалит пути, которые успел создать повторный make schema.
teardown: .drop-ch .drop-wait .drop-kafka .drop-keeper

# Удаляет таблицы на кластере.
.drop-ch:
	@echo "Удаляем таблицы на кластере..."
	@./script/sh/run_sql.sh \
		script/sql/dml/drop_all.sql

# Сбрасывает очередь Kafka: удаляет топик gauges и consumer group.
#
# Топик пересоздастся автоматически при первом сообщении стримера,
# поэтому чтение всегда начинается с чистой очереди без накопленного lag.
.drop-kafka:
	@echo "Сбрасываем очередь Kafka (топик gauges и consumer group)..."
	@docker exec energosbyt_kafka kafka-topics --bootstrap-server localhost:9092 --delete --topic gauges >/dev/null 2>&1 || true
	@docker exec energosbyt_kafka kafka-consumer-groups --bootstrap-server localhost:9092 --delete --group clickhouse_reader >/dev/null 2>&1 || true

# Чистит дерево таблиц в Keeper: без этого повторный schema ловит REPLICA_ALREADY_EXISTS.
.drop-keeper:
	@echo "Чистим дерево таблиц в Keeper..."
	@./script/sh/drop-keeper.sh

# Ждёт, пока DDL-очередь опустеет на всех узлах.
.drop-wait:
	@echo "Ждём опустошения DDL-очереди..."
	@./script/sh/wait-ddl-queue.sh

# Собирает бинарь стримера локально в bin/
build-streamer:
	@echo "🔨 Собираем стример..."
	@mkdir -p bin
	@cd app/energosbyt && go build -o ../../bin/streamer ./cmd/streamer
	@echo "✅ Бинарь собран: bin/streamer"

# Запускает стример показаний (отправка в Kafka).
streamer-start:
	@echo "🚀 Запускаем стример показаний..."
	@echo "⏳ Ждём готовности Kafka..."
	@until docker exec energosbyt_kafka kafka-topics --bootstrap-server localhost:9092 --list >/dev/null 2>&1; do \
		echo "Kafka ещё не готова, жду..."; \
		sleep 2; \
	done
	@echo "✅ Kafka готова"
	@echo "⏳ Ждём готовности ClickHouse..."
	@until docker exec energosbyt_ch1 clickhouse-client --query "SELECT 1" >/dev/null 2>&1; do \
		echo "ClickHouse ещё не готов, жду..."; \
		sleep 2; \
	done
	@echo "✅ ClickHouse готов"
	docker compose --profile manual up -d energosbyt_streamer

# Останавливает стример.
streamer-stop:
	@echo "⏹️  Останавливаем стример..."
	docker compose stop energosbyt_streamer
