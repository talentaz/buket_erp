-- +migrate Up
alter table clients
    alter column floor TYPE text;

alter table clients
    alter column floor SET DEFAULT '';

alter table orders
    add column addressee_name  text DEFAULT '',
    add column addressee_phone text DEFAULT '',
    add column address         text DEFAULT '',
    add column entrance        text DEFAULT '',
    add column flat            text DEFAULT '',
    add column floor           text DEFAULT '',
    add column coordinates     text DEFAULT '';

-- +migrate Down
