-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, email)
VALUES (
    $1,$2,$3,$4
)
RETURNING *;

-- name: DeleteAllUsers :exec
delete from users;

-- name: GetUserFromID :one
select * from users
where id = $1;