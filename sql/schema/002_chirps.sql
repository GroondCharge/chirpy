-- +goose Up
create table chirps (
    id UUID unique not null primary key,
    created_at TIMESTAMP not null,
    updated_at TIMESTAMP not null,
    body text not null,
    user_id UUID not null,
    constraint user_fk
        foreign key (user_id) references users(id) on delete cascade
);

-- +goose Down
drop table cirps;