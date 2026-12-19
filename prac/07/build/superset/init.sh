#!/bin/bash
# Скрипт инициализации Superset с поддержкой ClickHouse.
# Выполняется ВНУТРИ контейнера при каждом запуске (ENTRYPOINT образа).
#
# Первый запуск: обновляет схему БД, создаёт админа (admin/admin)
# и инициализирует Superset. Дальнейшие запуски пропускают инициализацию:
# SQLite-БД живёт в томе /app/superset_home и переживает перезапуск.

set -e

echo "=== Инициализация Superset ==="

# Проверка, нужна ли инициализация (если БД уже существует, пропускаем)
if [ ! -f "$SUPERSET_HOME/superset.db" ]; then
    echo "Первый запуск - инициализация БД..."

    # Обновление схемы БД
    echo "Обновление базы данных..."
    superset db upgrade

    # Создание администратора
    echo "Создание администратора..."
    superset fab create-admin \
        --username admin \
        --firstname Admin \
        --lastname User \
        --email admin@superset.com \
        --password admin

    # Инициализация ролей и разрешений
    echo "Инициализация Superset..."
    superset init

    echo "=== Инициализация завершена ==="
else
    echo "БД уже существует, пропускаем инициализацию"
fi

echo "Запуск Superset на порту 8088..."
echo "Доступ: http://localhost:8088 (admin/admin)"
echo "ClickHouse: clickhousedb://default@energosbyt_ch1:8123/energosbyt?prefer_column_name_to_alias=1"

# Запуск сервера
exec superset run -h 0.0.0.0 -p 8088
