CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    cost text COLLATE pg_catalog."default" DEFAULT 0,
    pre_payment integer DEFAULT 0,
    pay_channel text COLLATE pg_catalog."default" DEFAULT ''::text,
    already_paid boolean DEFAULT false,
    client_id integer,
    user_id integer NOT NULL,
    comment text COLLATE pg_catalog."default" DEFAULT ''::text,
    created_at timestamp without time zone DEFAULT now(),
    date timestamp without time zone DEFAULT '1970-01-01 00:00:01'::timestamp without time zone,
    delivery_time text COLLATE pg_catalog."default" DEFAULT ''::text,
    times_of_day text COLLATE pg_catalog."default" DEFAULT ''::text,
    incognito boolean DEFAULT false,
    is_recipient_client boolean DEFAULT false,
    recipient_id integer,
    delivery_cost integer DEFAULT 0,
    addressee_name text COLLATE pg_catalog."default" DEFAULT ''::text,
    addressee_phone text COLLATE pg_catalog."default" DEFAULT ''::text,
    address text COLLATE pg_catalog."default" DEFAULT ''::text,
    entrance text COLLATE pg_catalog."default" DEFAULT ''::text,
    flat text COLLATE pg_catalog."default" DEFAULT ''::text,
    floor text COLLATE pg_catalog."default" DEFAULT ''::text,
    coordinates text COLLATE pg_catalog."default" DEFAULT ''::text,
    payment_type_id integer,
    is_printed boolean DEFAULT false,
    bit_order_id integer,
    courier_id integer,
    is_photo boolean DEFAULT false,
    is_phone_call boolean DEFAULT false,
    order_status_id integer,
    order_source_ids integer[],
    delivery_type_id integer,
    total_cost_comment text COLLATE pg_catalog."default",
    is_reserved boolean DEFAULT false,
    store_id integer DEFAULT 1,
    delivery_comment text COLLATE pg_catalog."default",
    client_name text COLLATE pg_catalog."default",
    client_phone text COLLATE pg_catalog."default",
    client_type_id integer,
    CONSTRAINT orders_pkey PRIMARY KEY (id),
    CONSTRAINT orders_store_id_fkey FOREIGN KEY (store_id)
        REFERENCES public.stores (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
        NOT VALID,
    CONSTRAINT orders_user_id_fkey FOREIGN KEY (user_id)
        REFERENCES public.users (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
);