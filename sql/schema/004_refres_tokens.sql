-- +goose Up
create table refresh_tokens (
    token text unique not null primary key,
    created_at TIMESTAMP not null,
    updated_at TIMESTAMP not null,
    expires_at TIMESTAMP not null,
    revoked_at TIMESTAMP,
    user_id UUID not null,
    constraint fk_user
        foreign key (user_id) references users (id) on delete cascade
);
-- +goose Down
drop table refresh_tokens;