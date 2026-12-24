CREATE MATERIALIZED VIEW app.busy AS
WITH recent AS (
    SELECT customers.id
    FROM app.customers
)

SELECT recent.id
FROM recent
UNION ALL
SELECT all_regions.id
FROM all_regions;
