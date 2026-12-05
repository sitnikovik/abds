-- Демонстрация витрины «Месячное потребление» и Apache Superset.
-- Запросы повторяют чарты демо-дашборда: их же можно выполнять в SQL Lab,
-- чтобы показать, что Superset под капотом генерирует такие же запросы.

-- Состояние витрины: строк столько же, сколько счетов в факте,
-- атрибуты справочников заполнены (пустой address означал бы сломанный джойн).
SELECT
    'mart_monthly_consumption' AS mart,
    count() AS rows,
    countIf(address = '') AS broken_realty_join,
    countIf(tariff_name = '') AS broken_tariff_join,
    countIf(realty_label = '') AS broken_labels,
    min(month) AS first_month,
    max(month) AS last_month
FROM energosbyt.mart_monthly_consumption_dist;

-- Сколько счетов выставили и на какую сумму (Big Number).
SELECT
    count() AS invoices,
    round(sum(price_rub), 2) AS total_rub
FROM energosbyt.mart_monthly_consumption_dist;

-- Сколько оплат собрали (Big Number; оплаты пока в факте, не в витрине).
SELECT round(sum(price) / 100, 2) AS paid_rub
FROM energosbyt.fact_payments_dist;

-- Тренд потребления по месяцам (Line Chart).
SELECT
    month,
    sum(day_kw + night_kw) AS kwh
FROM energosbyt.mart_monthly_consumption_dist
GROUP BY month
ORDER BY month;

-- День против ночи по месяцам (Line Chart, две линии).
SELECT
    month,
    sum(day_kw) AS day_kwh,
    sum(night_kw) AS night_kwh
FROM energosbyt.mart_monthly_consumption_dist
GROUP BY month
ORDER BY month;

-- ТОП-15 объектов по потреблению за последний месяц (Bar Chart).
-- realty_label — готовая подпись из витрины: адрес + «кв. N» / «нежилое».
SELECT
    realty_label,
    sum(day_kw + night_kw) AS kwh
FROM energosbyt.mart_monthly_consumption_dist
WHERE month = (SELECT max(month) FROM energosbyt.mart_monthly_consumption_dist)
GROUP BY realty_label
ORDER BY kwh DESC
LIMIT 15;

-- Текущее потребление по адресам за последний месяц (Table).
SELECT
    address,
    count() AS objects,
    sum(day_kw + night_kw) AS kwh,
    round(sum(price_rub), 2) AS rub
FROM energosbyt.mart_monthly_consumption_dist
WHERE month = (SELECT max(month) FROM energosbyt.mart_monthly_consumption_dist)
GROUP BY address
ORDER BY kwh DESC;

-- Доля дневного и ночного потребления (Pie Chart).
SELECT
    'день' AS part,
    sum(day_kw) AS kwh
FROM energosbyt.mart_monthly_consumption_dist
UNION ALL
SELECT
    'ночь' AS part,
    sum(night_kw) AS kwh
FROM energosbyt.mart_monthly_consumption_dist;

-- Живая проверка MV: вставим синтетический счёт за ноябрь 2026 прямо в факт.
-- Объект 42 существует в dim_realty, тариф 1 действует до 2099 года.
-- Затем повторно выполните запрос 1 или посмотрите на дашборде:
-- витрина выросла на одну строку без всякого батча, строка с месяцем
-- 2026-11-01 прилетела с заполненными address и tariff_name.
INSERT INTO energosbyt.fact_invoice_dist
    (realty_id, user_id, tariff_id, gauge_id, day_kw, night_kw, price, deadline, created_at)
VALUES (42, 101, 1, 42, 100, 50, 15500, '2026-12-10', '2026-11-27 10:00:00');

-- Проверяем: ноябрьская строка появилась в витрине через MV.
SELECT *
FROM energosbyt.mart_monthly_consumption_dist
WHERE month = '2026-11-01';
