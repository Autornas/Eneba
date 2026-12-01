# Eneba Marketplace (internship assignment)

An Eneba-style digital-key marketplace: store with filters, homepage blocks, typo-tolerant search,
product page with seller offers, checkout with key delivery, and authentication.

> Status: **checkout**. Catalog schema, demo seed (88 products), the catalog API, the Eneba-style
> shell, the store, the product page with offers and editions, a client cart, register / sign in /
> sign out with server-side sessions, and checkout (safe key reservation, simulated payment, key
> delivery, order history) are in place. Homepage blocks come next.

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
cd backend; $env:DATABASE_URL = "postgres://eneba:eneba@localhost:5432/eneba?sslmode=disable"; $env:COOKIE_SECURE = "false"; go run ./cmd/api
```

`COOKIE_SECURE=false` is only for local plain http; production keeps the default (`true`). The other
settings are documented in [`backend/.env.example`](backend/.env.example).

```powershell
cd frontend; npm install; npm run dev
```

Open http://localhost:5173 for the store. The API and database health check is at http://localhost:5173/status.
The API alone: http://localhost:8080/api/health

On start the API runs migrations, loads the demo catalog (`SEED_DEMO_DATA=true`, the default)
and logs the catalog row counts.

### Tests

```powershell
cd backend; $env:TEST_DATABASE_URL = "postgres://eneba:eneba@localhost:5432/eneba?sslmode=disable"; go test -count=1 ./...
```

Integration tests create a throw-away database per test on that server and drop it afterwards.
Without `TEST_DATABASE_URL` they are skipped locally; in CI they run against a `postgres:17` service.

```powershell
cd frontend; npm test
```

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
    order_items ||--|{ keys   : "delivers"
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
        bigint retail_price_cents
        text edition_group "same title, other platform/region" }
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
        text status "available | reserved | sold"
        bigint order_item_id FK "set while reserved/sold" }
    users { bigint id PK
        text email UK
        text password_hash }
    sessions { bytea token_hash PK
        bigint user_id FK
        timestamptz expires_at }
    orders { bigint id PK
        bigint user_id FK
        text status "pending | paid | fulfilled | failed | expired"
        bigint total_cents
        uuid idempotency_key "UK with user_id"
        bytea request_hash "SHA-256 of the cart"
        text failure_reason }
    order_items { bigint id PK
        bigint order_id FK
        bigint offer_id FK "UK with order_id"
        int quantity "1-10"
        bigint unit_price_cents "price at purchase"
        text product_name "copied at purchase"
        text seller_name "copied at purchase" }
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

Built so far:
- the catalog tables (top half), in [`00002_catalog.sql`](backend/db/migrations/00002_catalog.sql)
  and [`00003_product_edition_group.sql`](backend/db/migrations/00003_product_edition_group.sql);
- `users` and `sessions`, in [`00004_auth.sql`](backend/db/migrations/00004_auth.sql);
- `orders`, `order_items` and `keys.order_item_id`, in [`00005_orders.sql`](backend/db/migrations/00005_orders.sql).

Homepage blocks arrive with their feature.

| Relationship | Meaning |
|---|---|
| platforms → products | Every product activates on exactly one platform (Steam, PSN, …); a platform has many products. |
| regions → products | Every product is locked to one region (GLOBAL, EUROPE, …); a region has many products. |
| products → offers | A product is sold through 0..n offers, one per seller, so buyers can compare prices. |
| sellers → offers | A seller lists many offers, but at most one per product (`UNIQUE (product_id, seller_id)`). |
| offers → keys | An offer's stock is its keys; each key belongs to exactly one offer. |
| users → sessions | A signed-in browser holds one session; a user can have several (devices). |
| users → orders | A user places many orders; checkout and order history require sign-in. |
| orders → order_items | An order has one or more items, one per offer bought (with a quantity). |
| offers → order_items | Each item records which offer (seller + product) was bought, at what price. |
| order_items → keys | An item owns exactly `quantity` keys. A key points to at most one item (`keys.order_item_id`), so it can never be sold twice. |
| home_blocks → banners | A banner block shows its slides; the other blocks compute content from catalog/orders data. |

**Key decisions**
- **Each platform/region edition is its own product**, as on Eneba ("Elden Ring (PC) Steam Key GLOBAL"
  vs "… (PS5) PSN Key EUROPE"). A key only works on one platform in one region, so price, stock,
  filters and search results are naturally per edition.
- **Editions are linked by `products.edition_group`.** Migration `00003` adds a nullable slug column
  (`elden-ring`) and an index. All products with the same group are editions of one title, and the
  product page's "Other editions" switcher lists them with live prices.
  - **New migration, not an edit.** Migrations that already ran (including on Neon) are never
    changed; `00003` only adds a column.
  - **A column, not a `titles` table.** For now we only need "find my siblings". If titles ever get
    data of their own (artwork, genres), this column becomes a foreign key to a `titles` table.
  - **Filled by the seed.** New rows get it on insert. Existing rows (the live database seeded
    before `00003`) are backfilled with `UPDATE … WHERE edition_group IS NULL`. That only fills
    gaps and never overwrites, so re-running the seed still changes nothing. A test covers a
    pre-`00003` database with one hand-edited value.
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
- The demo catalog (88 products, 6 platforms, 5 regions, 6 fictional sellers, 1–5 offers per
  product, 0–15 fake `DEMO-…` keys per offer, 26 offers out of stock) is defined in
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

### API

All endpoints are under `/api`, return JSON, and use prices in integer cents. Errors are
`{"error": "…"}` with status 400 (invalid parameter) or 404 (unknown product).

| Method & path | Purpose | Example |
|---|---|---|
| `GET /api/products` | Store listing: filters, search, sort, pagination | `/api/products?platform=steam,xbox&region=global&kind=game&max_price=2000&sort=discount` |
| `GET /api/products?q=…` | Search (typo-tolerant) | `/api/products?q=eldn%20ring` → Elden Ring editions first |
| `GET /api/products/{slug}` | Product page: details, all offers (with stock) and all `editions` | `/api/products/minecraft-ps5-psn-key-europe` |
| `GET /api/filters` | Filter panel: facet counts + price range | `/api/filters` |
| `GET /api/covers/{slug}.svg` | Generated cover image | `/api/covers/elden-ring-pc-steam-key-global.svg` |
| `GET /api/health` | API + database health | `/api/health` |
| `POST /api/auth/register` | Create an account and sign in (sets the session cookie) | `{"email":"…","password":"…"}` → 201, 400, 409 |
| `POST /api/auth/login` | Sign in | → 200, or 401 `invalid email or password`, 429 when rate-limited |
| `POST /api/auth/logout` | Sign out (deletes the session, clears the cookie) | → 204 |
| `GET /api/auth/me` | The signed-in user | → 200 `{"user":{…}}` or 401 |
| `POST /api/checkout` | Buy the cart (sign-in + `Idempotency-Key` header) | `{"items":[{"offer_id":54,"quantity":1}],"payment":"success"}` → 201, 402, 409, 422 |
| `GET /api/orders` | My orders, newest first | → 200 `{"orders":[…]}` |
| `GET /api/orders/{id}` | One of my orders with its items and keys | → 200, or 404 (also for someone else's order) |

All `POST`/`PUT`/`PATCH`/`DELETE` requests must be `Content-Type: application/json` (415 otherwise),
which is part of the CSRF protection described under *Authentication*.

`/api/products` parameters:

| Param | Values | Notes |
|---|---|---|
| `platform`, `region`, `kind` | comma-separated slugs, e.g. `steam,xbox` | OR within a param, AND across params; unknown slug → 400 |
| `min_price`, `max_price` | cents, ≥ 0 | compared with the cheapest in-stock offer |
| `q` | 2–100 characters | search |
| `sort` | `relevance`, `price_asc`, `price_desc`, `newest`, `discount`, `name` | default: `relevance` with `q`, `newest` without |
| `page`, `page_size` | `page` ≥ 1; `page_size` 1–48, default 24 | response has `total`, `total_pages` |

Each item has `slug`, `name`, `image_url`, `platform`, `region`, `kind`, `release_date`,
`retail_price_cents`, `lowest_price_cents`, `discount_percent`, `offer_count` and `in_stock`.

### Search
- **One query, three tiers.** A product matches if its name contains the text (`ILIKE '%q%'`) **or**
  fuzzily matches it (`q <% name`, pg_trgm word similarity). It is ranked
  `2 (name starts with q) / 1 (contains q) / 0` **+** `word_similarity(q, name)`, so "elden" puts
  "Elden Ring…" first, and "eldn ring" still finds it through the fuzzy part.
- **`word_similarity`, not `similarity`.** It compares the query with the best-matching *part* of the
  name, so a short query isn't penalised by the long edition suffix ("… (PC) Steam Key GLOBAL").
- **Threshold 0.5** (Postgres default: 0.6), chosen by measuring the seed data:

  | Query | Intended match scores | Best wrong match |
  |---|---|---|
  | `eldn ring` | 0.615 | 0.200 |
  | `cyberpnk` / `cybrpunk` | 0.667 / 0.583 | 0.111 |
  | `minecrat` / `mincraft` | 0.778 / 0.583 | 0.154 |
  | `mario cart` | 0.571 | 0.273 |
  | `stardw` | 0.714 | 0.571 (Starfield) |

  At 0.6 the common one-letter typos (`mincraft`, `cybrpunk`, `mario cart`) would be missed. Below 0.5
  unrelated names start to appear. Wrong matches above 0.5 are rare and rank below the real ones.
  Not caught: very broken input like `eldin rng` (0.31) or missing spaces like `callofduty` (0.41).
- **The threshold is set per transaction** (`set_config('pg_trgm.word_similarity_threshold', '0.5', true)`),
  so it resets at COMMIT and can't leak to other requests on a pooled connection (Neon uses PgBouncer).
  Using the `<%` operator, rather than `word_similarity(…) > 0.5`, lets Postgres use the trigram GIN index.
- **User input is literal.** `%`, `_` and `\` are escaped before building LIKE patterns, and every
  value is a bound `$n` parameter. `q=%%` matches nothing instead of everything (tested).
- Minimum 2 characters: shorter queries produce almost no trigrams and would match noise.

### Filtering, sorting, pagination
- **Out-of-stock products are listed last, not hidden.** A buyer searching for a specific game should
  see that it exists (and come back later), rather than get "no results". It also keeps totals stable
  as stock changes. Every sort puts in-stock products first; within each group the chosen sort applies.
- **The listing price is the cheapest offer that has available keys**: one `LATERAL` sub-query per
  product (`min(price)` over offers with `EXISTS` an available key). The price filter and price sort
  use it, so out-of-stock products drop out of price filters. `offer_count` counts only offers
  with stock.
- **`discount_percent`** = `100 × (retail − lowest) / retail`, rounded half up with integer math, and
  never below 0 (some offers are above retail). The SQL and Go versions use the same formula, so the
  card and the product page always agree (tested for every product).
- **Filters are validated, not ignored.** An unknown platform/region/kind slug returns 400 listing the
  allowed values, instead of quietly returning an empty page.
- **Offset pagination** (`LIMIT/OFFSET`, with `page` and `total_pages`) rather than keyset/cursor:
  - The store UI needs numbered pages and "page 3 of 4", which keyset pagination can't do without
    extra queries.
  - The catalog is small (dozens to a few thousand rows), so `OFFSET` costs nothing noticeable.
  - Results stay deterministic because every `ORDER BY` ends with `id` as a tie-breaker.
  - Keyset pagination would win for infinite scroll over large or fast-changing data (no skipped or
    duplicated rows when items move between pages, and constant cost per page).
- `total` comes from `count(*) OVER ()` in the same query (one round trip). Only a page past the end
  runs a separate count.
- **Facet counts in `/api/filters` are static** (whole catalog), not reactive to the other selected
  filters. Reactive ("disjunctive") counts need one extra grouped query per facet, each excluding its
  own filter. That roughly doubles the work per filter change and adds a lot of code to explain, for
  little gain on 88 products. It's worth revisiting if the catalog grows.

#### Store page: the URL is the state
Every filter, search, sort and page of the store lives in the query string, for example
`/store?q=elden&platform=steam,playstation&min_price=1000&sort=price_asc&page=2`. There's no copy of
the filters in React state. [`storeState.ts`](frontend/src/features/store/storeState.ts) is the only
code that reads or writes those parameters:

```
URL ──parseStoreParams()──► StoreState ──toProductQuery()──► GET /api/products
 ▲                              │
 └────── navigate(storeHref(changeFilters(state, …))) ◄── a checkbox, chip, sort or page click
