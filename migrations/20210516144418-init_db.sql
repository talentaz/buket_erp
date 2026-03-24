-- +migrate Up
create table if not exists "groups"
(
    id     serial primary key,
    name   text    DEFAULT '',
    code   text    DEFAULT '',
    system boolean DEFAULT false,
    UNIQUE (name),
    UNIQUE (code)
);

create table if not exists "users"
(
    id         serial primary key,
    name       text      DEFAULT '',
    login      text      DEFAULT '',
    password   text      DEFAULT '',
    active     boolean   DEFAULT true,
    group_id   serial,
    created_at timestamp DEFAULT now(),
    foreign key (group_id) references groups (id),
    UNIQUE (login)
);

Insert INTO groups (name, code, system)
VALUES ('Администратор', 'admin', true);

Insert INTO users (name, login, password, active)
VALUES ('Администратор', 'admin', '$2a$10$VIOz1jmmb.pq8UYkhC6Ok.TTMcI9k.ZX2Fvo.EI892RzmnhkiZbsK',true);

-- +migrate Down
