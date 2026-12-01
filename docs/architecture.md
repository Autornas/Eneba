# Architecture and decisions

The long write-ups behind the [README](../README.md): every design decision, with the reasoning,
trade-offs and tests for each feature. The README has the short version and links here.

## Hosting topology
Vercel rewrites `/api/*` to Render, so the browser sees one origin (first-party `SameSite=Lax`
cookies, no CORS). Render and Neon are both in Frankfurt. Cold starts are softened by a
keep-warm cron that calls `/api/livez`, which keeps Render awake without waking the database
(see [Free tier budget](#free-tier-budget-render--neon)).

## Data model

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
```

Built so far:
- the catalog tables (top half), in [`00002_catalog.sql`](../backend/db/migrations/00002_catalog.sql)
  and [`00003_product_edition_group.sql`](../backend/db/migrations/00003_product_edition_group.sql);
- `users` and `sessions`, in [`00004_auth.sql`](../backend/db/migrations/00004_auth.sql);
- `orders`, `order_items` and `keys.order_item_id`, in [`00005_orders.sql`](../backend/db/migrations/00005_orders.sql).

The homepage blocks are not in this diagram on purpose: each block owns its own Postgres
schema with no foreign keys into these tables. They are described under
[Homepage blocks](#homepage-blocks).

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

## Seed data & images
- The demo catalog (88 products, 6 platforms, 5 regions, 6 fictional sellers, 1–5 offers per
  product, 0–15 fake `DEMO-…` keys per offer, 26 offers out of stock) is defined in
  [`internal/seed`](../backend/internal/seed). Offer prices and key counts are derived from hashes of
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

## Query layer
Plain **pgx** with hand-written SQL instead of sqlc. The store needs optional filters and a dynamic
`ORDER BY`, which sqlc only handles with `(@x IS NULL OR …)` workarounds. pgx is already a
dependency and needs no code-generation step.

## API

All endpoints are under `/api`, return JSON, and use prices in integer cents. Errors are
`{"error": "…"}` with status 400 (invalid parameter) or 404 (unknown product).

| Method & path | Purpose | Example |
|---|---|---|
| `GET /api/products` | Store listing: filters, search, sort, pagination | `/api/products?platform=steam,xbox&region=global&kind=game&max_price=2000&sort=discount` |
| `GET /api/products?q=…` | Search (typo-tolerant) | `/api/products?q=eldn%20ring` → Elden Ring editions first |
| `GET /api/search/suggest?q=…` | Header suggestions: top 6 by the store's ranking + total (q < 2 chars → empty list) | `/api/search/suggest?q=eldn%20ring` |
| `GET /api/products/{slug}` | Product page: details, all offers (with stock) and all `editions` | `/api/products/minecraft-ps5-psn-key-europe` |
| `GET /api/filters` | Filter panel: facet counts + price range | `/api/filters` |
| `GET /api/covers/{slug}.svg` | Generated cover image | `/api/covers/elden-ring-pc-steam-key-global.svg` |
| `GET /api/health` | API + database health (status page) | `/api/health` |
| `GET /api/livez` | Process liveness, no database (Render health check, keep-warm) | `/api/livez` |
| `POST /api/auth/register` | Create an account and sign in (sets the session cookie) | `{"email":"…","password":"…"}` → 201, 400, 409 |
| `POST /api/auth/login` | Sign in | → 200, or 401 `invalid email or password`, 429 when rate-limited |
| `POST /api/auth/logout` | Sign out (deletes the session, clears the cookie) | → 204 |
| `GET /api/auth/me` | Who is signed in | → 200 `{"user":{…}}`, or 200 `{"user":null}` when signed out |
| `POST /api/checkout` | Buy the cart (sign-in + `Idempotency-Key` header) | `{"items":[{"offer_id":54,"quantity":1}],"payment":"success"}` → 201, 402, 409, 422 |
| `GET /api/orders` | My orders, newest first | → 200 `{"orders":[…]}` |
| `GET /api/orders/{id}` | One of my orders with its items and keys | → 200, or 404 (also for someone else's order) |
| `GET /api/home` | Homepage layout: enabled blocks in order | → `[{"id","type","title","endpoint","show_all"}]` |
| `GET /api/home/banners` | Hero + side banners in their date window | → `{"hero":{…},"side":[…]}` |
| `GET /api/home/shortcuts` | Icon row of store links | → `{"items":[{"id","label","icon","href"}]}` |
| `GET /api/home/deals` | Running deals, in stock only, with `ends_at` | → `{"items":[{"ends_at","product":{…}}]}` |
| `GET /api/home/bestsellers` | Ranked by units sold | → `{"items":[{"rank","product":{…}}]}` |
| `GET /api/home/gift-cards` | Gift card tiles | → `{"items":[{"color_from","color_to","product":{…}}]}` |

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

## Search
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

### Search suggestions (header autocomplete)

| Reference (eneba.com) | Ours |
|---|---|
| ![Eneba search dropdown](design/reference-search-dropdown.jpg) | ![Our search dropdown](design/implementation/search-1-desktop-dropdown.jpg) |

More screenshots:
- [keyboard highlight](design/implementation/search-2-keyboard-highlight.jpg);
- [no results](design/implementation/search-3-no-results.jpg);
- [phone](design/implementation/search-4-mobile.jpg);
- [error](design/implementation/search-5-error.png).

**API.** `GET /api/search/suggest?q=…` returns
`{"query", "items": [{slug, name, image_url, platform, lowest_price_cents}], "total"}`, with at most
6 items. ([`catalog/suggest.go`](../backend/internal/catalog/suggest.go))
- **Not a second search.** It calls the store's own `List` with `q`, `page_size=6` and the default
  relevance sort. So the dropdown and `/store?q=` always agree on what matches and in which order:
  in stock first, then prefix > contains > fuzzy (tested: the 6 items equal the store's first 6).
- **Input rules.** The text is trimmed and its spaces collapsed, exactly as the store does.
  - Under 2 characters gives `{"items": [], "total": 0}` with status 200, not a 400: the dropdown
    asks while the user is still typing, and one letter is a normal state.
  - Over 100 characters gives 400, like the store.
- **`Cache-Control: public, max-age=30`.** The answer is the same for every visitor. Typing
  "eld" → "eldn" → backspace → "eld" costs one request. The price shown is at most 30 s old, and
  checkout re-checks it anyway. Errors are not cached.

**Why it stays fast.**
- The search filter `name ILIKE '%q%' OR q <% name` is served by the trigram GIN index
  `products_name_trgm_idx`. `EXPLAIN` shows a `BitmapOr` of two index scans on it (when the table
  is big enough for the planner to prefer the index; with 88 rows a sequential scan is cheaper).
- So only matching products get the per-product stock/price lookup (`offers` by
  `(product_id, price_cents)`, `keys` by `(offer_id, status)`). The rows are then ranked, and
  `LIMIT 6` returns just the top.
- The one cost that grows with matches is `total` (`count(*) OVER ()` over all matches). It
  stays small because a 2+ character query with a 0.5 similarity threshold matches a narrow set.
- Locally the endpoint answers in about 13 ms (`eldn ring`).
- At a much larger catalog the next steps would be:
  - cap the count ("100+ results");
  - give suggestions an in-stock pre-filter;
  - keep a denormalised `lowest_price_cents` on `products`, so ranking needs no per-row lookup.

**Frontend** ([`features/search`](../frontend/src/features/search/)):
- **Debounce.** `useDebouncedValue` (200 ms, our own hook) turns "e-l-d-e-n" into one request.
  Its timing logic is `createDebouncer`, which is plain TypeScript so Vitest can drive it with
  fake timers.
- **Cancellation.** The query function passes TanStack Query's `AbortSignal` to `fetch`. When the
  text changes, the old query loses its observer and is aborted. Results are cached per query
  text, so a slow old answer can never replace a newer list.
  - Checked in the browser: I delayed the `q=holl` request by 1.5 s and kept typing to
    "hollow knight". The log showed `start holl → aborted holl → start hollow knight → answered`,
    and only "Hollow Knight" rows were shown. Thirteen keystrokes made two requests.
- **Dropdown.** Each row shows:
  - the cover;
  - the name, with the matched part bold (`highlightParts`): the whole query, plus each 2+
    letter word, so the typo `eldn ring` bolds "Ring", which is literally there);
  - the platform and the price (or "Out of stock").
  The last row is "See all results for “…” (N)" → `/store?q=`. The page behind is dimmed, as on
  the reference.
- **Keyboard and ARIA** (the WAI-ARIA combobox pattern): the input has `role="combobox"`,
  `aria-expanded`, `aria-controls` and `aria-autocomplete="list"`. The list is
  `role="listbox"` with `role="option"` rows. Focus never leaves the field; the highlighted row is
  `aria-activedescendant`. ([`comboboxState.ts`](../frontend/src/features/search/comboboxState.ts))
  - ↓ / ↑ move and wrap; ↓ on a closed list opens it.
  - Enter opens the highlighted product; with nothing highlighted, or on "See all", it searches
    the store.
  - Escape closes the list (without clearing the text, which `type="search"` would do).
  - Tab, or a click on the dimmed page, closes it. The page closes on its own *click*, not on
    mousedown, so the click can't fall through to a product card underneath.
  - A polite `role="status"` line announces "6 results, 6 shown…" when results arrive, not on
    every keystroke.
  - The keys are a pure reducer, so they're unit-tested.
- **States.**
  - "Searching…" before the first answer;
  - the previous list dimmed, with a spinner, while the next one loads;
  - "No results for “…” – try another spelling";
  - "Couldn't load suggestions. Press Enter to search the store."
- **Phones.** The list spans the search row's full width and scrolls within `70vh`. Tapping a row
  opens the product and closes the keyboard (`blur`).

Not built (seen on the reference):
- **Text completions above the products** ("elden ring steam", …). They need a query log or a
  terms table, which we don't have.
- **The struck retail price per row.** The suggest payload is kept to the fields the dropdown
  needs; the product page shows the discount.

## Filtering, sorting, pagination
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

### Store page: the URL is the state
Every filter, search, sort and page of the store lives in the query string, for example
`/store?q=elden&platform=steam,playstation&min_price=1000&sort=price_asc&page=2`. There's no copy of
the filters in React state. [`storeState.ts`](../frontend/src/features/store/storeState.ts) is the only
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

## Testing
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
- Search suggestions (Go): a typo finds Elden Ring; at most 6 items, the same as the store's first 6;
  under 2 characters → empty list; over 100 → 400; the cache header. Vitest: the debouncer with fake
  timers, the bold-match helper, the combobox keyboard reducer and the Enter target.
- Homepage integration tests (Go, through the production router): layout order and DB toggles,
  each block's data, bestsellers moving after a real purchase, and a check that no block queries
  another module's tables. Vitest covers the block registry. See *Homepage blocks → Tests*.

## Product page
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

## Authentication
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
   - `RequireAuth` (orders and checkout) answers 401 when there's no user. `/api/auth/me` is not
     behind it: "signed out" is a normal answer there (200 `{"user": null}`), not an error.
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
  tier ([benchmark](../backend/internal/auth/bcrypt_bench_test.go)):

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

## Cart (client side)
- **Storage.** [`cartReducer.ts`](../frontend/src/features/cart/cartReducer.ts) is a pure reducer, and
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

## Checkout
Code: [`backend/internal/orders`](../backend/internal/orders) (handler → service → store),
schema: [`00005_orders.sql`](../backend/db/migrations/00005_orders.sql), UI:
[`features/checkout`](../frontend/src/features/checkout) and [`features/orders`](../frontend/src/features/orders).
Screenshots: [`checkout-1-cart`](design/implementation/checkout-1-cart.jpg),
[`checkout-2-payment`](design/implementation/checkout-2-payment.jpg),
[`checkout-3-keys`](design/implementation/checkout-3-keys.jpg),
[`checkout-4-orders`](design/implementation/checkout-4-orders.jpg),
[`checkout-declined`](design/implementation/checkout-declined.jpg),
[`checkout-out-of-stock`](design/implementation/checkout-out-of-stock.jpg)
(references: `Screenshot 2026-12-01 011953.png` and `012007.png`).

### Order state machine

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

### `POST /api/checkout`, step by step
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

### `SKIP LOCKED` vs plain `FOR UPDATE`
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

### Idempotency
- The **client** makes one UUID per checkout *attempt* and keeps it in `sessionStorage`
  ([`idempotency.ts`](../frontend/src/features/checkout/idempotency.ts)) together with a fingerprint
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

### Expiry (reservations older than 15 minutes)
A data-modifying CTE does it in one atomic statement, on **startup**, **before every checkout**,
and every hour from the [maintenance loop](#maintenance-loop-why-a-restart-is-not-enough):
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
many old orders there are. Running it before each checkout means a buyer never waits on a
dead reservation, even if the instance just woke up. The loop also frees keys when nobody is
buying. A normal checkout takes under a second, so 15 minutes only ever catches dead ones.

### Why order items copy the product name, seller name and price
An order is a **record of what happened**, like a receipt. The catalog keeps changing: prices
change daily, a product can be renamed, a seller can rename or leave. If the order only stored
`offer_id`, last month's order would show today's price and name — or break when the offer is
deleted. So `unit_price_cents`, `product_name`, `product_slug` and `seller_name` are copied at
purchase time, and `total_cents` is stored on the order. `offer_id` stays as a foreign key for
reporting ("how many of this offer sold?"). A test changes the price after a purchase and checks
the order keeps the old one.

### Someone else's order → 404, not 403
`GET /api/orders/{id}` runs `WHERE id = $1 AND user_id = $me`. Another user's order and a
non-existent id give the **same 404 with the same body**. A 403 would confirm "this order exists,
it's just not yours", which lets anyone enumerate order ids and learn how many orders the shop has
and when they were made (ids are sequential). The keys are the valuable part, so the safest answer
is to reveal nothing. Keys are only returned to the owner, and only for `fulfilled` orders.

### Payment UI: no card fields
The payment step offers exactly two options, **"Test payment – succeeds"** and **"Test payment –
declined"**, and never shows card number, expiry or CVC fields. This site is public; a form that
looks like it takes cards would teach visitors to type real card data into a demo (and would put
us in PCI scope the moment one did), and it could be mistaken for a phishing page. Two clearly
labelled test buttons demonstrate both paths honestly, and the page says no money moves. A real
integration would redirect to the provider's hosted page (e.g. Stripe Checkout) so card data never
touches our servers either.

### Frontend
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

### Tests
[`orders_test.go`](../backend/internal/orders/orders_test.go), against a real Postgres:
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
- Vitest: [`idempotency.test.ts`](../frontend/src/features/checkout/idempotency.test.ts) — key reuse,
  new key after a final answer or a changed cart, broken storage, and the 409 → cart update.

### Limitations
- The payment is simulated; there's no refund path (needed only if a payment outlives the 15-minute
  reservation, which the API reports as 409 and logs).
- If the payment call itself errors (provider down), the order stays `pending` until the sweep; the
  buyer can retry with the same key, which returns that pending order (202) rather than paying again.
- One currency (EUR), no tax/fees.

## Homepage blocks

The homepage is a **layout** plus **independent blocks**. The layout says which blocks to show, in
which order, with which title. Each block has its own Go package, its own endpoint, its own
Postgres schema and its own seed. The frontend renders whatever the layout returns, and each block
fetches its own data.

```mermaid
flowchart LR
    subgraph Browser
        HP[HomePage] -->|1. GET /api/home| L
        HP -->|2. one request per block| B & S & D & BS & G
    end
    subgraph API["Go API (one binary today)"]
        L[layout] --- Ls[(schema layout)]
        B[banners] --- Bs[(schema banners)]
        S[shortcuts] --- Ss[(schema shortcuts)]
        D[deals] --- Ds[(schema deals)]
        BS[bestsellers] --- BSs[(schema bestsellers)]
        G[giftcards] --- Gs[(schema giftcards)]
        C[catalog] --- Cs[(products, offers, keys)]
        O[orders] --- Os[(orders, order_items)]
        D & BS & G -.->|"Cards(slugs)"| C
        O -.->|"OrderFulfilled(event)"| BS
    end
```

Solid lines are each module's own tables; dotted lines are the only ways modules talk to each
other. Both are Go interfaces, and both map 1:1 to a network call once a module is split out.

| Block | Package | Endpoint | Tables (own schema) | Needs from others |
|---|---|---|---|---|
| layout | [`home/layout`](../backend/internal/home/layout) | `GET /api/home` | `layout.blocks` (id, type, title, endpoint, show_all_href, position, enabled) | nothing |
| banners | [`home/banners`](../backend/internal/home/banners) | `GET /api/home/banners` | `banners.banners` (slot hero/side, copy, CTA, link, colours, `starts_at`/`ends_at`) | nothing |
| shortcuts | [`home/shortcuts`](../backend/internal/home/shortcuts) | `GET /api/home/shortcuts` | `shortcuts.shortcuts` (label, icon name, store link) | nothing |
| deals | [`home/deals`](../backend/internal/home/deals) | `GET /api/home/deals` | `deals.deals` (product slug, position, `starts_at`, `ends_at`) | catalog cards |
| bestsellers | [`home/bestsellers`](../backend/internal/home/bestsellers) | `GET /api/home/bestsellers` | `bestsellers.product_sales`, `bestsellers.recorded_orders` | catalog cards; sales events from orders |
| gift cards | [`home/giftcards`](../backend/internal/home/giftcards) | `GET /api/home/gift-cards` | `giftcards.tiles` (product slug, position, colours) | catalog cards |

**The layout is data.** `GET /api/home` returns the enabled rows of `layout.blocks` by `position`:

```json
[{"id":"banners","type":"banners","title":"","endpoint":"/api/home/banners","show_all":null},
 {"id":"deals","type":"deals","title":"Deals of the day","endpoint":"/api/home/deals","show_all":"/store?sort=discount"}, …]
```

Hiding, reordering or renaming a block is one `UPDATE`; no deploy is needed:

```sql
UPDATE layout.blocks SET enabled = false WHERE id = 'deals';    -- hide
UPDATE layout.blocks SET position = 5 WHERE id = 'gift-cards';  -- move to the top
```

The seed uses `ON CONFLICT DO NOTHING`, so these edits survive restarts. The table's CHECKs keep
the data safe to render:
- `endpoint` must be a same-origin `/api/...` path;
- `show_all_href` must be a site-relative path: not `//host`, no backslash, no `javascript:`.

`type` deliberately has no fixed list. A backend can ship a new block type before the frontend
knows it.

| Reference (eneba.com) | Ours |
|---|---|
| ![Eneba homepage top](<design/Screenshot 2026-12-01 001052.png>) | ![Our homepage top](design/implementation/home-1-desktop-top.jpg) |
| ![Eneba product rows](<design/Screenshot 2026-12-01 001102.png>) | ![Our product rows](design/implementation/home-2-desktop-rows.jpg) |
| ![Eneba gift cards / categories](<design/Screenshot 2026-12-01 001114.png>) | ![Our gift cards](design/implementation/home-3-desktop-gift-cards.jpg) |

Phones: [top](design/implementation/home-4-mobile-top.jpg),
[rows](design/implementation/home-5-mobile-rows.jpg). DB-only changes:
- [`deals` disabled](design/implementation/home-6-deals-disabled-in-db.jpg);
- [one block's endpoint failing](design/implementation/home-7-one-block-endpoint-fails.jpg);
- [one block crashing while rendering](design/implementation/home-8-one-block-render-error.jpg).

The reference's "Categories" tiles are not built: the catalog has no genres yet.

### "Each block has its own service": what makes that true here

The blocks run in one process, but every rule that a service boundary would force is already
enforced:

1. **Own data.** Each block owns one Postgres schema and queries only that schema. There are no
   joins, and no foreign keys, into another module's tables. A block that shows products stores
   only the product *slug*. A product that disappears simply drops out of the row (tested).
2. **Enforced, not promised.** `TestBlocksOnlyQueryTheirOwnSchema` reads the SQL in every block
   package and fails if it names a table outside the package's schema, e.g. `FROM products` in
   `deals`. I checked that it fails when such a query is added.
3. **Narrow contracts instead of shared tables.**
   - Product data comes through one method, `catalog.Service.Cards(ctx, slugs)`. It returns the same
     card the store shows: current cheapest price, discount, stock. Each block declares the
     interface it needs (`deals.Products`, …).
   - Sales come from the orders module as an event (`orders.FulfilmentListener`). The bestsellers
     block never reads `orders`.
4. **Own endpoint, own seed, own cache policy.** Each package registers its own route and has its
   own idempotent `Seed`. The router only wires them together.
5. **The frontend knows no block by name.** It reads the layout, picks a component per `type`, and
   each component calls the `endpoint` it was given (see *Frontend* below).

### Why a modular monolith (on the free tier)

- **Render's free tier is one web service.** It has 750 instance hours a month: one service running
  24/7 uses about 730 of them. Six block services would need roughly 6 × 730 hours (paid). On the
  free tier each would also sleep and cold-start on its own, so the homepage would wait for up to
  six wake-ups instead of one.
- **Neon's free plan** gives one database; schemas give each module its own namespace inside it.
- **The boundary costs almost nothing now and pays off later.**
  - Today, calls between modules are in-process function calls, not network hops.
  - There is one deploy and one migration set.
  - Each module keeps its own schema, contracts and tests.
  - Splitting is a mechanical change (next section), not a redesign. The hard part, untangling
    shared tables, was never allowed to happen.

### How a block becomes its own service

Take `deals` as the example; every block follows the same steps.

1. **Database.** Create the service's own database and move the schema with
   `pg_dump --schema=deals | psql $DEALS_DATABASE_URL`. The `0000N_home_deals.sql` migration moves
   into the service's repo. Nothing else references the schema, so nothing breaks.
2. **Process.** Add a `cmd/deals/main.go` that serves the *same* `deals.Handler` with its own
   `DATABASE_URL`. Package code does not change.
3. **Contracts become clients.**
   - `deals.Products` gets an HTTP implementation calling the catalog service, e.g. a public
     `GET /api/products?slug=a,b,c`. The store's listing query already supports a slug filter
     (`ListParams.Slugs`), so this is a handler change.
   - For **bestsellers**, `FulfilmentListener` turns into a message. The orders service writes an
     `order_fulfilled` row to an **outbox table** in the same transaction that fulfils the order. A
     relay publishes it to a queue, or POSTs to the bestsellers service. The consumer is already
     idempotent per order id (`bestsellers.recorded_orders`), so at-least-once delivery is safe.
4. **Deploy and route.** The service gets its own Render/Fly/Kubernetes service, its own scaling
   and its own release cycle. The gateway (today Vercel's `/api/*` rewrite; later an API gateway
   or ingress) routes `/api/home/deals/*` to it.
5. **The layout endpoint stays the composition point.**
   - `layout.blocks.endpoint` still says `/api/home/deals`; the gateway decides where that goes.
   - Adding, removing or moving a block service is a row in `layout.blocks` plus a route. The
     frontend does not change.
   - Composition happens in the browser, so a slow or crashed block service only blanks its own
     section (each block has its own error boundary and retry).
   - The alternative is server-side composition: a BFF that fetches the layout and all blocks and
     returns one document. That means fewer round trips and SEO-friendly HTML, but the slowest
     block then delays the whole page, and the BFF needs per-block timeouts.

### Bestsellers: where the sales numbers come from

The ranking needs "units sold per product". Those facts live in `orders` / `order_items`, which
belong to another module. The options:

| Option | Why not / why |
|---|---|
| Query `order_items` from the bestsellers package | Simplest, but it couples bestsellers to the orders schema. It can't survive a split (different databases), and every rename in orders breaks it. Rejected. |
| Write the counters inside the checkout transaction | Always exact, but orders would write into another module's tables, and a cross-database transaction doesn't exist once they're split. Rejected. |
| **Event after commit + idempotent counter** (chosen) | Orders calls `OrderFulfilled(order)` on its listeners **after** the fulfilment transaction commits. Bestsellers adds the units to its own `product_sales` table. |

How the chosen option works ([`orders/events.go`](../backend/internal/orders/events.go),
[`home/bestsellers`](../backend/internal/home/bestsellers/bestsellers.go)):
- **One statement records the sale.** It inserts the order id into `recorded_orders` with
  `ON CONFLICT DO NOTHING`. Only if that insert happened does it add the units, grouped per
  product. A repeated event therefore never counts twice.
- **A failed listener never fails a checkout.** The buyer has paid and has the keys, so the error
  is only logged.
- **Lost events are replayed.** If the database hiccups or the process dies between the commit
  and the notification, the event is lost. `ReplayFulfilled` re-sends fulfilled orders, and the
  idempotent counter ignores the ones it has already seen. It runs in two places:
  - every hour from the [maintenance loop](#maintenance-loop-why-a-restart-is-not-enough),
    looking back 24 hours. A lost sale is repaired within one interval, without a restart.
  - at startup, looking back 30 days, for a long outage. This also backfills orders placed before
    the block existed; on the first deploy, that means the live site's earlier test purchases.
  Listeners report whether a delivery was new, so the log line "maintenance … changed N" appears
  only when something was actually repaired.
- **Baseline.** `baseline_units` is seeded demo history, so a fresh database doesn't show an empty
  row. Real sales go into `units_sold`, and the rank is `baseline_units + units_sold`. The
  numbers are close together on purpose: one or two purchases visibly move a product.

**Trade-offs.**
- The ranking is *eventually* consistent. On a normal checkout it is up to date before the HTTP
  response returns. After a lost notification it catches up within one loop interval (1 hour).
- A production system would replace the replay with a **transactional outbox**: the event row is
  written in the fulfilment transaction itself, so it can't be lost, and a relay delivers it
  within seconds instead of minutes. The replay scans the last day of orders every run. That is
  fine at demo scale; at real volume the outbox is cheaper too.
- The test `TestBestsellers` buys two keys through the real router and checks:
  - the product overtakes the one above it;
  - a declined payment counts nothing;
  - a full replay adds nothing.

### Maintenance loop: why a restart is not enough

Some homepage data must be repaired over time:
- seeded demo deals end after 6 to 138 hours;
- a lost bestseller notification needs a replay;
- dead checkouts hold reserved keys.

The first version did all of this only at startup, assuming Render's free tier restarts often.
It doesn't: the keep-warm cron pings the API every 10 minutes, so the service can run for
weeks. All deals would have ended within about 6 days and the "Deals of the day" block would
have disappeared.

So [`internal/maintenance`](../backend/internal/maintenance/maintenance.go) runs a small loop inside
the API process, started from `main`:
- **Interval:** every `MAINTENANCE_INTERVAL_MIN`, default 60. It was 15 at first; it became hourly
  because each run wakes the database (see [Free tier budget](#free-tier-budget-render--neon)), and
  every task tolerates an hour's delay. The first run happens one interval after startup, because
  startup already does the same work.
- **Tasks** ([`server.MaintenanceTasks`](../backend/internal/server/maintenance.go)), all idempotent:
  1. release stale reservations: the expiry sweep above;
  2. replay fulfilled orders from the last 24 hours to the listeners (bestsellers);
  3. renew ended demo deals, only when `SEED_DEMO_DATA` is on.
     [`deals.RenewEndedDemoDeals`](../backend/internal/home/deals/seed.go) is the statement the seed
     uses too. It only `UPDATE`s seeded slugs whose window has passed, giving each a fresh window
     of its original length. Running deals, non-demo deals and demo deals deleted on purpose are
     left alone.
- **It never crashes the server.**
  - Each task gets a one-minute deadline.
  - An error or a panic is logged, and the other tasks still run.
  - A task logs only when it changed something.
- **Clean shutdown.** On SIGTERM, `main` cancels the loop's context, which stops a running query.
  It then shuts down the HTTP server and waits for the loop to return before closing the database
  pool.

Why a goroutine and not a scheduler:
- The free tier has no paid cron or worker service.
- A GitHub Actions cron could call an endpoint, but that would be a public trigger to protect,
  and GitHub delays scheduled runs.
- The jobs are a few small statements once an hour; in-process is the simplest thing that is
  correct.
- With several instances, each would run the loop. That is still correct, because every task is
  idempotent and the row updates are atomic; only the work is duplicated. At that point a single
  scheduled job, or a Postgres advisory lock around `RunOnce`, would be the next step.

Testing: `Loop.Interval` is a field and `RunOnce` runs the task list once, so tests don't wait
for timers.
- [`maintenance_test.go`](../backend/internal/maintenance/maintenance_test.go): a failing or
  panicking task doesn't stop the others; every task gets a deadline; `Run` ticks and stops on
  cancel; nothing starts after shutdown has begun.
- `TestMaintenanceRun` in [`home_test.go`](../backend/internal/home/home_test.go) runs the
  production task list once against a real database:
  - an ended demo deal is back on `/api/home/deals` without a restart; with demo data off it
    is not;
  - running, deleted and non-demo deals are untouched;
  - a sale whose notification was "lost" is counted again, and only once;
  - a stale reservation's key is available again.

### Caching: `Cache-Control: public, max-age=60`

Every homepage endpoint sends this header on success (never on errors, so a failure isn't
remembered for a minute). Why this is safe here:
- **Same answer for everyone.** No endpoint reads the session; nothing is personalised, and no
  `Set-Cookie` is sent. So a shared cache can't hand one user's data to another.
- **Money is re-checked at checkout.**
  - A cached card can show a price or stock level up to 60 s old.
  - Checkout always reads current prices and locks real keys: a sold-out item gets a 409 and the
    cart is corrected; the price charged is today's price.
  - So the cache can only make the homepage look a minute old. It can never make a purchase wrong.
- **Deals expire on the client.** `ends_at` is an absolute time, and the deals row drops a deal
  whose time has passed, even if the response is cached.
- **The cost is a one-minute delay.** A layout change (hiding a block) shows within 60 s.

`max-age` without `s-maxage` means only the visitor's browser caches; Vercel's CDN still passes
every request to the API. If traffic grew, the next steps would be `s-maxage=60,
stale-while-revalidate=300` (one API hit per minute per edge) and an ETag.

### Frontend

- **Registry.** [`HomePage`](../frontend/src/features/home/HomePage.tsx) fetches `/api/home`, then maps
  each entry through [`blockRegistry`](../frontend/src/features/home/blockRegistry.ts), a
  `type → component` map. [`resolveBlocks`](../frontend/src/features/home/registry.ts) keeps the API
  order and skips unknown types with `console.warn`, so the page never crashes. It ignores
  `Object.prototype` keys, so a type called `constructor` can't match anything.
- **Each block on its own.** Every block runs inside
  [`BlockFrame`](../frontend/src/features/home/BlockFrame.tsx), which provides:
  - its own TanStack Query on its own `endpoint` (one quiet retry);
  - its own skeleton, sized like the content;
  - its own error message with *Try again*;
  - the title and *Show all* link from the layout.
  An empty block (no running deals) renders nothing.
- **Error boundary per block.** [`BlockBoundary`](../frontend/src/features/home/BlockBoundary.tsx)
  catches render errors, e.g. a response with an unexpected shape. *Try again* drops that block's
  cached query. One broken block never breaks the page.
- **Rows.** [`ScrollRow`](../frontend/src/features/home/components/ScrollRow.tsx):
  - horizontal scroll with snap: swipe on phones, round arrow buttons from `md`;
  - an arrow hides at its end of the row;
  - about 5.5 cards are visible on desktop, so the cut-off card shows the row scrolls, as on the
    reference;
  - the arrows respect `prefers-reduced-motion`.
- **Deals countdown.** One 1-second timer per row, not one per card. The ticking text is
  `aria-hidden`; screen readers get a static "Deal ends 2 Dec 2026, 07:34" instead.
- **Banners.** Our own artwork: the banner's gradient, concentric rings in its accent colour, and
  generated product covers. On phones the side banners become a swipe row.
- **Safety.** Colours from the API are used only if they match `#rrggbb`. Every link goes through
  `safeNext`. `getBlock` refuses endpoints that aren't `/api/...`.

### Tests

- **Go** ([`home_test.go`](../backend/internal/home/home_test.go), real router + fresh database):
  - layout order; a disabled block is hidden; a reorder takes effect; the seed keeps database
    edits; off-site `show_all` links are rejected by the CHECK; the cache header is sent;
  - banners: hero + 3 side banners, date window (an expired and a future banner are hidden);
  - shortcuts: order and links;
  - deals: 12 running, in stock; sold-out and ended deals are hidden; re-seeding renews only
    ended demo deals;
  - maintenance: one run renews an ended demo deal (not with demo data off), leaves running,
    deleted and non-demo deals alone, repairs a lost sale once, releases a stale reservation;
  - gift cards: order, kinds, unknown slug ignored;
  - bestsellers: baseline ranking, a purchase changes the ranking, a declined payment and a replay
    don't;
  - module boundaries: no block queries another module's tables.
- **Vitest** ([`home.test.ts`](../frontend/src/features/home/home.test.ts)): the registry skips
  unknown types with a warning and keeps the order; `constructor` is not a type; countdown
  formatting; gift card titles; colour validation.

### Limitations

- There is no admin UI: blocks are edited with SQL, which is what the assignment asks to show.
- A homepage visit makes 1 + 5 requests. They run in parallel over HTTP/2 and are browser-cached
  for 60 s. A server-side composition endpoint would save round trips; it is not needed at this
  size.
- The section background alternates by position in the layout, so a block that turns out empty
  can leave two sections of the same colour next to each other.

## Styling
Reference: the eneba.com screenshots in [`docs/design/`](design/). Our result is in
[`docs/design/implementation/`](design/implementation/). The tokens live in
[`frontend/src/styles/index.css`](../frontend/src/styles/index.css) as Tailwind v4 `@theme` variables, so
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
| `region-local` | `#f59bb3` | region-locked product (EUROPE, …) | measured `#e76a8c`, lightened for WCAG AA (step 11) |
| `lime` | `#84e916` | discount "-X%" | measured |
| `buy` | `#fad318` | yellow buy button, active nav text | measured |
| `cta` | `#cf2254` | red promo pill ("Top deals") | **approximated** (the pill has a gradient and glow) |
| `ink` / `ink-soft` / `ink-muted` / `ink-placeholder` | `#fff` / `#dcd8e6` / `#b3aac9` / `#b9a8e2` | text levels | measured; placeholder lightened for AA (step 11) |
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

## Polish: cold API, errors, mobile, accessibility, headers

The goal of step 11: a reviewer opening the site cold should never see a blank screen, a frozen
skeleton or a page that is hard to use on a phone.

| Before | After |
|---|---|
| ![404 and footer before](design/implementation/polish-before-1-desktop-404-footer.jpg) | ![404 and footer after](design/implementation/polish-after-2-desktop-404.jpg) |
| ![Phone footer before](design/implementation/polish-before-2-mobile-footer.jpg) | ![Phone footer after](design/implementation/polish-after-3-mobile-footer.jpg) |

More "after" screenshots:
- [the cold-API notice](design/implementation/polish-after-wake-notice.jpg);
- [the route error page](design/implementation/polish-after-error-page.jpg);
- [the home page footer](design/implementation/polish-after-1-desktop-footer.jpg);
- [the product page on a phone](design/implementation/polish-after-4-mobile-product.jpg).

### Slow or sleeping API

Render's free tier sleeps after about 15 minutes idle. The first request then waits while the
instance boots, sometimes ending in a 502/504 from the proxy.

- **"Waking up the server…"** ([`WakeNotice`](../frontend/src/components/layout/WakeNotice.tsx)) is a
  small toast at the bottom of every layout.
  - It appears when any API request has been pending for 3 s, or just failed with a network
    error or 502/503/504.
  - It disappears with the next successful response.
  - A transient failure keeps it on, because between two retries nothing is in flight and the
    notice shouldn't flicker off.
  - The API client reports every request to a tracker
    ([`api/wake.ts`](../frontend/src/api/wake.ts)). The logic is a plain class, so it's tested with
    explicit timestamps.
- **Retry rules** ([`api/resilience.ts`](../frontend/src/api/resilience.ts)), set once as TanStack
  Query's default:
  - Only GETs are retried (every GET goes through `useQuery`), and only on a network error or
    502/503/504. That means "the server isn't there right now".
  - Never a 4xx (the request itself is wrong), never a 500 (a bug, not a nap), never an abort.
  - Up to 3 retries, after 1 s, 2 s and 4 s.
  - **Never POSTs.**
    - Login isn't idempotent: every attempt counts against the rate limit.
    - Register isn't either: a register that timed out may have created the account, so a
      blind retry answers "email already registered".
    - Checkout *is* idempotent (the Idempotency-Key), but it charges money, so the buyer decides.
      The page keeps the same key, so pressing *Pay* again is a safe retry.
  - Mutations have `retry: false` explicitly. The per-query retry settings that existed before
    were removed; the one rule covers them.
- **Checked in the browser** by patching `fetch` in the page:
  - a 5 s response showed the notice at about 3 s and hid it when the page loaded;
  - two 503s followed by success were retried after 1 s and then 2 s, and the page loaded.
- `GET /api/auth/me` now answers 200 `{"user": null}` when signed out instead of 401. Signed out
  is a normal state, and the 401 showed as a red console error on every first visit.

### Error pages

- **One 404 page** ([`NotFoundPage`](../frontend/src/features/system/NotFoundPage.tsx)) is used for:
  - unknown routes;
  - unknown product slugs (with "Search for it");
  - orders that don't exist or belong to someone else. The API answers 404 for both, so the page
    can't tell them apart, and doesn't try to.
- **Route error page** ([`ErrorPage`](../frontend/src/features/system/ErrorPage.tsx)):
  - Each layout now has a pathless child route with its own `errorElement`, so a crashing page
    renders the error page *inside* the layout: header and footer stay.
  - *Try again* navigates to the same URL. A new navigation resets the router's error state;
    the cart and the session survive.
  - The layout keeps its own boundary as a last resort.
  - A dev-only route `/dev/crash` throws on purpose. It is behind `import.meta.env.DEV`, so it
    isn't in the production bundle.

### Footer, titles, meta

- **Footer.**
  - The VISA / Mastercard / PayPal strip is gone: it suggested real card payments.
  - A notice takes its place: "Demo shop. keymart. is an internship project. Checkout uses
    simulated test payments only: no card details, no real money, and the keys are fake. Not
    affiliated with Eneba."
- **`document.title` on every page**, written as "Page | keymart.", e.g. "Cart | keymart.",
  "Results for “elden” | keymart.", "Order #5 | keymart.".
  - One hook does it: [`useDocumentTitle`](../frontend/src/hooks/useDocumentTitle.ts).
  - Parents don't set a title on a 404: React runs a child's effect first, so the parent would
    overwrite "Order not found".
- **Head tags.**
  - Our own SVG favicon ("k." on purple).
  - A meta description and `robots.txt`.
  - Open Graph and Twitter card tags with our own 800×420 card
    ([`og-image.jpg`](../frontend/public/og-image.jpg), source in
    [`og-image-source.html`](design/og-image-source.html)).
  - The OG tags are static in `index.html`: link-preview crawlers don't run JavaScript.

### Mobile pass (375 px)

- **Measured with a script, not by eye.** On every page I listed each link, button, input and
  option smaller than 44×44 px (an input counts as its label's size), and checked
  `scrollWidth > innerWidth`. That covered:
  - home, store, product, cart, checkout, orders, an order, a 404 and the status page, signed in;
  - login, register, home, store and cart, signed out;
  - the header menu and the filter drawer, open.
- **Before:** no page scrolled sideways, but every page had small targets:
  - header icons 30–32 px;
  - footer links 15 px tall;
  - pagination 32 px;
  - cart quantity buttons 28 px;
  - "Copy" 24 px;
  - filter inputs 36 px and checkbox rows 20 px.
- **After:** zero controls under 44×44 px on any of those screens, and still no sideways scroll.
  - Buttons get `min-h-11` (44 px) below `md`, so desktop keeps Eneba's slimmer controls.
  - Breadcrumbs hide the current page on phones (it's the `h1` right below), so the trail fits
    on one row.

### Accessibility

- **Focus:** a visible `:focus-visible` ring in the accent colour everywhere (since step 5).
- **Names:** every control has an accessible name. The search box now has an explicit
  `aria-label`. Decorative images (covers next to their title) have `alt=""`.
- **Headings:** the store had `h1` → `h3` (filter sections, product cards). It now has
  screen-reader `h2`s "Filters" and "Products".
- **Contrast** (WCAG AA 4.5:1 for small text):
  - Region pink `#e76a8c` measured 3.8:1 on the raised purple. It is now `#f59bb3`, at least
    5.1:1 on every background it appears on.
  - The placeholder colour was lightened.
  - Muted text that sits on the brighter panel colour (login box, buy box, highlighted search
    row) uses `ink-soft` (5.9:1) instead of `ink-muted` (3.7:1).
- **Layout shift:** the product skeleton is now `min-h-screen`, so the footer no longer jumps
  when the product loads.
- **Target size:** desktop filter checkboxes have more spacing.

### Lighthouse

Lighthouse 12.8 CLI, with the installed Chrome headless, on the production build served by
`vite preview` with the production headers. It ran via a one-off `npx lighthouse@12`, which is not
a project dependency. Scores are Performance / Accessibility / Best practices / SEO.

| Page | Mobile, first run | Mobile, final | Desktop, first run | Desktop, final |
|---|---|---|---|---|
| Home | 95 / 100 / 96 / 92 | **95 / 100 / 100 / 100** | 99 / 100 / 96 / 92 | **99 / 100 / 100 / 100** |
| Store | 97 / 98 / 96 / 92 | **97 / 100 / 100 / 100** | 100 / 95 / 96 / 92 | **100 / 100 / 100 / 100** |
| Product | 97 / 96 / 96 / 92 | **97 / 100 / 100 / 100** | 86 / 96 / 96 / 92 | **100 / 100 / 100 / 100** |

"First run" was taken after the error-page, footer and mobile changes, so it isn't the old main.
Login, register, cart and the 404 page also score 100 for accessibility, best practices and SEO.

What the first run flagged, and the fixes:
- **SEO 92:** `robots.txt` returned `index.html` because of the SPA rewrite. Now a real file.
- **Best practices 96:** the `/me` 401 in the console. Now 200 `{"user": null}`.
- **Product, desktop performance 86:** a 0.29 layout shift (the footer moved when the product
  loaded). Now 0.001.
- **Accessibility 95–98:** contrast, heading order, checkbox target size (all described above).

Mobile performance stays at 95–97. Largest Contentful Paint is 2.4–2.8 s on Lighthouse's
throttled 4G profile. Production is served by Vercel's CDN with Brotli, which the local preview
doesn't use, so these are if anything pessimistic.

### Security headers

All set in [`vercel.json`](../frontend/vercel.json). `vite preview` reads the same file
([`vite.config.ts`](../frontend/vite.config.ts)), so the production build can be checked locally.

| Header | Value | Why |
|---|---|---|
| `X-Content-Type-Options` | `nosniff` | Browsers don't guess a script out of a text response. |
| `Referrer-Policy` | `strict-origin-when-cross-origin` | Other sites see only our origin, never a path like `/orders/5`. |
| `X-Frame-Options` + `Content-Security-Policy: frame-ancestors 'none'` | `DENY` | No clickjacking: the shop can't be framed. Both headers, because old browsers only know XFO, and `frame-ancestors` is ignored in a Report-Only policy. |
| `Permissions-Policy` | `camera=(), microphone=(), geolocation=(), payment=(), usb=(), browsing-topics=()` | Turns off powerful APIs we never use, also for any injected script. |
| `Content-Security-Policy-Report-Only` | see below | The proposed full policy, not enforced yet. |

Proposed CSP:

```
default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:;
font-src 'self'; connect-src 'self'; manifest-src 'self'; object-src 'none'; base-uri 'self';
form-action 'self'; frame-ancestors 'none'
```

- Everything is same-origin. The API is behind the `/api` rewrite, and the font and covers are
  ours, so `'self'` covers it.
- `script-src 'self'`, with no `'unsafe-inline'`: the Vite build has no inline scripts.
- `style-src` needs `'unsafe-inline'` for React `style={{…}}` attributes (banner gradients, gift
  card colours). Tightening it to `style-src-attr` alone isn't supported everywhere yet.

**Why Report-Only first.** An enforced CSP that's wrong breaks the site silently for the visitor:
a blocked script means a blank page. Report-Only lets the browser apply the policy and log every
violation, without blocking anything.
- **Locally:** I browsed every page of the production build with the policy active and recorded
  `securitypolicyviolation` events. There were zero, including the search dropdown and the cover
  images.
- **The detector works:** an injected inline script *was* reported.
- **Next:** watch the live site's console (Vercel's preview toolbar injects scripts on preview
  deployments, a known source of reports), then switch the header to
  `Content-Security-Policy`. To collect reports instead of reading consoles, add a `report-to`
  endpoint.

### End-to-end check

- **Locally, on this branch**, as a new signed-out visitor: register → search "hollw knight"
  (typo) → ↓ Enter opens Hollow Knight → add to cart → checkout → declined test payment (message,
  cart kept) → successful payment → order #9 with its key and a Copy button → *My orders* lists the
  declined and the completed order → sign out (`/me` returns `null`, `/api/orders` returns 401).
- **Live:** after the merge (see DEV_LOG).

## Free tier budget (Render + Neon)

The two free tiers pull in opposite directions:
- **Render** sleeps after about 15 minutes without requests, and a cold start takes up to a
  minute. So something has to call it regularly.
- **Neon** (free plan) includes **100 compute-unit hours per project per month** and suspends the
  database after **5 minutes** of inactivity. So nothing should call the database regularly.

**What I found (step 12).** Render's request log showed `GET /api/health` **every 5 seconds**:
that is Render's own health check (`healthCheckPath` in `render.yaml`). `/api/health` runs a
database query.
- So while the Render instance was awake, Neon never had 5 idle minutes.
- The keep-warm cron (every 10 min, also `/api/health`) and the maintenance loop (every 15 min)
  touched the database too.

**Measured** in the Neon console: **1.33 CU-hours** on 1 December, up to about 16:40 UTC. That
projects to roughly **60 CU-hours a month**: under the limit, but more than half of it.
- It isn't the worst case only because Render itself slept part of the time. GitHub runs
  scheduled workflows late, so keep-warm sometimes missed Render's 15-minute window, and a
  sleeping Render sends no health checks.
- With a reliably warm Render, the same setup would keep Neon awake 24/7: about 730 hours, at
  least 180 CU-hours at the smallest size (0.25 CU), which is over the allowance. Past it, Neon
  suspends the database until the next month and the site stops working.
- So the usage depended on how late GitHub's cron happened to run. The fix removes that.

**The fix:** only the things that need the database touch it.

| Change | Why |
|---|---|
| New `GET /api/livez`: "the process is up", no database ([`health`](../backend/internal/health/handler.go)) | Render's health check and the keep-warm cron need the *API* to be alive, not the database. A liveness check that depends on the database is also wrong in itself: when Neon is down, restarting the API (what a failing health check makes Render do) fixes nothing. |
| `render.yaml`: `healthCheckPath: /api/livez` | The 5-second probe no longer wakes Neon. The service is "Blueprint managed" on Render, so this applies when the blueprint syncs after the merge. |
| Keep-warm workflow → `/api/livez` | Render stays warm and Neon sleeps. The workflow takes the site from the existing `KEEP_WARM_URL` variable and ignores its path, so no GitHub setting had to change. |
| Maintenance loop: hourly instead of every 15 minutes | Each run wakes the database for about 5 minutes; hourly is plenty for its tasks. |
| Idle pool connections close after 1 minute (was 5) | A quiet API holds no open connections, so nothing keeps the compute busy. |

`/api/health`, with its real database round-trip, stays for the status page and for people.

**Estimate after the fix** (to confirm in the Neon console after a few days):
- With no visitors, the database wakes once an hour for the loop and sleeps again after about
  5 minutes: around 60 hours a month, about 15 CU-hours.
- Visitors add their own active time (5 minutes after the last query).
- A demo with occasional reviewers stays far below 100 CU-hours.
- The price: the first visitor after a quiet spell waits a few hundred milliseconds for Neon to
  resume. Render itself stays warm.

