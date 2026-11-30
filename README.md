# Eneba Marketplace (internship assignment)

An Eneba-style digital-key marketplace: store with filters, homepage blocks, typo-tolerant search,
product page with seller offers, checkout with key delivery, and authentication.

> Status: **data model** — catalog schema and demo seed are in place (85 products, 6 sellers,
> 262 offers, ~1,900 keys); the catalog API and UI come next.

**Live:** https://eneba-tau.vercel.app · API health: https://eneba-tau.vercel.app/api/health
(The API runs on Render's free tier; if it was asleep, the first request can take up to a minute.)

| Layer    | Tech                                              | Hosting            |
|----------|---------------------------------------------------|--------------------|
| Frontend | React, TypeScript, Vite, Tailwind CSS v4, TanStack Query, React Router | Vercel |
| Backend  | Go, chi, pgx, goose (embedded migrations)         | Render (Docker)    |
| Database | PostgreSQL + `pg_trgm`                            | Neon               |

## Run locally

Requirements: Go, Node.js, Docker.

```powershell
docker compose up -d db
```

```powershell
cd backend; $env:DATABASE_URL = "postgres://eneba:eneba@localhost:5432/eneba?sslmode=disable"; go run ./cmd/api
```

```powershell
cd frontend; npm install; npm run dev
```

Open http://localhost:5173 — the **System status** panel shows the API and database health.
The API alone: http://localhost:8080/api/health

On start the API runs migrations, loads the demo catalog (`SEED_DEMO_DATA=true`, the default)
and logs the catalog row counts.

### Tests

```powershell
cd backend; $env:TEST_DATABASE_URL = "postgres://eneba:eneba@localhost:5432/eneba?sslmode=disable"; go test -count=1 ./...
```

Integration tests create a throw-away database per test on that server and drop it afterwards.
Without `TEST_DATABASE_URL` they are skipped locally; in CI they run against a `postgres:17` service.

## Project layout

```
backend/    Go API (cmd/api entrypoint, internal/<feature> packages, db/migrations)
frontend/   React SPA (src/features/<feature>, src/api typed client, src/components)
docs/       Assignment, design references, AI chat logs, risks & recommendations
scripts/    Tooling (chat-log export)
```

Backend packages follow *handler → service → store* inside each feature (`auth`, `catalog`, `home`,
`cart`, `orders`); shared HTTP helpers live in `internal/httpx`, wiring in `internal/server`.

## Architecture decisions

_Filled in as features land; open items are listed at the end._

### Hosting topology
Vercel rewrites `/api/*` to Render, so the browser sees one origin (first-party `SameSite=Lax`
cookies, no CORS). Render and Neon are both in Frankfurt. Cold starts are softened by a
keep-warm cron.

### Data model

```mermaid
erDiagram
    platforms ||--o{ products : "runs"
    regions   ||--o{ products : "activates in"
    products  ||--o{ offers   : "is sold through"
    sellers   ||--o{ offers   : "lists"
    offers    ||--o{ keys     : "stocks"
    users     ||--o{ sessions : "signs in with"
    users     ||--o{ orders   : "places"
    orders    ||--|{ order_items : "contains"
    offers    ||--o{ order_items : "is bought as"
    keys      ||--o| order_items : "is delivered by"
    home_blocks ||--o{ banners : "shows"

    platforms { smallint id PK
        text slug UK
        text name }
    regions { smallint id PK
        text slug UK
        text name }
    products { bigint id PK
        text slug UK
        text name
        text description
        text image_url
        smallint platform_id FK
        smallint region_id FK
        text kind "game | gift_card | dlc | subscription"
        date release_date
        bigint retail_price_cents }
    sellers { int id PK
        text name UK
        numeric rating "0-5" }
    offers { bigint id PK
        bigint product_id FK "UK with seller_id"
        int seller_id FK
        bigint price_cents }
    keys { bigint id PK
        bigint offer_id FK
        text code UK
        text status "available | reserved | sold" }
    users { bigint id PK
        text email UK
        text password_hash }
    sessions { bytea token_hash PK
        bigint user_id FK
        timestamptz expires_at }
    orders { bigint id PK
        bigint user_id FK
        text status "pending | paid | fulfilled | failed"
        bigint total_cents
        text idempotency_key "UK with user_id" }
    order_items { bigint id PK
        bigint order_id FK
        bigint offer_id FK
        bigint key_id FK "UK"
        bigint price_cents "price at purchase" }
    home_blocks { int id PK
        text slug UK
        text type "banner | product_rail"
        text source "banners | best_sellers | deals"
        int position
        bool enabled }
    banners { int id PK
        int block_id FK
        text title
        text image_url
        text link_url
        int position }
```

Only the catalog tables (top half) exist so far, in
[`00002_catalog.sql`](backend/db/migrations/00002_catalog.sql). The rest arrive with their features.

| Relationship | Meaning |
|---|---|
| platforms → products | Every product activates on exactly one platform (Steam, PSN, …); a platform has many products. |
| regions → products | Every product is locked to one region (GLOBAL, EUROPE, …); a region has many products. |
| products → offers | A product is sold through 0..n offers, one per seller, so buyers can compare prices. |
| sellers → offers | A seller lists many offers, but at most one per product (`UNIQUE (product_id, seller_id)`). |
| offers → keys | An offer's stock is its keys; each key belongs to exactly one offer. |
| users → sessions | A signed-in browser holds one session; a user can have several (devices). |
| users → orders | A user places many orders; checkout and order history require sign-in. |
| orders → order_items | An order has one or more items, one per delivered key. |
| offers → order_items | Each item records which offer (seller + product) was bought, at what price. |
| keys → order_items | A key is delivered by at most one order item (`UNIQUE key_id`), so it can never be sold twice. |
| home_blocks → banners | A banner block shows its slides; the other blocks compute content from catalog/orders data. |

**Key decisions**
- **Each platform/region edition is its own product**, as on Eneba ("Elden Ring (PC) Steam Key GLOBAL"
  vs "… (PS5) PSN Key EUROPE"). A key only works on one platform in one region, so price, stock,
  filters and search results are naturally per edition. Grouping editions under a shared "title"
  can be added later without changing offers or keys.
- **Products and offers are separate.** The product is *what* you buy; the offer is *who* sells it
  and *for how much*. The product page lists all offers; the store shows the cheapest one.
- **`retail_price_cents` lives on the product**, because the publisher's list price is the same for
  every seller. The "−X%" badge compares the cheapest offer against it. Seller prices go on offers.
- **Stock is not a column.** It is `count(keys WHERE status = 'available')` per offer. A stored
  counter would be a second source of truth that can drift from the keys table (a crash between
  "mark key sold" and "decrement stock" leaves them inconsistent). Counting is cheap thanks to the
  `(offer_id, status)` index. A cached counter or materialised view is an option if it ever gets slow.
- **Money is integer cents** (`bigint`), in one currency (EUR) for the demo. No floats anywhere.
- **Constraints live in the database**, not only in Go: `CHECK` for prices > 0, valid slugs, product
  kind and key status, rating 0–5; `UNIQUE` for slugs, seller names, key codes and one offer per
  seller per product; foreign keys everywhere. Integration tests prove each of them.
- **Indexes match the queries that are coming:** `products(platform_id)` and `products(region_id)`
  for store filters; `offers(product_id, price_cents)` for the cheapest offer per product (price
  filter and sort); a trigram `GIN` index on `products.name` for typo-tolerant search; and
  `keys(offer_id, status)` for stock counts and picking a free key at checkout.
- **Lookups use small identity ids plus a unique slug.** Ids keep foreign keys narrow; slugs are the
  public, URL-safe identifiers (`?platform=steam`, `/product/elden-ring-pc-steam-key-global`).

### Seed data & images
- The demo catalog (85 products, 6 platforms, 5 regions, 6 fictional sellers, 1–5 offers per
  product, 0–15 fake `DEMO-…` keys per offer, 24 offers out of stock) is defined in
  [`internal/seed`](backend/internal/seed). Offer prices and key counts are derived from hashes of
  the slug and seller, so they look random but are identical on every run.
- **It is a startup step, not a migration.** Migrations describe the schema and must never change
  once applied; demo data keeps evolving and should be optional (`SEED_DEMO_DATA=false`) in a real
  environment.
- **It is idempotent.** Every insert targets a natural unique key with `ON CONFLICT DO NOTHING`, so
  a second run inserts nothing, and rows changed after seeding (e.g. sold keys) are never reset.
  Each table is a single set-based `INSERT … SELECT FROM unnest($1::text[], …)` that joins slugs to
  ids, so the whole seed is 6 statements in one transaction.
- **Images are our own generated SVG covers** (`/api/covers/{slug}.svg`: gradient from the slug,
  title, platform badge). We don't hotlink copyrighted box art, there's no third-party image host,
  and links can't break. The trade-off is that they don't look like real game art.

### Query layer
Plain **pgx** with hand-written SQL instead of sqlc. The store needs optional filters and a dynamic
`ORDER BY`, which sqlc only handles with `(@x IS NULL OR …)` workarounds. pgx is already a
dependency and needs no code-generation step.

### Testing
- Unit tests for pure logic (catalog generation, cover rendering and escaping).
- Integration tests against a real Postgres (`internal/database/dbtest`): each test gets its own
  freshly migrated database. They cover seed idempotency, sold keys surviving a re-seed, and every
  catalog constraint. They run in CI with a `postgres:17` service.

### Still open
- **Scope** — what is built in depth, what is left out, and why.
- **Homepage blocks** — modular monolith; one module/endpoint/table per block, layout from the DB.
- **Search** — `pg_trgm` ranking (prefix first, then `word_similarity`), thresholds, limits.
- **Filtering, sorting, pagination**
- **Authentication** — sessions vs. JWT, password hashing, cookie flags, CSRF.
- **Cart** — guest vs. server cart, merge on sign-in.
- **Checkout** — simulated payment, order states, `FOR UPDATE SKIP LOCKED` key reservation, idempotency.
- **Styling** — Eneba design tokens and what is approximated.
- **Known limitations / production next steps**

## AI usage

Built with Claude Code. Full conversation history: [`docs/ai-logs/`](docs/ai-logs/)
(export with `node scripts/export-chat-logs.mjs`).
Stack risks and the improvement checklist: [`docs/risks-and-recommendations.txt`](docs/risks-and-recommendations.txt).
