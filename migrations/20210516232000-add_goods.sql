-- +migrate Up
create table if not exists "goods"
(
    id         serial primary key,
    name       text             DEFAULT '',
    price      integer          default 0,
    sort_index integer          default 0,
    stock      double precision DEFAULT 0::double precision,
    is_deleted bool             DEFAULT false,
    created_at timestamp        DEFAULT now()
);

-- +migrate Down
