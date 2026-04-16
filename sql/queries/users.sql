-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, email, hashed_password)
VALUES (
    $1,$2,$3,$4,$5
)
RETURNING *;

-- name: DeleteAllUsers :exec
delete from users;

-- name: GetUserFromID :one
select * from users
where id = $1;

-- name: GetUserFromEmail :one
select * from users
where email = $1;

-- name: CreateRefreshToken :one
insert into refresh_tokens (token, created_at, updated_at, expires_at, user_id)
VALUES($1,$2,$3,$4,$5)
returning *;

-- name: GetUserFromRefreshToken :one
select * from users
inner join refresh_tokens on refresh_tokens.user_id = users.id
group by refresh_tokens.token, users.id
having refresh_tokens.token = $1;

-- name: RevokeRefreshToken :exec
update refresh_tokens
set updated_at = CURRENT_TIMESTAMP, revoked_at = CURRENT_TIMESTAMP
where token = $1;


-- name: UpdateUsersEmail :exec
update users
set email = $2, updated_at = CURRENT_TIMESTAMP
where id = $1
returning *;

-- name: UpdateUserPwd :exec
update users
set hashed_password = $2, updated_at = CURRENT_TIMESTAMP
where id = $1;

-- name: UpgradeUserRed :one
update users
set is_chirpy_red = true
where id = $1
returning *;