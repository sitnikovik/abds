# Образ Apache Superset с драйвером ClickHouse.
#
# В стандартном образе Superset коннектора к ClickHouse нет — в отличие от PostgreSQL,
# ClickHouse не поддерживается «из коробки». Драйвер clickhouse-connect регистрирует
# SQLAlchemy-диалект clickhousedb://, через который Superset ходит в ClickHouse
# по HTTP (порт 8123).
FROM apache/superset:6.1.0

# Драйвер ClickHouse для Superset.
#
# Версия зафиксирована: clickhouse-connect нестабилен между минорными релизами,
# а на семинаре важна воспроизводимость.
#
# Superset в образе живёт в uv-окружении /app/.venv (без pip внутри),
# поэтому драйвер ставим через uv в Python этого окружения.
# Обычный `pip install` сюда не годится: он положит пакет в системный Python,
# из которого Superset не работает.
USER root
RUN uv pip install --python /app/.venv/bin/python --no-cache-dir clickhouse-connect==0.8.8

# Скрипт инициализации: создаёт БД и админа при первом запуске, затем поднимает сервер.
COPY init.sh /app/superset-init.sh
RUN chmod +x /app/superset-init.sh

USER superset
ENTRYPOINT ["/bin/bash", "/app/superset-init.sh"]
