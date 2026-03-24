CREATE TABLE IF NOT EXISTS order_bouquets (
    id SERIAL PRIMARY KEY,
    name text COLLATE pg_catalog."default" DEFAULT ''::text,
    count integer DEFAULT 0,
    place text COLLATE pg_catalog."default" DEFAULT ''::text,
    order_id integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    done boolean DEFAULT false,
    CONSTRAINT order_bouquets_pkey PRIMARY KEY (id),
    CONSTRAINT order_bouquets_order_id_fkey FOREIGN KEY (order_id)
        REFERENCES public.orders (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
);