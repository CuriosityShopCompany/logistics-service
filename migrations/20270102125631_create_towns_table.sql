-- +goose Up
CREATE TABLE IF NOT EXISTS towns (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS towns;
