-- +goose Up
-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tokens_expiry_idx ON tokens (expiry);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX tokens_expiry_idx;
-- +goose StatementEnd
