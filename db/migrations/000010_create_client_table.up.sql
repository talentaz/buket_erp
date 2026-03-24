CREATE TABLE IF NOT EXISTS clients (
    id SERIAL PRIMARY KEY,
    name text COLLATE pg_catalog."default" DEFAULT ''::text,
    phone text COLLATE pg_catalog."default" DEFAULT ''::text,
    address text COLLATE pg_catalog."default" DEFAULT ''::text,
    floor text COLLATE pg_catalog."default" DEFAULT ''::text,
    flat_number text COLLATE pg_catalog."default" DEFAULT ''::text,
    birth_day timestamp without time zone DEFAULT '1970-01-01 00:00:01'::timestamp without time zone,
    active boolean DEFAULT true,
    sale integer DEFAULT 0,
    "limit" integer DEFAULT 0,
    bill integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    entrance text COLLATE pg_catalog."default" DEFAULT ''::text,
    comment text COLLATE pg_catalog."default",
    client_type_id integer,
    is_deleted boolean DEFAULT false,
    CONSTRAINT clients_pkey PRIMARY KEY (id)
);