```

1. **Read.** `useSearchParams()` gives the current query. `parseStoreParams` turns it into a typed
   `StoreState` and never throws:
   - unknown or malformed values (`sort=bogus`, `kind=hardware`, `page=0`, `min_price=-5`,
     platforms that `/api/filters` doesn't list) are dropped and defaults are used;
   - sort and kind values are checked with type guards against the same constant lists that define
     their TypeScript types, so there's no unchecked `as`.
2. **Fetch.** `toProductQuery(state)` is both the TanStack Query cache key and the API request.
   `placeholderData: keepPreviousData` keeps the previous results on screen, dimmed with an
   "Updating…" indicator, while the next page or filter loads. Nothing flashes back to skeletons.
3. **Write.** A control never edits the URL itself. It calls `update(s => changeFilters(s, …))`,
   which computes the next state (any filter change resets `page` to 1) and navigates to its
   canonical URL. That creates a history entry, and the layout scrolls to the top.
   - Updates are functions applied to the *latest requested* state. React Router runs navigations
     as transitions, so two quick checkbox clicks would otherwise both start from the old URL, and
     the second would undo the first. We found this while testing, and the fix is in `StorePage`.
4. **Canonicalise.** A messy link (wrong key order, defaults spelled out, invalid values) is
   rewritten to its canonical form with `replace`, so the address bar always matches what's shown
   and no junk history entry is added. A page past the end jumps to the last real page.

As a result, reload, back/forward and shared links restore exactly the same view. The price boxes
are the one local state: they hold the text being typed and convert it to cents
(`parseEuroToCents`: digits are parsed as integers, never as a float) only on Enter or blur. This
avoids a request and a history entry on every keystroke.

**Numbered pagination rather than infinite scroll:**
- Every page has its own URL, so it can be shared or bookmarked, and Back returns to the exact page.
  With infinite scroll, "the 60th item" has no address, and going back usually loses your position.
- The footer stays reachable.
- Screen-reader and keyboard users get real links and `aria-current="page"` instead of content
  appearing as they scroll.
- It matches the reference (eneba.com paginates its store) and the API's offset pagination.
  Infinite scroll suits feeds that are browsed rather than searched.

### Testing
- Unit tests for pure logic (catalog generation, cover rendering and escaping, error mapping).
- Integration tests against a real Postgres (`internal/database/dbtest`): each test gets its own
  freshly migrated database. They cover:
  - seed idempotency, sold keys surviving a re-seed, every catalog constraint;
  - the catalog API over HTTP: each filter is checked against the full listing filtered in Go, every
    sort order, pagination, typo and partial searches, LIKE escaping, 400s and 404, and that the
    detail and listing numbers agree.
- They run in CI with a `postgres:17` service.
- Frontend unit tests with **Vitest** (Node environment, no DOM library): URL ↔ store-state parsing
  and serialising (round-trips, invalid input, canonical form, page reset), pagination items, and
  euro ↔ cents conversion including float traps like `0.29`. Run with `npm test`; CI runs them.
- More frontend tests: the cart reducer (add, stock and per-offer limits, remove, corrupt or
  tampered `localStorage`), and `discountPercent`, which must give exactly the API's numbers.
- Cover layout tests (Go): every line of long and pathological titles fits inside the margins.
- Checkout integration tests (Go, real Postgres): 10 concurrent buyers for 1 key, idempotent
  replays and double clicks, declined payments, expired reservations, prices from the database,
  and order privacy. See *Checkout → Tests*. Vitest covers the Idempotency-Key handling.

### Product page
- **Layout like the reference.**
  - Top: breadcrumbs (Home › Store › platform › name), the cover, and the title.
  - Under the title: info blocks for the region (GLOBAL, or a pink "region-locked" warning), where
    to activate or redeem, instant delivery, and the release date.
  - Then the edition switcher, the description, and the offer list: a "Recommended offer" plus
    "N other offers", with out-of-stock offers last and disabled.
  - Last: "You may also like", six products from the same platform.
- **Buy box.** It shows the best offer's seller and rating, the struck-through retail price, the
  discount, the big price, a yellow **Buy now**, an add-to-cart icon button, and "+N offers from €X"
  (jumps to the list).
  - Desktop: it's `sticky` in the right column, so the price stays in view while scrolling offers.
  - Phones: it moves under the title, and a fixed bottom bar keeps price + Buy now one tap away.
    The page has extra bottom padding so the bar never covers the footer.
- **States.** A skeleton while loading. An error with "Try again". A real 404 page for unknown slugs,
  and a 404 is not retried. Each product sets `document.title`.

### Authentication
Server-side sessions in Postgres and an HttpOnly cookie. There are no JWTs. A session row can be
deleted at any time (logout, "sign out everywhere", a banned user), and that takes effect
immediately. A JWT would stay valid until it expires, unless we added a blocklist, which is a
session table again.

**The flow, step by step**
1. **Register** (`POST /api/auth/register`, JSON).
   - The email is trimmed and format-checked, and the password must be 8–72 bytes.
   - The password is hashed with bcrypt, which adds its own random salt.
   - We insert the user. A unique index on `lower(email)` makes `Ann@x.com` and `ann@x.com` the
     same account; a duplicate gives 409.
   - Then step 3 runs, so the new user is signed in.
2. **Login** (`POST /api/auth/login`).
   - We look up the user by `lower(email)` and check the password with bcrypt.
   - An unknown email gets the same `401 invalid email or password` as a wrong password, *after a
     bcrypt comparison against a dummy hash*. Both answers then take the same time, so response
     time can't reveal which emails have accounts.
   - Expired sessions are deleted (indexed `DELETE … WHERE expires_at <= now()`), then step 3 runs.
3. **Start a session.**
   - We generate 32 random bytes (`crypto/rand`) as the token.
   - The database stores only `SHA-256(token)`, with the user id and `expires_at = now + 30 days`.
   - The browser gets the token in a cookie: `session=<token>; HttpOnly; Secure; SameSite=Lax;
     Path=/; Max-Age=2592000`.
4. **Every request.**
   - Middleware `LoadUser` reads the cookie, hashes it and looks up a non-expired session. If one
     exists, it puts the user in the request context.
   - `RequireAuth` (used by `/api/auth/me` now, and by orders and checkout later) answers 401 when
     there's no user.
5. **Logout** (`POST /api/auth/logout`): deletes the session row and expires the cookie. A copied
   cookie stops working at that moment.
6. **Frontend.**
   - `useAuth` asks `GET /api/auth/me` who is signed in; JavaScript never sees the token.
   - `ProtectedRoute` sends signed-out users from `/checkout` or `/orders` to
     `/login?next=/checkout`, and the login page sends them back afterwards.
   - The `localStorage` cart is untouched by sign-in and sign-out.

**Decisions**
- **Only a hash of the session token is stored.** If the `sessions` table leaks (backup, dump,
  SQL injection), the attacker gets hashes, and those can't be turned back into cookies. Plain
  SHA-256 is enough: the token is 256 random bits, so there's nothing to guess. Passwords are
  different, because people choose guessable ones; that's why they get slow bcrypt.
- **bcrypt cost 10, measured.** Timings on a container limited to `--cpus=0.1`, about Render's free
  tier ([benchmark](backend/internal/auth/bcrypt_bench_test.go)):

  | Cost | This PC | 0.1 CPU |
  |---|---|---|
  | 10 | 56 ms | 0.55 s |
  | 11 | 109 ms | 1.15 s |
  | 12 | 238 ms | 2.3 s |

  Cost 10 keeps a login under a second on the real server. Each +1 doubles the work for us and
  for an attacker who has stolen the hashes. Cost 12 would mean 2.3 s per login there, and it
  would make every login request a much heavier load on a tiny CPU. It's configurable
  (`BCRYPT_COST`), so a bigger server can raise it.
- **The 72-byte password limit.** bcrypt ignores everything after the first 72 bytes, so two long
  passwords that differ only after byte 72 would both be accepted. We reject longer passwords
  instead of silently truncating them. It's 72 *bytes*, not characters: `ą` is 2 bytes in UTF-8.
  The frontend checks this with `TextEncoder`, and so does the server.
- **Cookie flags.**
  - `HttpOnly`: JavaScript can't read the cookie, so an XSS bug can't steal it.
  - `Secure`: the cookie is only sent over HTTPS. Turn it off locally with `COOKIE_SECURE=false`.
  - `SameSite=Lax`: the cookie isn't sent on cross-site POSTs.
  - The cookie is first-party because of the same-origin setup (Vercel rewrites `/api/*` to Render).
- **CSRF: `SameSite=Lax` plus JSON-only mutations.**
  - Cross-site, a browser can only send "simple" requests with cookies: forms and plain fetches.
    Those can't carry `Content-Type: application/json`.
  - JSON from another site needs a CORS preflight, which this API never grants.
  - `httpx.RequireJSON` answers 415 to any other content type.
  - `SameSite=Lax` already keeps the cookie off cross-site POSTs.
  - Two independent layers, and no CSRF tokens to manage.
- **Open redirects are blocked.** `?next=` comes from the URL. `safeNext` only allows plain
  same-site paths: no `https://…`, `//host`, `/\host` or `javascript:`, and no looping back to
  `/login`. Anything else goes to `/`. Otherwise our real login page could forward a freshly
  signed-in user to a phishing site.
- **Rate limit.** Login and register allow 10 requests per minute per IP, using an in-memory fixed
  window, and answer 429 with `Retry-After`.
  - **Reading the client IP behind Vercel.** Proxies add entries to `X-Forwarded-For`, and entries
    further left can be written by the client. So we take the entry `TRUSTED_PROXY_HOPS` places
    from the right.
  - **The hop count was measured, not guessed.** After deploying, a temporary log line recorded
    only the *number* of `X-Forwarded-For` entries (never an address), and was then removed:

    | Request | Entries |
    |---|---|
    | Through Vercel | **4** |
    | Through Vercel with 1 or 2 forged entries | still 4: Vercel overwrites the header |
    | Straight to the Render URL | 3, or 4 with a forged entry, which is passed through |

    So `TRUSTED_PROXY_HOPS=4` picks the real client for traffic through Vercel. My first guess
    of 2 (Vercel + Render's load balancer) was wrong: it picked a proxy's address, so every
    visitor would have shared one rate-limit bucket.
  - **Limits.**
    - Someone calling the `onrender.com` URL directly can forge the header and choose their own
      bucket. Closing that means only accepting traffic through Vercel, for example with a
      shared secret header added at the edge.
    - Counters live in one process: several instances would each count separately, and a
      restart resets them.
    - Users behind one NAT share a bucket, and IPv6 users can rotate addresses.
    - A real deployment would use Redis or the database, plus account lockout or CAPTCHA.
- **Duplicate email is a 409**, which reveals that an address has an account. That's the normal
  sign-up UX; the rate limit makes it expensive to abuse at scale.
- **Nothing secret is logged.** The request log has method, path, status and timing only: no
  bodies, cookies or headers. Tokens never leave the cookie and the hash function.
- **Tests.** Go integration tests cover:
  - register → me → logout → me = 401, and that the cookie flags and 30-day Max-Age are right;
  - that only `SHA-256(token)` is stored;
  - a case-insensitive duplicate (409) and validation errors (400, including 73-byte and multi-byte
    passwords);
  - identical errors for a wrong password and an unknown email;
  - an expired session (401) and its cleanup on login, and a forged cookie;
  - 415 for non-JSON POSTs, and the rate limit (also with a spoofed header).

  Vitest covers `safeNext` (21 cases) and the form validation.

### Cart (client side)
- **Storage.** [`cartReducer.ts`](frontend/src/features/cart/cartReducer.ts) is a pure reducer, and
  the cart is saved in `localStorage` as `{offerId, productSlug, quantity}`. Other open tabs stay in
  sync through the `storage` event.
- **It stores offer ids, not prices.**
  - Prices and stock change: a seller reprices, or another buyer takes the last key.
  - `localStorage` is editable by the user.
  - So `/cart` always shows live prices and stock from the API, and checkout recomputes the
    total and reserves keys on the server. A stored price would be stale at best and a tampering
    vector at worst.
- **Limits.** Quantity is capped by the offer's stock and by 10 per offer. The cart page also lowers
  quantities when live stock has dropped.
- **Unavailable lines stay visible.** A line whose offer vanished or sold out is kept and marked
  "Not available any more" rather than silently deleted; we found and fixed that bug while testing.
- **Untrusted storage.** Bad JSON, a wrong shape, invalid ids, slugs or quantities, and duplicates
  are all dropped or merged without throwing, and storage being unavailable (private mode) just
  means an in-memory cart.

### Checkout
Code: [`backend/internal/orders`](backend/internal/orders) (handler → service → store),
schema: [`00005_orders.sql`](backend/db/migrations/00005_orders.sql), UI:
[`features/checkout`](frontend/src/features/checkout) and [`features/orders`](frontend/src/features/orders).
Screenshots: [`checkout-1-cart`](docs/design/implementation/checkout-1-cart.jpg),
[`checkout-2-payment`](docs/design/implementation/checkout-2-payment.jpg),
[`checkout-3-keys`](docs/design/implementation/checkout-3-keys.jpg),
[`checkout-4-orders`](docs/design/implementation/checkout-4-orders.jpg),
[`checkout-declined`](docs/design/implementation/checkout-declined.jpg),
[`checkout-out-of-stock`](docs/design/implementation/checkout-out-of-stock.jpg)
(references: `Screenshot 2026-12-01 011953.png` and `012007.png`).

#### Order state machine

```mermaid
stateDiagram-v2
    [*] --> pending: transaction 1 — order + items created, keys reserved
    pending --> paid: payment approved (transaction 2)
    paid --> fulfilled: keys sold, same transaction 2
    pending --> failed: payment declined — keys back on sale
    pending --> expired: still pending after 15 min — keys back on sale
    fulfilled --> [*]
    failed --> [*]
    expired --> [*]
```

| State | Keys of the order | Meaning |
|---|---|---|
| `pending` | `reserved`, linked to the order's items | Keys are held for this buyer while the payment runs. |
| `paid` | `reserved` | Payment approved. Only visible inside transaction 2, which moves straight on to `fulfilled`. It is a separate state so a future asynchronous fulfilment (e.g. a supplier API) fits without schema changes. |
| `fulfilled` | `sold` | Keys delivered; they are shown on the order page. |
| `failed` | back to `available`, unlinked | Payment declined; `failure_reason` says why. |
| `expired` | back to `available`, unlinked | The checkout never finished (server died, payment timed out). |

Every transition is an `UPDATE … WHERE status = 'pending'`, so a state only moves forward and two
actors (the payment result and the expiry sweep) can't both win. The database enforces the rest:
`failure_reason` is set exactly for `failed`/`expired` (CHECK), an `available` key has no order item
and a `reserved` key always has one (CHECKs on `keys`).

#### `POST /api/checkout`, step by step
Request: `{"items":[{"offer_id":54,"quantity":1}],"payment":"success"|"decline"}`, signed in, with
header `Idempotency-Key: <UUID>` that the client makes per attempt.

0. **Validate** (400): the key is a UUID; 1–20 lines; quantity 1–10; no offer twice; payment is one
   of the two test values. Unknown JSON fields are rejected, so a client that sends a price gets a
   400 instead of having it silently ignored. Lines are sorted by offer id (see "lock order" below).
   A SHA-256 of the normalised request (sorted lines + payment) is the request fingerprint.
1. **Release stale reservations** (see *Expiry*), so keys from dead checkouts are available again.
2. **Transaction 1 — reserve.**
   - **Idempotency check:** an order with this `(user_id, idempotency_key)` exists → same fingerprint:
     return that order (no new order, no second payment); different fingerprint: 422.
   - **Prices come from the database:** `SELECT price_cents, product name, seller name FROM offers
     JOIN products JOIN sellers WHERE id = ANY($ids)`. The client never sends prices; the total is
     `Σ price × quantity` computed in Go with integers. Unknown offer → 400.
   - **Insert the order** (`pending`, total, key, fingerprint). The unique index on
     `(user_id, idempotency_key)` makes a parallel request with the same key wait here and then
     fail with a unique violation; it then returns the winner's order instead (see *Idempotency*).
   - **Reserve keys, per offer** — the core query:
     ```sql
     SELECT id FROM keys            -- only the key ids; codes are never loaded at this point
     WHERE offer_id = $1            -- this seller's keys for this product
       AND status = 'available'     -- not reserved by another checkout, not sold
     ORDER BY id                    -- deterministic: oldest keys first
     LIMIT $2                       -- as many as the buyer asked for, no more
     FOR UPDATE SKIP LOCKED         -- lock the rows we take; skip rows other checkouts hold
     ```
     If any offer returns fewer rows than requested, the function returns an error, which
     **rolls back the whole transaction** (the order row too) and answers **409** with
     `{"shortages":[{"offer_id":13,"requested":2,"available":1}]}` — how many keys could be
     reserved right now. Nothing is left half-reserved.
   - **Insert the items and link the keys:** one `order_items` row per offer (quantity, unit price
     and names copied), then `UPDATE keys SET status='reserved', order_item_id=$item WHERE id = ANY($ids)`.
   - **Commit.** The row locks are released; the keys are now `reserved`, so no other checkout's
     `WHERE status = 'available'` will match them.
3. **Payment, outside any transaction.** `PaymentProvider.Charge(ctx, {order, amount, method})`.
   A real provider is a slow network call (hundreds of ms to seconds, sometimes a timeout). Inside a
   transaction it would hold row locks and a pooled connection for that whole time, blocking other
   buyers and exhausting the pool (we run with 5 connections on Render). The reservation from step 2
   is what keeps the keys ours meanwhile — that's what the `reserved` state is for.
   The demo uses `SimulatedProvider`: a 400 ms delay, then approved or declined as the buyer chose.
   From here on the request context is detached (`context.WithoutCancel` + 30 s timeout): if the
   buyer closes the tab, the purchase still finishes instead of stopping between "charged" and
   "recorded".
4. **Transaction 2 — finish.**
   - Approved: `UPDATE orders SET status='paid' WHERE id=$1 AND status='pending'`, keys
     `reserved → sold`, then `status='fulfilled'` — all or nothing.
   - Declined: order `failed` with the reason, keys back to `available` with `order_item_id = NULL`.
   - If the order is no longer `pending` (the sweep expired it because payment took > 15 min), no
     keys are delivered and the API answers 409. A real shop would refund here; this is logged.
5. **Response**, derived from the order's state so a replay gets the same answer: `fulfilled` → 201,
   `failed` → 402 (`{"error":"payment declined","order":…}`), `expired` → 409, still `pending` (a
   parallel request with the same key is mid-payment) → 202. A replay also has the header
   `Idempotent-Replayed: true`.

#### `SKIP LOCKED` vs plain `FOR UPDATE`
Both lock the selected rows until the transaction ends, so two transactions can never reserve the
same key. The difference is what happens when a row is **already locked** by another checkout:
- **`FOR UPDATE` waits.** Ten buyers of the same offer all try to lock the same first key
  (`ORDER BY id LIMIT 1`). Buyer 1 gets it; buyers 2–10 queue behind buyer 1's whole transaction.
  When buyer 1 commits, Postgres re-checks the row for buyer 2, sees `status = 'reserved'`, and
  drops it — buyer 2's `LIMIT 1` then returns **zero rows** even if the offer has 50 more free keys
  (the LIMIT was applied before the wait). So plain `FOR UPDATE` serialises all buyers of an offer
  and can report false "out of stock".
- **`SKIP LOCKED` skips.** Buyer 2 simply doesn't see buyer 1's locked row and takes the next free
  key straight away. Buyers of the same offer proceed in parallel, each with different keys, and
  "fewer rows than asked" really means "not enough free keys right now" — no waiting, no false
  negatives. This is the standard Postgres job-queue pattern, and key stock is exactly a queue.
- The trade-off: a skipped row might be released a moment later (the other buyer's payment is
  declined), so a buyer can get a 409 for a key that becomes free again. That's correct behaviour
  for a reservation system; the 409 tells them what is left, and retrying works.
- **Lock order:** lines are sorted by offer id, so two multi-offer checkouts always lock in the
  same order; with `SKIP LOCKED` they wouldn't deadlock anyway, but the order row and items are
  written in a predictable order too.

#### Idempotency
- The **client** makes one UUID per checkout *attempt* and keeps it in `sessionStorage`
  ([`idempotency.ts`](frontend/src/features/checkout/idempotency.ts)) together with a fingerprint
  of the cart + payment choice. The key is stored *before* the request is sent.
  - Double click, network error, reload mid-payment → the next press reuses the same key → the
    server returns the original order. The Pay button is also disabled while paying.
  - A final answer (paid, declined, out of stock, expired) retires the key: trying again is a new
    purchase. Changing the cart or the payment choice also gets a new key.
  - `sessionStorage`, not `localStorage`: it survives a reload but isn't shared between tabs.
- The **server** stores the key with a unique `(user_id, idempotency_key)` index — scoped per user,
  so one user can't collide with (or probe) another's keys — and a SHA-256 of the request. Same key +
  same request → the original order (201/402/… exactly as the first time). Same key + different
  cart → **422**: the client has a bug, and guessing which request it meant would be worse.
- Two requests with the same key **at the same time**: the second one's `INSERT` blocks on the
  unique index until the first transaction commits, then fails with a unique violation, and the
  service returns the first one's order (202 while it's still paying, then 201).

#### Expiry (reservations older than 15 minutes)
A data-modifying CTE does it in one atomic statement, on **startup** and **before every checkout**:
```sql
WITH expired AS (
    UPDATE orders SET status = 'expired', failure_reason = 'reservation expired', updated_at = now()
    WHERE status = 'pending' AND created_at < now() - make_interval(secs => $1)
    RETURNING id
)
UPDATE keys k SET status = 'available', order_item_id = NULL
FROM order_items oi
WHERE k.order_item_id = oi.id AND oi.order_id IN (SELECT id FROM expired) AND k.status = 'reserved'
```
It uses the partial index `orders (created_at) WHERE status = 'pending'`, so it stays cheap however
many old orders there are. Running it before each checkout (instead of a background job) means the
free-tier instance needs no scheduler and a sleeping instance can't miss a run. A normal checkout
takes under a second, so 15 minutes only ever catches dead ones.

#### Why order items copy the product name, seller name and price
An order is a **record of what happened**, like a receipt. The catalog keeps changing: prices
change daily, a product can be renamed, a seller can rename or leave. If the order only stored
`offer_id`, last month's order would show today's price and name — or break when the offer is
deleted. So `unit_price_cents`, `product_name`, `product_slug` and `seller_name` are copied at
purchase time, and `total_cents` is stored on the order. `offer_id` stays as a foreign key for
reporting ("how many of this offer sold?"). A test changes the price after a purchase and checks
the order keeps the old one.

#### Someone else's order → 404, not 403
`GET /api/orders/{id}` runs `WHERE id = $1 AND user_id = $me`. Another user's order and a
non-existent id give the **same 404 with the same body**. A 403 would confirm "this order exists,
it's just not yours", which lets anyone enumerate order ids and learn how many orders the shop has
and when they were made (ids are sequential). The keys are the valuable part, so the safest answer
is to reveal nothing. Keys are only returned to the owner, and only for `fulfilled` orders.

#### Payment UI: no card fields
The payment step offers exactly two options, **"Test payment – succeeds"** and **"Test payment –
declined"**, and never shows card number, expiry or CVC fields. This site is public; a form that
looks like it takes cards would teach visitors to type real card data into a demo (and would put
us in PCI scope the moment one did), and it could be mistaken for a phishing page. Two clearly
labelled test buttons demonstrate both paths honestly, and the page says no money moves. A real
integration would redirect to the provider's hosted page (e.g. Stripe Checkout) so card data never
touches our servers either.

#### Frontend
- **Cart** (step 1): live prices; sold-out or vanished offers are flagged and block checkout until
  removed; "Checkout" goes to `/checkout` (signed out → login → back to `/checkout`).
- **Payment** (step 2), like the reference: stepper, payment options on the left, order summary on
  the right, "Pay €X". Outcomes:
  - success → cart cleared, redirect to `/orders/:id` showing the keys with **Copy** buttons;
  - declined → message, cart kept, try again (with a new key);
  - 409 → which offers are short and how many are left; the cart is lowered to what's left
    (sold-out lines stay, flagged) and the buyer reviews and pays again;
  - network/server error → "pressing Pay again is safe" (same key).
- **My orders** (`/orders`): date, status, number of keys, total; each opens the order page.
  A `pending` order page polls until it settles.
- Order ids can have gaps (e.g. #2 → #4): a checkout that hit 409 rolled back after taking an
  identity value. Identity sequences aren't transactional; that's expected and harmless.

#### Tests
[`orders_test.go`](backend/internal/orders/orders_test.go), against a real Postgres:
- **Concurrency:** an offer with 1 key, 10 goroutines (10 users) released at the same instant →
  exactly 1 order, 9 × 409 with `available: 0`, the key `sold` exactly once, no leftover orders or
  items from the losers. Repeated 10× in a row to check it isn't flaky.
- **Idempotency:** the same key twice → one order, byte-identical response, `Idempotent-Replayed`
  on the second; a different cart with the same key → 422; 5 parallel requests with one key → one
  key sold.
- **Declined payment** → order `failed`, keys `available` again and unlinked.
- **Expired reservation:** a checkout whose payment call fails stays `pending` with its key
  `reserved`; not yet released at once; after backdating it 16 minutes, the next checkout's sweep
  releases it and another buyer gets the key; the first order is `expired`. Plus: a reservation
  that expires *during* payment is not fulfilled.
- **Prices from the database:** the offer's price is changed before checkout and the order uses the
  new one; changed again after, and the order keeps what was paid.
- **Access:** signed out → 401; user B gets 404 for user A's order (same as a missing id) and an
  empty list; A's list is newest first.
- **Validation:** missing/invalid key, a client-sent price, unknown payment, empty cart, quantity 0
  and 11, duplicate offer, unknown offer → 400.
- Vitest: [`idempotency.test.ts`](frontend/src/features/checkout/idempotency.test.ts) — key reuse,
  new key after a final answer or a changed cart, broken storage, and the 409 → cart update.

#### Limitations
- The payment is simulated; there's no refund path (needed only if a payment outlives the 15-minute
  reservation, which the API reports as 409 and logs).
- If the payment call itself errors (provider down), the order stays `pending` until the sweep; the
  buyer can retry with the same key, which returns that pending order (202) rather than paying again.
- One currency (EUR), no tax/fees.

### Styling
Reference: the eneba.com screenshots in [`docs/design/`](docs/design/). Our result is in
[`docs/design/implementation/`](docs/design/implementation/). The tokens live in
[`frontend/src/styles/index.css`](frontend/src/styles/index.css) as Tailwind v4 `@theme` variables, so
`--color-card` becomes `bg-card`, `text-card` and `border-card`.

**How the values were taken.** Colors are not guessed: a small Node script decoded the PNGs
(built-in `zlib`, no packages) and took the most common pixel color in each area. Sizes are
estimated from the screenshots, some of which were taken at about 75 % browser zoom.

| Token | Value | Used for | Source |
|---|---|---|---|
| `page` | `#4618ac` | page and header background | measured |
| `subnav` | `#341281` | secondary navigation band | measured |
| `band` | `#311178` | darker alternating homepage section | measured |
| `panel` | `#5825cc` | filter sidebar, category tiles, mobile menu | measured |
| `raised` | `#3f169a` | tiles and inputs on panels | measured |
| `chip` | `#2c0e6c` | filter chips, skeletons, image placeholder | measured |
| `card` | `#1f0a4d` | product card body, active nav tab | measured |
| `footer` | `#150733` | footer | measured |
| `accent` | `#63e3c2` | teal card border on hover, badges, focus ring | measured |
| `accent-text` | `#23c299` | worldwide region (GLOBAL) | measured |
| `region-local` | `#e76a8c` | region-locked product (EUROPE, …) | measured |
| `lime` | `#84e916` | discount "-X%" | measured |
| `buy` | `#fad318` | yellow buy button, active nav text | measured |
| `cta` | `#cf2254` | red promo pill ("Top deals") | **approximated** (the pill has a gradient and glow) |
| `ink` / `ink-soft` / `ink-muted` / `ink-placeholder` | `#fff` / `#dcd8e6` / `#b3aac9` / `#aa95d9` | text levels | measured |
| `--font-sans` | Montserrat 400–800 | all text | **substitute**: Eneba's own font isn't free; Montserrat is the closest free bold geometric sans |
| `text-micro` / `meta` / `card-title` / `nav` / `price` / `section` | 10 / 11 / 13 / 14 / 22 / 24 px | strip / region & "From" / title / nav / price / headings | **approximated** |
| `radius-card` / `control` / `cta` | 0 / 2 / 4 px | cards / inputs & outlined buttons / pills & badges | **approximated** (Eneba is nearly square) |
| `container-shell` | 1080 px | header, sections, footer width | **approximated** (≈ 800 px at 75 % zoom) |

**What we deliberately don't copy.**
- Eneba's logo: we use our own text wordmark, `keymart.`, set in one constant (`src/lib/brand.ts`).
- Store and payment logos: platforms get generic icons, and payment methods are text marks.
- Game box art: product images are our generated SVG covers.

The footer says the site is an independent demo, not affiliated with Eneba.

**CSS decisions worth explaining.**
- **Product card.**
  - `aspect-[3/4]` reserves the cover's space before the image loads, so nothing shifts.
  - A two-line `line-clamp` title with a two-line `min-height` keeps every price in a row on the same baseline.
  - `tabular-nums` gives digits equal widths, so prices line up.
  - "Out of stock" takes the same line height as a price, so those cards don't make the row taller.
  - A transparent 1 px border becomes teal on hover, so the hover state doesn't shift the layout.
  - Regions use two colors: Eneba colors a region green when it works where the visitor is, and red when it might not. We don't know the visitor's country, so GLOBAL is teal and region-locked is pink.
- **Covers.** The platform strip is drawn over the bottom of the cover, so covers keep that area free. An `<img>` SVG can't use the page's web fonts, so covers use Arial/Helvetica.
- **Mobile header.** On mobile the search box gets `order-last w-full`, which wraps it onto its own row under the wordmark and icons; `md:order-none` puts it back inline. Below `md`, a slide-in menu replaces the secondary nav band.
- **Grid.** It goes from 2 to 6 columns (`sm:3 md:4 lg:5 xl:6`); the 1080 px shell fits six cards of about 170 px.
- **Font loading.** The font is `preload`ed in `index.html` and uses `font-display: swap`, so text renders immediately in a fallback font, then switches. It's one 38 KB variable file for all weights.
- **Accessibility.**
  - Every control has a visible `:focus-visible` ring in the accent color.
  - There's a skip link.
  - Cover images have empty `alt`, because the title right below already names the product.
  - Skeletons and hover zoom are turned off under `prefers-reduced-motion`.

### Still open
- **Scope** — what is built in depth, what is left out, and why.
- **Homepage blocks** — modular monolith; one module/endpoint/table per block, layout from the DB.
- **Server cart** — whether to move the cart server-side on sign-in (currently client-only, see above).
- **Known limitations / production next steps**

## AI usage

Built with Claude Code. Full conversation history: [`docs/ai-logs/`](docs/ai-logs/)
(export with `node scripts/export-chat-logs.mjs`).
Stack risks and the improvement checklist: [`docs/risks-and-recommendations.txt`](docs/risks-and-recommendations.txt).
