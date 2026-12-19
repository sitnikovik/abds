# Образ Apache Airflow для семинара «Энергосбыта».
#
# Версия 3.x совпадает с курсовой работой (term/logging): студенты встречают
# ту же версию Airflow на семинаре и в курсовом проекте.
FROM apache/airflow:3.1.0

# Драйвер ClickHouse: задачи DAG ходят в ClickHouse по HTTP (порт 8123).
#
# Версия зафиксирована: clickhouse-connect нестабилен между минорными релизами,
# а на семинаре важна воспроизводимость (та же версия, что в образе Superset
# семинара 6).
USER airflow
RUN pip install --no-cache-dir "clickhouse-connect==0.8.8"

USER root
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh
USER airflow

ENTRYPOINT ["/entrypoint.sh"]
