-- Distributed-обёртка витрины mart_monthly_consumption.
--
-- Ключ шардирования realty_id: строки витрины попадают на те же шарды,
-- что и строки fact_invoice, поэтому витрина ко-лоцирована с фактами:
-- MV на каждом узле джойнит локальный факт с локальным справочником.
CREATE TABLE IF NOT EXISTS energosbyt.mart_monthly_consumption_dist ON CLUSTER energosbyt
AS energosbyt.mart_monthly_consumption
ENGINE = Distributed(energosbyt, energosbyt, mart_monthly_consumption, realty_id);
