CREATE TABLE IF NOT EXISTS bank_payments (
    order_id integer NOT NULL,
    order_number integer,
    bank_order_id text COLLATE pg_catalog."default",
    status boolean DEFAULT false,
    created_at timestamp with time zone DEFAULT now(),
    bank_url text COLLATE pg_catalog."default",
    CONSTRAINT bank_payment_pkey PRIMARY KEY (order_id)
);