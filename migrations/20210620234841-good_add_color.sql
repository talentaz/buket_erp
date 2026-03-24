-- +migrate Up
ALTER TABLE goods
    add color text DEFAULT '';

-- +migrate Down
