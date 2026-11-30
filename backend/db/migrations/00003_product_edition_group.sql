-- Editions: "Elden Ring (PC) Steam Key GLOBAL" and "Elden Ring (PS5) PSN Key EUROPE" are separate
-- products (a key works on one platform in one region), but the product page should let buyers
-- switch between them. Products that share an edition_group are editions of the same title.
--
-- A plain text key rather than a separate "titles" table: we only need "find my siblings", the
-- value is a readable slug ("elden-ring"), and nothing else hangs off a title yet. If titles
-- later get their own data (description, genres, artwork) this column becomes a foreign key.
-- NULL = no known siblings. The seed fills it.

-- +goose Up
ALTER TABLE products
    ADD COLUMN edition_group text CHECK (edition_group ~ '^[a-z0-9]+(-[a-z0-9]+)*$');

-- "All editions of this title": the product page's only query on this column.
CREATE INDEX products_edition_group_idx ON products (edition_group);

-- +goose Down
DROP INDEX products_edition_group_idx;
ALTER TABLE products DROP COLUMN edition_group;
