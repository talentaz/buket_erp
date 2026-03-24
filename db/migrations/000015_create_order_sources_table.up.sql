CREATE TABLE IF NOT EXISTS order_sources (
    id SERIAL PRIMARY KEY,
    name text COLLATE pg_catalog."default",
    code text COLLATE pg_catalog."default",
    active boolean DEFAULT true,
    CONSTRAINT order_sources_pkey PRIMARY KEY (id)
);