CREATE TABLE IF NOT EXISTS field_mappings (
    id SERIAL PRIMARY KEY,
    mapping_field text COLLATE pg_catalog."default",
    sync_code text COLLATE pg_catalog."default",
    store_id integer,
    CONSTRAINT field_mappings_pkey PRIMARY KEY (id)
);