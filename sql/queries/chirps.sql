-- name: CreateChirp :one
INSERT INTO chirps (id, created_at, updated_at, body, user_id)
values ($1,$2,$3,$4,$5)
RETURNING *;

-- name: GetAllChirps :many
select * from chirps
order by created_at asc;

-- name: GetChirpsOfUser :many
select * from chirps
where user_id = $1
order by created_at asc;

-- name: GetChirp :one
select * from chirps
where id = $1;

-- name: DeleteChirp :exec
delete from chirps
where id = $1;