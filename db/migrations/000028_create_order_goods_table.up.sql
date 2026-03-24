CREATE TABLE IF NOT EXISTS order_goods (
    id SERIAL PRIMARY KEY,
    good_id integer DEFAULT 0,
    count integer DEFAULT 0,
    order_id integer DEFAULT 0,
    synced_bouquet_id integer DEFAULT 0,
    place text COLLATE pg_catalog."default" DEFAULT ''::text,
    done boolean DEFAULT false,
    is_back_charge boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    
    CONSTRAINT order_goods_order_id_fkey FOREIGN KEY (order_id)
        REFERENCES public.orders (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION,

    CONSTRAINT order_goods_good_id_fkey FOREIGN KEY (good_id)    
        REFERENCES public.goods (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION,

    CONSTRAINT order_goods_synced_bouquet_id_fkey FOREIGN KEY (synced_bouquet_id)    
        REFERENCES public.bouquets (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
);
