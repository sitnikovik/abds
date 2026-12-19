-- Лечение фейл-демо: убирает показания объекта, которого нет в справочнике.
--
-- realty_id 999999 отсутствует в dim_realty: строка-сирота сидит в факте,
-- витрина пересобирается вместе с ней, а проверка качества в DAG краснеет
-- на «показаниях без объекта».
--
-- Почему мутация, а не DELETE: легковесный DELETE через Distributed-обёртку
-- ClickHouse не поддерживает. ON CLUSTER разносит команду на все узлы,
-- mutations_sync = 2 ждёт применения на репликах каждого шарда:
-- когда команда вернулась, строки нет нигде.
ALTER TABLE energosbyt.fact_meter_readings ON CLUSTER energosbyt
DELETE WHERE realty_id = 999999 SETTINGS mutations_sync = 2;
