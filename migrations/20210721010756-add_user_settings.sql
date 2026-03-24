-- +migrate Up
alter table users
    add column user_settings text DEFAULT '';

-- +migrate Down
