-- +migrate Up
create table if not exists "clients"
(
    id          serial primary key,
    name        text      DEFAULT '',
    phone       text      DEFAULT '',
    address     text      DEFAULT '',
    floor       integer   DEFAULT 0,
    flat_number integer   DEFAULT 0,
    birth_day   timestamp DEFAULT '1970-01-01 00:00:01',
    active      bool      DEFAULT True,
    sale        integer   DEFAULT 0,
    "limit"     integer   DEFAULT 0,
    client_type text      DEFAULT '',
    bill        integer   default 0,
    created_at  timestamp DEFAULT now()
);

-- +migrate Down
