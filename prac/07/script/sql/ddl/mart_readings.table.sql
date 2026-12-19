-- Локальная таблица витрины показаний на кластере.
--
-- Витрина показаний — новая для курса: семинар 6 строил витрины по счетам
-- и оплатам, а здесь — денормализованные показания счётчиков: к месячному
-- показанию приклеены адрес объекта и модель счётчика, чтобы аналитика
-- и BI читали одну плоскую таблицу без джойнов.
--
-- Наполняет витрину DAG energosbyt_mart (Apache Airflow): расписание,
-- ретраи и логи — у оркестратора, а не в ручных батчах. Витрина детальная:
-- одна строка = одно показание за месяц, агрегации делает BI-слой на лету.
CREATE TABLE IF NOT EXISTS energosbyt.mart_readings ON CLUSTER energosbyt (
    reading_month Date,                 -- месяц, за который передано показание
    realty_id UInt64,                   -- идентификатор объекта недвижимости
    address String,                     -- адрес объекта (dim_realty)
    realty_number String,               -- номер квартиры (dim_realty)
    realty_type LowCardinality(String),  -- тип объекта: flat / nrcp
    gauge_name LowCardinality(String),  -- модель счётчика (dim_gauges)
    day_kw UInt32,                      -- показание за дневное время, кВт·ч
    night_kw UInt32                     -- показание за ночное время, кВт·ч
) ENGINE = ReplicatedMergeTree('/clickhouse/tables/{shard}/mart_readings', '{replica}')
PARTITION BY toYYYYMM(reading_month)
ORDER BY (reading_month, realty_id);
