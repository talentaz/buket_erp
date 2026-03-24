CREATE TABLE IF NOT EXISTS order_statuses (
    id SERIAL PRIMARY KEY,
    name text COLLATE pg_catalog."default",
    code text COLLATE pg_catalog."default",
    color text COLLATE pg_catalog."default",
    active boolean NOT NULL DEFAULT true,
    CONSTRAINT order_statuses_pkey PRIMARY KEY (id)
);