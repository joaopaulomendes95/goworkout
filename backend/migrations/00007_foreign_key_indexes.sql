-- +goose Up
-- +goose StatementBegin
-- Postgres indexes primary keys and unique columns, not foreign keys. Without these,
-- listing a user's workouts and cascading a delete scan the whole table.
CREATE INDEX IF NOT EXISTS workouts_user_created_idx ON workouts (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS workout_entries_workout_idx ON workout_entries (workout_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX workouts_user_created_idx;
DROP INDEX workout_entries_workout_idx;
-- +goose StatementEnd
