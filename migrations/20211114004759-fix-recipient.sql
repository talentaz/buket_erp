-- +migrate Up
alter table "orders"
    alter column recipient_id drop not null;

create table if not exists "payment_types"
(
    id     serial primary key,
    name   text    DEFAULT '',
    code   text    DEFAULT '',
    system boolean DEFAULT false,
    UNIQUE (name),
    UNIQUE (code)
);

alter table "payments"
    add column payment_type_id integer,
    drop column payment_type,
    add constraint payment_type_id_fkey foreign key (payment_type_id) references payment_types (id);

Insert INTO payment_types (name, code, system)
VALUES ('На баланс', 'balance', true);

Insert INTO groups (name, code, system)
VALUES ('Менеджеры', 'manager', true);

Insert INTO groups (name, code, system)
VALUES ('Курьеры', 'deliveryman', true);

Insert INTO groups (name, code, system)
VALUES ('Флористы', 'florist', true);

alter table "orders"
    add column payment_type_id integer default null,
    add constraint payment_type_id_fkey foreign key (payment_type_id) references payment_types (id);

alter table "orders"
    add column is_printed bool DEFAULT False;

-- +migrate Down
