-- Platform shortcuts block: the row of icons under the banners, each a pre-filtered store
-- link. Owned by internal/home/shortcuts.

-- +goose Up
CREATE SCHEMA shortcuts;

CREATE TABLE shortcuts.shortcuts (
    id       text PRIMARY KEY CHECK (id ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    position integer NOT NULL DEFAULT 0,
    label    text NOT NULL CHECK (btrim(label) <> ''),
    -- Name of a generic icon the frontend draws (no store logos); unknown names get a default.
    icon     text NOT NULL CHECK (icon ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    -- Site-relative path only (see show_all_href in 00006).
    href     text NOT NULL CHECK (href LIKE '/%' AND href NOT LIKE '//%' AND strpos(href, chr(92)) = 0)
);

-- +goose Down
DROP SCHEMA shortcuts CASCADE;
