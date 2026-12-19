-- Distributed-обёртка витрины показаний поверх локальных таблиц на кластере.
-- Ключ шардирования realty_id — ко-лоцирован с фактом показаний
-- и справочником объектов: строка витрины живёт на шарде своего объекта.
CREATE TABLE IF NOT EXISTS energosbyt.mart_readings_dist ON CLUSTER energosbyt
AS energosbyt.mart_readings
ENGINE = Distributed(energosbyt, energosbyt, mart_readings, realty_id);
