-- +goose Up

CREATE TABLE feed_follows(
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    feed_id UUID NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
    UNIQUE(user_id, feed_id)
);

-- +goose Down

DROP TABLE feed_follows;

-- The 001 prefix, sets the order in which the migration will be applied. Migrations with lower numbers are applied first.
-- The Up section contains the SQL statements to apply the migration.
-- The Down section contains the SQL statements to revert the migration.
-- IMPORTANT : writing this file does not create the table , we have to run goose 