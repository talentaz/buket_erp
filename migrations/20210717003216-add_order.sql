-- +migrate Up

create table if not exists "orders"
(
    id                  serial primary key,
    order_source        text      DEFAULT '',
    delivery_type       text      DEFAULT '',
    status              text      DEFAULT '',
    cost                int       DEFAULT 0,
    pre_payment         int       DEFAULT 0,
    pay_channel         text      DEFAULT '',
    already_paid        bool      DEFAULT false,
    client_id           int not null,
    user_id             int not null,
    comment             text      DEFAULT '',
    created_at          timestamp DEFAULT now(),
    date                timestamp DEFAULT '1970-01-01 00:00:01',
    delivery_time       text      DEFAULT '',
    times_of_day        text      DEFAULT '',
    incognito           bool      DEFAULT false,
    is_recipient_client bool      DEFAULT false,
    recipient_id        int not null,
    delivery_cost       integer   DEFAULT 0,

    foreign key (client_id) references clients (id),
    foreign key (recipient_id) references clients (id),
    foreign key (user_id) references users (id)
);

create table if not exists "order_bouquets"
(
    id         serial primary key,
    name       text      DEFAULT '',
    count      integer   DEFAULT 0,
    place      text      DEFAULT '',
    order_id   integer   DEFAULT 0,
    created_at timestamp DEFAULT now(),
    foreign key (order_id) references orders (id)
);

-- +migrate Down
