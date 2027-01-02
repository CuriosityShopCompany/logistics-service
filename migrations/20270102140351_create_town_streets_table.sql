-- +goose Up
CREATE TABLE IF NOT EXISTS town_streets (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    town_id BIGINT NOT NULL REFERENCES towns(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS town_streets;
