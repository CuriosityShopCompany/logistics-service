-- +goose Up
CREATE TABLE IF NOT EXISTS connected_towns (
    id BIGSERIAL PRIMARY KEY,
    trip_duration INT NOT NULL,
    left_town BIGINT NOT NULL REFERENCES towns(id) ON DELETE CASCADE,
    right_town BIGINT NOT NULL REFERENCES towns(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS connected_towns;
