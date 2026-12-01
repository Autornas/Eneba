-- Orders, order items, and the link from a key to the order item that bought it.
--
-- Order state machine (see README "Checkout"):
--
--   pending --payment ok-----> paid --keys sold--> fulfilled
--      |   \--payment declined-> failed     (keys released)
--      \------older than 15 min-> expired    (keys released; e.g. the server died mid-checkout)
--
-- "pending" = keys reserved, payment not finished. "paid" is recorded (paid_at) on the way to
-- "fulfilled" in the same transaction that marks the keys sold.

-- +goose Up
CREATE TABLE orders (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id         bigint NOT NULL REFERENCES users (id),
    status          text NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'paid', 'fulfilled', 'failed', 'expired')),
    total_cents     bigint NOT NULL CHECK (total_cents > 0),
    -- The client's Idempotency-Key header. Retrying a request with the same key returns this
    -- order instead of creating a second one (unique per user, so keys can't collide across users).
    idempotency_key uuid NOT NULL,
    -- SHA-256 of the normalised request (items + payment choice): same key with a different cart -> 422.
    request_hash    bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    failure_reason  text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    paid_at         timestamptz,
    fulfilled_at    timestamptz,
    UNIQUE (user_id, idempotency_key),
    -- A reason exactly when the order didn't succeed.
    CHECK ((status IN ('failed', 'expired')) = (failure_reason IS NOT NULL))
);

-- "My orders", newest first.
CREATE INDEX orders_user_id_created_at_idx ON orders (user_id, created_at DESC);
-- The expiry sweep only looks at pending orders: a small partial index.
CREATE INDEX orders_pending_created_at_idx ON orders (created_at) WHERE status = 'pending';

-- One row per offer in an order. Product and seller names and the unit price are COPIED here:
-- an order is a historical record (a receipt). If a product is renamed or a seller changes its
-- price later, "My orders" must still show what was actually bought and paid.
CREATE TABLE order_items (
    id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id         bigint NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    offer_id         bigint NOT NULL REFERENCES offers (id),
    quantity         integer NOT NULL CHECK (quantity BETWEEN 1 AND 10),
    unit_price_cents bigint NOT NULL CHECK (unit_price_cents > 0),
    product_slug     text NOT NULL,
    product_name     text NOT NULL,
    seller_name      text NOT NULL,
    UNIQUE (order_id, offer_id)
);

-- Which order item reserved/bought this key. NULL while the key is available.
ALTER TABLE keys ADD COLUMN order_item_id bigint REFERENCES order_items (id);
CREATE INDEX keys_order_item_id_idx ON keys (order_item_id);
-- Consistency: an available key belongs to nobody; a reserved key always belongs to an order item.
ALTER TABLE keys ADD CONSTRAINT keys_available_unassigned CHECK (status <> 'available' OR order_item_id IS NULL);
ALTER TABLE keys ADD CONSTRAINT keys_reserved_assigned CHECK (status <> 'reserved' OR order_item_id IS NOT NULL);

-- +goose Down
ALTER TABLE keys DROP CONSTRAINT keys_reserved_assigned;
ALTER TABLE keys DROP CONSTRAINT keys_available_unassigned;
DROP INDEX keys_order_item_id_idx;
ALTER TABLE keys DROP COLUMN order_item_id;
DROP TABLE order_items;
DROP TABLE orders;
