-- +migrate Up

create table if not exists "bouquets"
(
    id                   serial primary key,
    florist_id           integer   DEFAULT null,
    order_id             integer   DEFAULT null,
    client_id            integer   DEFAULT null,
    total_cost           integer   DEFAULT 0,
    decor_percent        integer   DEFAULT 0,
    decor_cost           integer   DEFAULT 0,
    delivery_cost        integer   DEFAULT 0,
    delivery_comment     text      DEFAULT '',
    sale_percent         integer   DEFAULT 0,
    sum_sale             integer   DEFAULT 0,
    sum_decor_additional integer   DEFAULT 0,
    comment              text      DEFAULT '',
    is_active            boolean   DEFAULT true,
    created_by_id        integer   DEFAULT 0,
    created_at           timestamp DEFAULT now(),
    foreign key (florist_id) references users (id),
    foreign key (order_id) references orders (id),
    foreign key (client_id) references clients (id),
    foreign key (created_by_id) references users (id)
);

create table if not exists "bouquet_goods"
(
    id             serial primary key,
    bouquet_id     integer   DEFAULT 0,
    count          integer   DEFAULT 0,
    good_id        integer,
    original_price integer   DEFAULT 0,
    created_at     timestamp DEFAULT now(),
    foreign key (good_id) references goods (id),
    foreign key (bouquet_id) references bouquets (id)
);

create table if not exists "payments"
(
    id            serial primary key,
    payment_type  text      DEFAULT '',
    bouquet_id    integer   DEFAULT 0,
    amount        integer   DEFAULT 0,
    client_id     integer   DEFAULT null,
    comment       text      DEFAULT '',
    created_by_id integer   DEFAULT 0,
    created_at    timestamp DEFAULT now(),
    foreign key (bouquet_id) references bouquets (id),
    foreign key (client_id) references clients (id),
    foreign key (created_by_id) references users (id)
);

-- +migrate Down
