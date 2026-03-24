CREATE TABLE IF NOT EXISTS change_history (
    id SERIAL PRIMARY KEY,
    change_contents text COLLATE pg_catalog."default",
    updated_by integer NOT NULL,
    type text COLLATE pg_catalog."default" NOT NULL,
    biz_id integer,
    updated_at timestamp without time zone DEFAULT now(),
    CONSTRAINT change_history_pkey PRIMARY KEY (id)
);