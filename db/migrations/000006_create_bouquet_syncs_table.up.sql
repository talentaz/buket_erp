CREATE TABLE IF NOT EXISTS bouquet_syncs (
    id SERIAL PRIMARY KEY,
    bouquet_id integer,
    bit_element_id integer,
    bit_category_id integer[],
    sync_is_active boolean DEFAULT false,
    sort integer,
    bouquet_name text COLLATE pg_catalog."default",
    stock double precision,
    path text COLLATE pg_catalog."default",
    b24_bouquet_show_active boolean DEFAULT false,
    CONSTRAINT bouquet_syncs_pkey PRIMARY KEY (id),
    CONSTRAINT bouquet_sync_bouquet_id_fkey FOREIGN KEY (bouquet_id)
        REFERENCES public.bouquets (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
        NOT VALID
);