--the way sqlc works, is that it takes SQL queries defined in this file and generates type-safe Go code for them
--we are creating a new function called CreateUser which will insert a new user into the users table

-- name: CreateFeedFollow :one
INSERT INTO feed_follows(id,created_at,updated_at,user_id,feed_id)
VALUES ($1,$2,$3,$4,$5)
RETURNING *;

-- name: GetFeedFollows :many
SELECT * FROM feed_follows WHERE user_id = $1;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows WHERE id = $1 AND user_id = $2;

-- :one tells how many rows the query should return
-- the other options are :many and :exec
-- $1 is a placeholder (Postgres style). It's filled in with a real value when the function is called. 
-- Using placeholders instead of building the string yourself protects you from SQL injection.