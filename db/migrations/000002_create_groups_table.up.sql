CREATE TABLE IF NOT EXISTS groups (
    id SERIAL PRIMARY KEY,
    name text COLLATE pg_catalog."default" DEFAULT ''::text,
    code text COLLATE pg_catalog."default" DEFAULT ''::text,
    system boolean DEFAULT false,
    page_ids integer[],
    CONSTRAINT groups_pkey PRIMARY KEY (id),
    CONSTRAINT groups_code_key UNIQUE (code),
    CONSTRAINT groups_name_key UNIQUE (name)
);