CREATE TABLE IF NOT EXISTS client_types (
    id SERIAL PRIMARY KEY,
    name text COLLATE pg_catalog."default",
    code text COLLATE pg_catalog."default",
    active boolean DEFAULT true,
    CONSTRAINT client_types_pkey PRIMARY KEY (id)
);