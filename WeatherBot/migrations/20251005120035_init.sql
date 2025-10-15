-- +goose Up
-- +goose StatementBegin
CREATE TABLE users(
    id integer primary key,
    city text,
    created_at timestamp default NOW()
);

ALTER TABLE users ADD COLUMN userText TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
