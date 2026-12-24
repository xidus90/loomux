CREATE TABLE regions (
    id integer PRIMARY KEY
);

CREATE VIEW all_regions AS
SELECT regions.id
FROM regions;
