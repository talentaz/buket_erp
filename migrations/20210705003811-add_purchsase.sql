-- +migrate Up
create table if not exists "purchases"
(
    id             serial primary key,
    operation_type text      DEFAULT '',
    client_id      integer   DEFAULT 0,
    user_id        integer   DEFAULT 0,
    revaluation    integer   DEFAULT 0,
    is_deleted     bool      DEFAULT FALSE,
    arrival        integer   DEFAULT 0,
    amount         integer   DEFAULT 0,
    created_at     timestamp DEFAULT now(),
    foreign key (client_id) references clients (id),
    foreign key (user_id) references users (id)
);

create table if not exists "purchase_goods"
(
    id          serial primary key,
    purchase_id integer          DEFAULT 0,
    old_price   integer          DEFAULT 0,
    new_price   integer          DEFAULT 0,
    old_stock   double precision DEFAULT 0::double precision,
    new_stock   double precision DEFAULT 0::double precision,
    good_id     integer          DEFAULT 0,
    foreign key (purchase_id) references purchases (id),
    foreign key (good_id) references goods (id)
);

-- +migrate Down
