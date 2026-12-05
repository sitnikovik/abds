-- Локальная таблица витрины «Месячное потребление» на кластере.
--
-- Витрина денормализует факты счетов: к месячному счёту приклеены атрибуты
-- объекта недвижимости и тарифа, поэтому дашборды читают одну плоскую таблицу
-- без джойнов со справочниками.
--
-- Витрина детальная: одна строка = один счёт. Агрегации (суммы, тренды, топы)
-- делает BI-слой (Superset) на лету — так витрину не нужно перестраивать
-- под каждый новый график.
CREATE TABLE IF NOT EXISTS energosbyt.mart_monthly_consumption ON CLUSTER energosbyt (
    month Date,                          -- месяц, за который выставлен счёт
    realty_id UInt64,                    -- идентификатор объекта недвижимости
    address String,                      -- адрес объекта (dim_realty)
    realty_type LowCardinality(String),  -- тип объекта: flat / nrcp
    realty_number String,                -- номер квартиры
    realty_label String,                 -- готовая подпись объекта для осей BI-чартов: адрес + кв./нежилое
    square UInt32,                       -- площадь объекта, кв. м
    tariff_name LowCardinality(String),  -- название тарифа (dim_tariffs, версия на дату счёта)
    day_kw UInt32,                       -- потребление за дневное время, кВт·ч
    night_kw UInt32,                     -- потребление за ночное время, кВт·ч
    price_rub Float64                    -- сумма счёта в рублях (в факте — копейки)
) ENGINE = ReplicatedMergeTree('/clickhouse/tables/{shard}/mart_monthly_consumption', '{replica}')
PARTITION BY toYYYYMM(month)
ORDER BY (month, realty_id);
