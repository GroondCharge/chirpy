-- +goose Up
create table users (
    id UUID not null primary key,
    created_at TIMESTAMP not null,
    updated_at TIMESTAMP not null,
    email text unique not null
);
-- +goose Down
drop table users;