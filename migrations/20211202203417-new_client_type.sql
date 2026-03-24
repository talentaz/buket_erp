-- +migrate Up
Insert INTO clients (name, active, client_type)
VALUES ('Розничный клиент', true, 'retail_bayer');

-- +migrate Down
