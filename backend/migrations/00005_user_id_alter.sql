-- +goose Up
-- +goose StatementBegin
-- Add the owner column in three steps so the migration also works on a database
-- that already holds workouts (Postgres refuses NOT NULL with no default there).
ALTER TABLE workouts
ADD COLUMN user_id BIGINT REFERENCES users(id) ON DELETE CASCADE;

UPDATE workouts
SET user_id = (SELECT MIN(id) FROM users)
WHERE user_id IS NULL;

-- Only reaches rows when there is no user at all, so no real owner is lost.
DELETE FROM workouts WHERE user_id IS NULL;

ALTER TABLE workouts
ALTER COLUMN user_id SET NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE workouts DROP COLUMN user_id;
-- +goose StatementEnd
