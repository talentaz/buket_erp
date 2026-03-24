CREATE TABLE IF NOT EXISTS purchase_goods (
    id SERIAL PRIMARY KEY,
    purchase_id integer DEFAULT 0,
    old_price integer DEFAULT 0,
    new_price integer DEFAULT 0,
    old_stock double precision DEFAULT (0)::double precision,
    new_stock double precision DEFAULT (0)::double precision,
    good_id integer DEFAULT 0,
    CONSTRAINT purchase_goods_pkey PRIMARY KEY (id),
    CONSTRAINT purchase_goods_good_id_fkey FOREIGN KEY (good_id)
        REFERENCES public.goods (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION,
    CONSTRAINT purchase_goods_purchase_id_fkey FOREIGN KEY (purchase_id)
        REFERENCES public.purchases (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
);