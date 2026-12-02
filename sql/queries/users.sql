--the way sqlc works, is that it takes SQL queries defined in this file and generates type-safe Go code for them
--we are creating a new function called CreateUser which will insert a new user into the users table

-- name: CreateUser :one
INSERT INTO users(id,created_at,updated_at,name, api_key)
VALUES ($1,$2,$3,$4,encode(sha256(random()::text::bytea), 'hex'))
RETURNING *;

-- name: GetUserByAPIKey :one
SELECT * FROM users WHERE api_key = $1;

-- :one tells how many roes the query should return
-- the other options are :many and :exec
-- $1 is a placeholder (Postgres style). It's filled in with a real value when the function is called. 
-- Using placeholders instead of building the string yourself protects you from SQL injection.