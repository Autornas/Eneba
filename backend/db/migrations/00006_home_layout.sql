-- Homepage layout: which blocks the homepage shows, in which order, with which title.
--
-- Each homepage module owns a Postgres schema of its own (layout, banners, bestsellers, deals,
-- shortcuts, giftcards). A module only queries its own schema; nothing crosses schemas, not
-- even a foreign key. That keeps the boundary visible in the database and makes moving a module
-- into its own service mechanical: dump that one schema into the new service's database
-- (README "Homepage blocks" describes the split step by step).
--
-- The frontend renders exactly what GET /api/home returns, so reordering, retitling or hiding
-- a block is an UPDATE on this table: no deploy.

-- +goose Up
CREATE SCHEMA layout;

CREATE TABLE layout.blocks (
    -- Stable public id ("bestsellers"), also the React key.
    id            text PRIMARY KEY CHECK (id ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    -- Which frontend component renders it. Deliberately not a fixed list (no CHECK IN): a
    -- backend can ship a new block type before the frontend knows it; the frontend skips
    -- unknown types instead of crashing.
    type          text NOT NULL CHECK (type ~ '^[a-z0-9]+(_[a-z0-9]+)*$'),
    title         text NOT NULL DEFAULT '',
    -- Where the block's own data lives. Same-origin API paths only, so a row can never point
    -- the browser at another site.
    endpoint      text NOT NULL CHECK (endpoint ~ '^/api/[a-z0-9/_-]+$'),
    -- "Show all" link. A site-relative path: starts with "/" but not "//" and contains no
    -- backslash, chr(92) (browsers read "//x" and "/\x" as links to another site). NULL = none.
    show_all_href text CHECK (show_all_href LIKE '/%' AND show_all_href NOT LIKE '//%'
                              AND strpos(show_all_href, chr(92)) = 0),
    position      integer NOT NULL,
    enabled       boolean NOT NULL DEFAULT true,
    updated_at    timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP SCHEMA layout CASCADE;
