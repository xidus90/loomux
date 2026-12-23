CREATE TABLE counters (
    id integer PRIMARY KEY,
    hits integer
);

INSERT INTO counters AS c (id, hits) VALUES (1, 1)
ON CONFLICT (id) DO UPDATE SET hits = c.hits + 1;

CREATE TRIGGER counters_reset AFTER DELETE ON counters
BEGIN
    INSERT OR IGNORE INTO counters (id, hits) VALUES (1, 0);
END;
