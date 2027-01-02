-- +goose Up
CREATE TABLE IF NOT EXISTS transit_orders (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    town_from BIGINT NOT NULL REFERENCES towns(id) ON DELETE RESTRICT,
    town_to BIGINT NOT NULL REFERENCES towns(id) ON DELETE RESTRICT,
    started_at TIMESTAMP NOT NULL,
    finished_at TIMESTAMP
);

-- +goose Down
DROP TABLE IF EXISTS transit_orders;