CREATE TABLE IF NOT EXISTS bouquet_goods (
    id SERIAL PRIMARY KEY,
    bouquet_id integer DEFAULT 0,
    count double precision DEFAULT 0,
    good_id integer,
    original_price integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    CONSTRAINT bouquet_goods_pkey PRIMARY KEY (id),
    CONSTRAINT bouquet_goods_bouquet_id_fkey FOREIGN KEY (bouquet_id)
        REFERENCES public.bouquets (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION,
    CONSTRAINT bouquet_goods_good_id_fkey FOREIGN KEY (good_id)
        REFERENCES public.goods (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
);