CREATE TABLE IF NOT EXISTS auth_porviders (
    id           SMALLINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    provider     TEXT UNIQUE,
    identifier   SMALLINT UNIQUE
);
