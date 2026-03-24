CREATE TABLE IF NOT EXISTS goods (
    id SERIAL PRIMARY KEY,
    name text COLLATE pg_catalog."default" DEFAULT ''::text,
    price integer DEFAULT 0,
    sort_index integer DEFAULT 0,
    stock double precision DEFAULT (0)::double precision,
    is_deleted boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    color text COLLATE pg_catalog."default" DEFAULT ''::text,
    bit_element_id integer,
    bit_category_id integer[],
    sync_is_active boolean DEFAULT false,
    b24_good_show_active boolean DEFAULT false,
    store_id integer DEFAULT 1,
    store_active boolean DEFAULT false,
    CONSTRAINT goods_pkey PRIMARY KEY (id),
    CONSTRAINT goods_store_id_fkey FOREIGN KEY (store_id)
        REFERENCES public.stores (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
        NOT VALID
);