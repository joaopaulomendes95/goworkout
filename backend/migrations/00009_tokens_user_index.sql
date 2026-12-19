-- +goose Up
-- +goose StatementBegin
-- Logout and user deletion filter tokens by user; without this index they scan the table.
CREATE INDEX IF NOT EXISTS tokens_user_scope_idx ON tokens (user_id, scope);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX tokens_user_scope_idx;
-- +goose StatementEnd
