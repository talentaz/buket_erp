CREATE TABLE IF NOT EXISTS payments (
    id SERIAL PRIMARY KEY,
    bouquet_id integer DEFAULT 0,
    amount integer DEFAULT 0,
    client_id integer,
    comment text COLLATE pg_catalog."default" DEFAULT ''::text,
    created_by_id integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    payment_type_id integer,
    is_refund boolean DEFAULT false,
    store_id integer DEFAULT 1,
    payment_type_before_refund integer,
    bank_order_id text COLLATE pg_catalog."default",
    close_payment boolean,
    CONSTRAINT payments_pkey PRIMARY KEY (id),
    CONSTRAINT payment_type_id_fkey FOREIGN KEY (payment_type_id)
        REFERENCES public.payment_types (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION,
    CONSTRAINT payments_client_id_fkey FOREIGN KEY (client_id)
        REFERENCES public.clients (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION,
    CONSTRAINT payments_created_by_id_fkey FOREIGN KEY (created_by_id)
        REFERENCES public.users (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
);