-- +goose Up

CREATE TABLE feeds(
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    name TEXT NOT NULL,
    url TEXT UNIQUE NOT NULL,
    USER_ID uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE
);

-- +goose Down

DROP TABLE feeds;

-- The 001 prefix, sets the order in which the migration will be applied. Migrations with lower numbers are applied first.
-- The Up section contains the SQL statements to apply the migration.
-- The Down section contains the SQL statements to revert the migration.
-- IMPORTANT : writing this file does not create the table , we have to run goose 