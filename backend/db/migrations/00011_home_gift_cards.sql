-- Gift cards block: a row of large coloured tiles, one per gift card product. Owned by
-- internal/home/giftcards; the product data (name, price, stock) comes from the catalog.

-- +goose Up
CREATE SCHEMA giftcards;

CREATE TABLE giftcards.tiles (
    product_slug text PRIMARY KEY CHECK (product_slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    position     integer NOT NULL DEFAULT 0,
    color_from   text NOT NULL CHECK (color_from ~ '^#[0-9a-f]{6}$'),
    color_to     text NOT NULL CHECK (color_to ~ '^#[0-9a-f]{6}$')
);

-- +goose Down
DROP SCHEMA giftcards CASCADE;
