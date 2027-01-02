-- +goose Up
CREATE TABLE IF NOT EXISTS orders (
    id BIGSERIAL PRIMARY KEY,
    expecting_arrivale_datetime TIMESTAMP NOT NULL,
    destination_street_id BIGINT NOT NULL REFERENCES town_streets(id) ON DELETE RESTRICT,
    delivered_at TIMESTAMP
);

-- +goose Down
DROP TABLE IF EXISTS orders;
