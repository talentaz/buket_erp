CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name text COLLATE pg_catalog."default" DEFAULT ''::text,
    code text COLLATE pg_catalog."default" DEFAULT ''::text,
    system boolean DEFAULT true,
    deleted_at timestamp without time zone,
    device_ip text COLLATE pg_catalog."default",
    vat text COLLATE pg_catalog."default",
    sort integer,
    client_id integer,
    payment_option integer,
    bank_success_url text COLLATE pg_catalog."default",
    bank_fail_url text COLLATE pg_catalog."default",
    bank_token text COLLATE pg_catalog."default",
    is_close boolean DEFAULT true,
    CONSTRAINT payment_types_pkey PRIMARY KEY (id),
    CONSTRAINT payment_types_code_key UNIQUE (code),
    CONSTRAINT payment_types_name_key UNIQUE (name),
    CONSTRAINT payment_types_client_id_fkey FOREIGN KEY (client_id)
        REFERENCES public.clients (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
        NOT VALID
);