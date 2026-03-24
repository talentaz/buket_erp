CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    login VARCHAR(100) NOT NULL,
    password VARCHAR(100) NOT NULL,
    active BOOLEAN DEFAULT true,
    group_id INTEGER NOT NULL DEFAULT nextval('users_group_id_seq'::regclass),
    created_at TIMESTAMP WITHOUT TIME ZONE DEFAULT now(),
    user_settings TEXT DEFAULT '',
    user_sort TEXT DEFAULT '',
    user_filter TEXT DEFAULT '',
    transporting INTEGER,
    coefficient NUMERIC,
    CONSTRAINT users_login_key UNIQUE (login),
    CONSTRAINT users_group_id_fkey FOREIGN KEY (group_id)
        REFERENCES public.groups (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
);