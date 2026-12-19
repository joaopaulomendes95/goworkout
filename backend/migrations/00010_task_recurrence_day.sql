-- +goose Up
-- +goose StatementBegin
-- Keep the intended day of month for monthly tasks; due_date gets clamped in short months.
ALTER TABLE tasks ADD COLUMN recurrence_day SMALLINT;
UPDATE tasks SET recurrence_day = EXTRACT(DAY FROM due_date)
WHERE recurrence = 'monthly' AND due_date IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tasks DROP COLUMN recurrence_day;
-- +goose StatementEnd
