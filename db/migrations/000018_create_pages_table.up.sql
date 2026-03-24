CREATE TABLE IF NOT EXISTS pages (
    id SERIAL PRIMARY KEY,
    name text COLLATE pg_catalog."default",
    url text COLLATE pg_catalog."default",
    active boolean DEFAULT true,
    created_at timestamp without time zone,
    CONSTRAINT pages_pkey PRIMARY KEY (id)
);