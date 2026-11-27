--the way sqlc works, is that it takes SQL queries defined in this file and generates type-safe Go code for them

-- name: CreateUser :one
--we are creating a new function called CreateUser which will insert a new user into the users table

INSERT INTO users(id,created_at,updated_at,name)
VALUES ($1,$2,$3,$4)
RETURNING *;

