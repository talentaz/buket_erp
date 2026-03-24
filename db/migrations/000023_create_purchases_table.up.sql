CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    client_id integer DEFAULT 0,
    user_id integer DEFAULT 0,
    revaluation double precision DEFAULT 0,
    is_deleted boolean DEFAULT false,
    arrival double precision DEFAULT 0,
    amount double precision DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    purchase_type_id integer,
    markup numeric DEFAULT 0,
    CONSTRAINT purchases_pkey PRIMARY KEY (id),
    CONSTRAINT purchases_client_id_fkey FOREIGN KEY (client_id)
        REFERENCES public.clients (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION,
    CONSTRAINT purchases_user_id_fkey FOREIGN KEY (user_id)
        REFERENCES public.users (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
);