-- Bestsellers block: products ranked by units sold. Owned by internal/home/bestsellers.
--
-- It does NOT count sales by querying orders/order_items. The orders module tells it about
-- every fulfilled order (orders.FulfilmentListener) and it keeps its own running totals here.
-- The README ("Bestsellers: where the sales numbers come from") explains the trade-off.

-- +goose Up
CREATE SCHEMA bestsellers;

-- One row per product that has sold (or has a seeded baseline). product_slug is a reference
-- into the catalog without a foreign key: the catalog is another module.
CREATE TABLE bestsellers.product_sales (
    product_slug   text PRIMARY KEY CHECK (product_slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    -- Demo history so the row isn't empty on a fresh database; real sales add on top.
    baseline_units integer NOT NULL DEFAULT 0 CHECK (baseline_units >= 0),
    units_sold     integer NOT NULL DEFAULT 0 CHECK (units_sold >= 0),
    updated_at     timestamptz NOT NULL DEFAULT now()
);

-- The ranking reads the top N by total; an expression index serves it in order.
CREATE INDEX product_sales_rank_idx ON bestsellers.product_sales ((baseline_units + units_sold) DESC, product_slug);

-- Orders already counted. Recording the same order twice (a retry, or the startup replay of
-- recent orders) inserts nothing here and therefore adds nothing: the counter is idempotent.
CREATE TABLE bestsellers.recorded_orders (
    order_id    bigint PRIMARY KEY,
    recorded_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP SCHEMA bestsellers CASCADE;
