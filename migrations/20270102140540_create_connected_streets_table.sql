-- +goose Up
CREATE TABLE IF NOT EXISTS connected_streets (
    id BIGSERIAL PRIMARY KEY,
    trip_duration INT NOT NULL,
    left_street BIGINT NOT NULL REFERENCES town_streets(id),
    right_street BIGINT NOT NULL REFERENCES town_streets(id)
);

-- +goose Down
DROP TABLE IF EXISTS connected_streets;
