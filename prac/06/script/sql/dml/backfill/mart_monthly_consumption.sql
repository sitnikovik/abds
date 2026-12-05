-- Догрузка истории в витрину mart_monthly_consumption (батч).
--
-- MV в витрине видит только новые вставки, а датасеты были загружены в fact_invoice
-- до создания витрины — эту историю MV не видел. Поэтому историю догоняем батчем.
--
-- Ловушка двойного счёта: батч идёт сразу в витрину, а не через факт.
-- Если вставить историю в fact_invoice ещё раз, MV сработал бы на каждой строке
-- и записал бы их в витрину, а потом батч записал бы их второй раз — витрина
-- удвоилась бы. Прямая вставка в витрину MV не касается: MV слушает только факт.
--
-- GLOBAL в джойнах: запрос разлетается по шардам, и каждый шард джойнит локальный
-- факт. GLOBAL раздаёт справочники на шарды временными таблицами; без него
-- ClickHouse запрещает джойн двух Distributed-таблиц
-- (distributed_product_mode = deny).
--
-- insert_distributed_sync: без него вставка в Distributed уходит в фоновый режим,
-- и count() сразу после батча покажет промежуточное число. Синхронно — батч
-- завершается, когда все шарды подтвердили запись.
INSERT INTO energosbyt.mart_monthly_consumption_dist
SETTINGS insert_distributed_sync = 1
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
FROM energosbyt.fact_invoice_dist AS f
GLOBAL LEFT JOIN energosbyt.dim_realty_dist AS r ON r.id = f.realty_id
GLOBAL LEFT JOIN energosbyt.dim_tariffs_dist AS t
    ON t.id = f.tariff_id AND t.valid_from <= f.created_at AND f.created_at < t.valid_to;
