CREATE TABLE IF NOT EXISTS bill_histories (
    id SERIAL PRIMARY KEY,
    client_id integer NOT NULL,
    bill numeric NOT NULL,
    created_at timestamp without time zone DEFAULT now(),
    payment_id integer,
    CONSTRAINT bill_histories_pkey PRIMARY KEY (id),
    CONSTRAINT bill_histories_client_id_fkey FOREIGN KEY (client_id)
        REFERENCES public.clients (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
        NOT VALID
);