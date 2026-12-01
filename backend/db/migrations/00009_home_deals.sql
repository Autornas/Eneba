-- Deals block: curated products with an end time (the UI counts down to it). Owned by
-- internal/home/deals. Prices are NOT stored here: a deal shows the product's current
-- cheapest offer, the same price checkout will charge. Only in-stock products are shown.

-- +goose Up
CREATE SCHEMA deals;

CREATE TABLE deals.deals (
    product_slug text PRIMARY KEY CHECK (product_slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    position     integer NOT NULL DEFAULT 0,
    starts_at    timestamptz NOT NULL DEFAULT now(),
    ends_at      timestamptz NOT NULL,
    CHECK (ends_at > starts_at)
);

-- "Running deals, soonest ending first" is the only query.
CREATE INDEX deals_ends_at_idx ON deals.deals (ends_at);

-- +goose Down
DROP SCHEMA deals CASCADE;
