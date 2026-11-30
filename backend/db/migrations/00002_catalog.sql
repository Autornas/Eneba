-- Catalog: what can be bought (products), who sells it (sellers/offers) and the stock (keys).
-- Users, sessions, orders and homepage blocks follow in later migrations (see README ERD).

-- +goose Up

-- Lookup tables. The slug is the stable public identifier used in URLs and filters
-- (?platform=steam); the name is what the UI shows. Small integer ids keep products narrow.
CREATE TABLE platforms (
    id   smallint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name text NOT NULL CHECK (btrim(name) <> '')
);

CREATE TABLE regions (
    id   smallint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name text NOT NULL CHECK (btrim(name) <> '')
);

-- One row per sellable edition, as on Eneba: "Elden Ring (PC) Steam Key GLOBAL" and
-- "Elden Ring (PS5) PSN Key EUROPE" are different products, because a key only
-- activates on one platform in one region.
--
-- retail_price_cents is the publisher's list price for the edition. It is the same for
-- every seller, so it lives here and not on offers; the "-X%" badge compares the cheapest
-- offer against it.
CREATE TABLE products (
    id                 bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug               text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name               text NOT NULL CHECK (btrim(name) <> ''),
    description        text NOT NULL DEFAULT '',
    image_url          text,
    platform_id        smallint NOT NULL REFERENCES platforms (id),
    region_id          smallint NOT NULL REFERENCES regions (id),
    kind               text NOT NULL CHECK (kind IN ('game', 'gift_card', 'dlc', 'subscription')),
    release_date       date,
    retail_price_cents bigint NOT NULL CHECK (retail_price_cents > 0),
    created_at         timestamptz NOT NULL DEFAULT now()
);

-- Store filters (?platform=, ?region=). Postgres does not index foreign keys by itself.
CREATE INDEX products_platform_id_idx ON products (platform_id);
CREATE INDEX products_region_id_idx ON products (region_id);

-- Typo-tolerant search: a trigram GIN index serves similarity(), word_similarity()
-- (operators %, <%) and also ILIKE '%term%' on products.name.
CREATE INDEX products_name_trgm_idx ON products USING gin (name gin_trgm_ops);

CREATE TABLE sellers (
    id         integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text NOT NULL UNIQUE CHECK (btrim(name) <> ''),
    rating     numeric(3, 2) NOT NULL DEFAULT 0 CHECK (rating BETWEEN 0 AND 5),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- A seller's price for one product. A seller has at most one offer per product.
-- No stock column: stock = number of this offer's keys with status 'available'.
CREATE TABLE offers (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id  bigint NOT NULL REFERENCES products (id),
    seller_id   integer NOT NULL REFERENCES sellers (id),
    price_cents bigint NOT NULL CHECK (price_cents > 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (product_id, seller_id)
);

-- (product_id, price_cents): the cheapest offer per product (listing price, price filter
-- and sort) can be read from the index in price order. The UNIQUE constraint above
-- already indexes (product_id, seller_id), so product lookups are covered either way.
CREATE INDEX offers_product_id_price_cents_idx ON offers (product_id, price_cents);
CREATE INDEX offers_seller_id_idx ON offers (seller_id);

-- The digital goods themselves. Checkout moves a key available -> reserved -> sold
-- inside one transaction (SELECT ... FOR UPDATE SKIP LOCKED), so two buyers can never
-- get the same key.
CREATE TABLE keys (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    offer_id   bigint NOT NULL REFERENCES offers (id),
    code       text NOT NULL UNIQUE CHECK (btrim(code) <> ''),
    status     text NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'reserved', 'sold')),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Answers "how many available keys does offer X have?" (stock) and "give me one available
-- key of offer X" (checkout) from the index alone; also backs the foreign key.
CREATE INDEX keys_offer_id_status_idx ON keys (offer_id, status);

-- +goose Down
DROP TABLE keys;
DROP TABLE offers;
DROP TABLE sellers;
DROP TABLE products;
DROP TABLE regions;
DROP TABLE platforms;
