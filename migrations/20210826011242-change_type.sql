-- +migrate Up
alter table clients
    add column entrance text DEFAULT '';

alter table clients
    alter column flat_number TYPE text;

alter table clients
    alter column flat_number SET DEFAULT '';
-- +migrate Down
