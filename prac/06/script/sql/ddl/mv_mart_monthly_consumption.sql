-- Материализованное представление витрины «Месячное потребление».
--
-- Наполняет витрину новыми данными: каждая вставка в локальную fact_invoice
-- (через Distributed-обёртку вставка попадает на один узел шарда) срабатывает как триггер
-- — MV на этом узле денормализует строку и пишет её в витрину.
-- Репликация витрины внутри шарда идёт через ReplicatedMergeTree, как у фактов.
--
-- Джойны:
--   dim_realty — локальный справочник: факты и справочник шардированы согласованно
--   (fact_invoice по realty_id, dim_realty по id), поэтому строка объекта лежит
--   на том же шарде, что и строки его счетов;
--   dim_tariffs — Distributed-обёртка: тарифов всего два, локально на большинстве
--   шардов их нет, поэтому версию тарифа ищем по всему кластеру.
--
-- Важно: MV видит только НОВЫЕ вставки.
-- История, загруженная в fact_invoice до создания витрины в неё не попадёт — её догоняет батч:
-- script/sql/dml/backfill/mart_monthly_consumption.sql.
CREATE MATERIALIZED VIEW IF NOT EXISTS energosbyt.mv_mart_monthly_consumption ON CLUSTER energosbyt
TO energosbyt.mart_monthly_consumption
AS
SELECT
    toStartOfMonth(f.created_at) AS month,
    f.realty_id,
    r.address AS address,
    r.type AS realty_type,
    r.number AS realty_number,
    concat(r.address, ', ', if(r.number = '', 'нежилое', 'кв. ' || r.number)) AS realty_label,
    r.square AS square,
    t.name AS tariff_name,
    f.day_kw,
    f.night_kw,
    f.price / 100 AS price_rub
FROM energosbyt.fact_invoice AS f
LEFT JOIN energosbyt.dim_realty AS r ON r.id = f.realty_id
LEFT JOIN energosbyt.dim_tariffs_dist AS t
    ON t.id = f.tariff_id AND t.valid_from <= f.created_at AND f.created_at < t.valid_to;
