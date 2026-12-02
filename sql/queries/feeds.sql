--the way sqlc works, is that it takes SQL queries defined in this file and generates type-safe Go code for them
--we are creating a new function called CreateUser which will insert a new user into the users table

-- name: CreateFeed :one
INSERT INTO feeds(id,created_at,updated_at,name,url,user_id)
VALUES ($1,$2,$3,$4,$5,$6)
RETURNING *;

-- name: GetFeeds :many
SELECT * FROM feeds;

-- name: GetNextFeedsToFetch :many
SELECT * FROM feeds
ORDER BY last_fetched_at ASC NULLS FIRST
LIMIT $1;

-- name: MarkFeedAsFetched :one
UPDATE feeds
SET last_fetched_at = NOW()
, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- :one tells how many roes the query should return
-- the other options are :many and :exec
-- $1 is a placeholder (Postgres style). It's filled in with a real value when the function is called. 
-- Using placeholders instead of building the string yourself protects you from SQL injection.