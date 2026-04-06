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