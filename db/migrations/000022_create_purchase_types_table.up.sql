CREATE TABLE IF NOT EXISTS purchase_types (
    id SERIAL PRIMARY KEY,
    name text COLLATE pg_catalog."default",
    code text COLLATE pg_catalog."default",
    active boolean DEFAULT true,
    CONSTRAINT purchase_types_pkey PRIMARY KEY (id)
);