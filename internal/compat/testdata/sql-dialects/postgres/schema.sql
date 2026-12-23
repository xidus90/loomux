CREATE TABLE app.customers (
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    region_id integer REFERENCES regions (id),
    CONSTRAINT region_known NOT NULL region_id NO INHERIT
);

CREATE FUNCTION app.touch() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE app.customers SET region_id = 1 WHERE region_id IS NULL;
    RETURN NEW;
END
$$;

CREATE TRIGGER customers_touch
AFTER INSERT OR UPDATE ON app.customers
FOR EACH ROW EXECUTE FUNCTION app.touch();
