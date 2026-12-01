-- Banners block: one hero banner and the side banners next to it. The artwork is ours: a CSS
-- gradient in the banner's colours plus generated product covers (/api/covers/...), so there
-- are no copyrighted images. Owned by internal/home/banners (see 00006 for the schema rule).

-- +goose Up
CREATE SCHEMA banners;

CREATE TABLE banners.banners (
    id         text PRIMARY KEY CHECK (id ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    slot       text NOT NULL CHECK (slot IN ('hero', 'side')),
    position   integer NOT NULL DEFAULT 0,
    title      text NOT NULL CHECK (btrim(title) <> ''),
    subtitle   text NOT NULL DEFAULT '',
    cta_text   text NOT NULL CHECK (btrim(cta_text) <> ''),
    -- Site-relative path only (see show_all_href in 00006).
    href       text NOT NULL CHECK (href LIKE '/%' AND href NOT LIKE '//%' AND strpos(href, chr(92)) = 0),
    color_from text NOT NULL CHECK (color_from ~ '^#[0-9a-f]{6}$'),
    color_to   text NOT NULL CHECK (color_to ~ '^#[0-9a-f]{6}$'),
    accent     text NOT NULL CHECK (accent ~ '^#[0-9a-f]{6}$'),
    -- Generated covers drawn on the banner; site-relative paths only (checked in Go too).
    image_urls text[] NOT NULL DEFAULT '{}',
    -- Active window: a campaign banner can be scheduled ahead and disappears on its own.
    starts_at  timestamptz NOT NULL DEFAULT now(),
    ends_at    timestamptz,
    CHECK (ends_at IS NULL OR ends_at > starts_at)
);

-- +goose Down
DROP SCHEMA banners CASCADE;
