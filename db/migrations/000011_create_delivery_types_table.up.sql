CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name text COLLATE pg_catalog."default",
    code text COLLATE pg_catalog."default",
    active boolean DEFAULT true,
    CONSTRAINT delivery_types_pkey PRIMARY KEY (id)
);