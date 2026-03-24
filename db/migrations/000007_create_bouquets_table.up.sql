CREATE TABLE IF NOT EXISTS bouquets (
    id SERIAL PRIMARY KEY,
    florist_id integer,
    order_id integer,
    client_id integer,
    total_cost integer DEFAULT 0,
    decor_percent integer DEFAULT 0,
    decor_cost integer DEFAULT 0,
    delivery_cost integer DEFAULT 0,
    delivery_comment text COLLATE pg_catalog."default" DEFAULT ''::text,
    sale_percent integer DEFAULT 0,
    sum_sale integer DEFAULT 0,
    sum_decor_additional integer DEFAULT 0,
    comment text COLLATE pg_catalog."default" DEFAULT ''::text,
    is_active boolean DEFAULT true,
    created_by_id integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    order_bouquet_id integer,
    bit_element_id integer,
    is_photo boolean DEFAULT false,
    store_id integer DEFAULT 1,
    updated_at timestamp without time zone,
    CONSTRAINT bouquets_pkey PRIMARY KEY (id),
    CONSTRAINT bouquets_client_id_fkey FOREIGN KEY (client_id)
        REFERENCES public.clients (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION,
    CONSTRAINT bouquets_created_by_id_fkey FOREIGN KEY (created_by_id)
        REFERENCES public.users (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION,
    CONSTRAINT bouquets_florist_id_fkey FOREIGN KEY (florist_id)
        REFERENCES public.users (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION,
    CONSTRAINT bouquets_order_id_fkey FOREIGN KEY (order_id)
        REFERENCES public.orders (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION,
    CONSTRAINT bouquets_store_id_fkey FOREIGN KEY (store_id)
        REFERENCES public.stores (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
        NOT VALID
);