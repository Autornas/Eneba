# Development log

One short entry per AI session, newest at the bottom: what was done, key decisions, open follow-ups.

## 2026-11-30 — Stack review and project skeleton

**Done**
- Reviewed the planned stack against the assignment. Risks and a checklist are in `docs/risks-and-recommendations.txt`.
- Scaffolded the backend: Go + chi, pgx pool, goose migrations embedded and run on startup (enables `pg_trgm`), `GET /api/health` with a DB round-trip, and empty feature packages.
- Scaffolded the frontend: React + TS + Vite + Tailwind v4, React Router, TanStack Query, typed `/api` client and a temporary status panel.
- Added infra: docker-compose Postgres, `render.yaml`, `vercel.json`, CI and keep-warm workflows.
- Added chat-log export (`scripts/export-chat-logs.mjs` → `docs/ai-logs/`) with local redaction.
- Verified end to end locally: browser → Vite proxy → API → Postgres, including the 503 response when the DB is down. The Docker image builds.
- Opened PR #1 (`chore/project-skeleton` → `main`) with Auto-fix on.
- Added `CLAUDE.md` with project rules for AI sessions.

**Key decisions**
- Same-origin API: the Vercel `/api` rewrite and the Vite dev proxy avoid cross-site cookies and CORS (`vercel.app` and `onrender.com` are on the Public Suffix List).
- Migrations run on app startup, because Render's free tier has no pre-deploy command.
- Modular monolith: homepage blocks get their own package, endpoint and table instead of separate services, to avoid multiple cold starts.
- Keep-warm cron against `/api/health` to hide Render free-tier cold starts.

**Follow-ups**
- Replace `REPLACE-WITH-RENDER-SERVICE` in `frontend/vercel.json` after the first deploy.
- Add the Eneba design reference to `docs/` and replace the placeholder color tokens.
- Design the data model (products, offers, sellers, keys).

## 2026-11-30 — First public deployment

**Done**
- Neon project in Frankfurt (`aws-eu-central-1`), Postgres 17. The API ran locally against it using the pooled string from the git-ignored `.env.local`; the startup migration enabled `pg_trgm` there.
- Render: `eneba-api` from `render.yaml`, pinned to `region: frankfurt`. `DATABASE_URL` is set only in Render's env vars. API → DB latency is about 3 ms.
- Vercel: project `eneba` with root `frontend/`. `vercel.json` rewrites `/api/*` to `https://eneba-api-g3pm.onrender.com`.
- Merged PR #1 (`chore/deploy`) instead of changing Vercel's production branch. Render was switched to `main` afterwards.
- Set the `KEEP_WARM_URL` repo variable to `https://eneba-tau.vercel.app/api/health`. The first manual keep-warm run succeeded.
- Verified: `https://eneba-tau.vercel.app/api/health` → 200 `ok` through the rewrite, the status panel is green, and deep links fall back to the SPA.

**Key decisions**
- Skipped the Neon CLI flow (`neon init`/`neon.ts`). It is aimed at JS apps and would add packages; the Go API only needs `DATABASE_URL`.
- The keep-warm ping goes through the Vercel URL, so it also checks the rewrite, not just Render.

**Follow-ups**
- Watch Neon compute hours: keep-warm queries the DB every 10 min, so Neon rarely suspends. If needed, ping a DB-free liveness endpoint instead.
- Delete the merged `chore/deploy` branch.
- Add the Eneba design reference and replace the placeholder color tokens; design the data model.

## 2026-12-01 — Data model and demo seed

**Done**
- Merged PR #2 (deploy wrap-up) first, then branched `feat/data-model` from the updated `main`.
- Designed the full data model; README has a Mermaid ERD with one sentence per relationship.
- Migration `00002_catalog.sql`: platforms, regions, products, sellers, offers, keys, with CHECK/UNIQUE/FK constraints, filter and price indexes, and a trigram GIN index on `products.name`.
- Idempotent demo seed as a startup step (`internal/seed`, `SEED_DEMO_DATA`): 85 products, 6 sellers, 262 offers, 1,904 keys, 24 offers out of stock. Counts are logged on start and identical on a second run.
- Generated SVG covers at `/api/covers/{slug}.svg` for product images.
- Integration tests (`internal/database/dbtest`, fresh DB per test): seed idempotency, sold keys survive a re-seed, all catalog constraints. CI now has a `postgres:17` service.
- Removed the unused sqlc setup.

**Key decisions**
- Each platform/region edition is its own product; offers carry seller prices; `retail_price_cents` lives on the product as the discount baseline.
- Stock is derived from available keys, not stored, so there is no counter to drift.
- The seed is a startup step, not a migration (data evolves, schema migrations are immutable); it uses set-based `INSERT … SELECT FROM unnest() ON CONFLICT DO NOTHING`.
- Images: self-generated SVG covers (user's choice) over hotlinked box art or a placeholder service.
- Query layer: plain pgx over sqlc (user's choice), because dynamic filters are coming.

**Follow-ups**
- Step 3: catalog API (store filters/sort/pagination, product page with offers, trigram search) and UI.
- Later migrations: users/sessions, orders/order_items, home_blocks/banners as in the ERD.

## 2026-12-01 — Catalog API

**Done**
- Merged PR #3 (data model) first; branched `feat/catalog-api` from the updated `main`.
- Added Minecraft (3 editions) to the seed so typo tests have a target: now 88 products, 275 offers, 1,997 keys.
- `GET /api/products`: multi-select platform/region/kind, price range, search, 6 whitelisted sorts, offset pagination with totals.
- `GET /api/filters`: facet counts and price range. `GET /api/products/{slug}`: details plus all offers with stock, cheapest in-stock first.
- `internal/catalog` split into handler (parsing) → service (validation, 400/404) → store (SQL). `httpx.BadRequest/NotFound` carry client-safe messages; other errors never leak.
- Integration tests over HTTP against a seeded DB (every filter, sort, pagination, typos, escaping, 400s, 404, listing/detail consistency, sold-out offers). Mutation-checked: breaking the sort or the LIKE escaping makes them fail.
- EXPLAIN on the listing query; typed frontend client in `frontend/src/api/catalog.ts`.

**Key decisions**
- Search: substring OR `word_similarity` via `<%` with threshold 0.5, measured on the seed. The threshold is set transaction-locally so it is safe behind PgBouncer.
- Out-of-stock products listed last, not hidden. Price filter/sort use the cheapest in-stock offer.
- Offset pagination (numbered pages, small catalog) over keyset; `id` tie-breaker keeps pages stable.
- Static facet counts for now; reactive counts not worth the complexity at this size.
- Unknown filter slugs return 400 with the allowed values, rather than empty results.

**Follow-ups**
- Store and product page UI on top of these endpoints (debounced search, filter panel, pagination).
- Optional: zero-result fallback search with a lower threshold; reactive facet counts if the catalog grows.

## 2026-12-01 — Eneba styling foundation

**Done**
- Merged PR #4 (catalog API); branched `feat/eneba-style`; committed the reference screenshots in `docs/design/`.
- Pixel-sampled the screenshots (a small Node PNG decoder using only built-in `zlib`) and turned the palette into Tailwind v4 `@theme` tokens: surfaces, accents, text levels, type scale, radii, a 1080px shell.
- Self-hosted Montserrat (variable woff2, 38 KB, OFL), downloaded with the user's approval.
- Inline SVG icons; `formatCents` (integer split + Intl, no floats); Button/ButtonLink, Badge, SectionHeading, ProductCard + skeleton, responsive 2→6 column grid with loading/error/empty states.
- App shell: header (own wordmark `keymart.`, search → `/store?q=`, English | EUR, icons), secondary nav with active state and red deals pill, mobile drawer, footer with payment row and a not-affiliated note.
- Homepage "Recommended for you" (12 products from the API); `/status` health page; `/store` placeholder showing results for URL filters; product placeholder; router error and 404 pages.
- Covers redesigned to fit the card (kind badge on top; the bottom stays free for the platform strip).
- Verified in the browser: desktop/mobile layouts, drawer (Escape), search flow, nav links, error state with the API stopped plus retry, out-of-stock card, clean console.

**Key decisions**
- Own wordmark and generated art; no Eneba logo, box art or store/payment logos.
- Montserrat over Outfit or the system font (user's choice): closest free bold geometric sans.
- Region colour: GLOBAL teal, region-locked pink (we don't know the visitor's country).

**Bugs found while verifying**
- An expression-bodied `useEffect` returned `scrollTo`'s value and crashed the app on navigation. Fixed with a block body, and a router error page was added.
- "Out of stock" wrapped to two lines and broke row heights. Fixed.

**Follow-ups**
- Store page (filter panel, sort control, pagination), product page, homepage blocks.
- "Waking up the server…" hint during slow loads; versioned cover URLs if covers change again.

## 2026-12-01 — Store page

**Done**
- Merged PR #5 (styling) earlier; branched `feat/store-page` from `main`.
- Added Vitest as an approved dev dependency (Node environment, no DOM library); `npm test` also runs in CI.
- `storeState.ts`: the store's URL ↔ state module (parse/validate/canonical serialise, API query mapping, filter changes reset the page, pagination items). `parseEuroToCents` converts typed euros to cents without floats.
- Store UI: breadcrumbs, dynamic H1, collapsible filter sidebar (price, product type, region, searchable platform list, selected-count badges), active-filter chips + Clear all, result count with an "Updating…" indicator, native sort select (relevance only while searching), 4-column grid, numbered pagination with real links, skeleton/error/empty states, mobile full-screen filters drawer with "Show N results".
- `useModal` hook shared by the mobile menu and the filters drawer.
- 69 Vitest cases. Browser-verified: filters, price (Enter/blur, invalid input, comma decimals), sorting, pagination, back/forward, reload of a complex URL, canonicalising a junk URL, page past the end, empty state, mobile drawer (live count, Escape, scroll lock, focus), real-keyboard price entry keeps focus.

**Key decisions**
- The URL is the only state; controls send updater functions; invalid links are cleaned with `replace`.
- Products wait for `/api/filters` so unknown slugs are dropped before the API sees them (falls back to format-checked slugs if filters fail).
- Numbered pagination over infinite scroll (shareable pages, Back works, footer reachable, accessible).
- Native `<select>` and native checkboxes tinted with `accent-color`, for free keyboard and screen-reader support.

**Bugs found while verifying**
- Two quick checkbox clicks lost the first one: React Router navigations are transitions, so the second handler read stale state. Fixed with updater functions applied to the latest requested state (ref resynced from the URL).
- `pageItems` showed "…" in place of a single page; it now shows the page.

**Follow-ups**
- Product page with offers; homepage blocks; search suggestions in the header.

## 2026-12-01 — Product page, editions and client cart

**Done**
- Merged PR #6 (store page); branched `feat/product-page`.
- Covers: width-based title layout (font 26→18px, hard-split long words, `textLength` safety net) with Go tests. Covers now use an ETag plus a 10-minute max-age instead of a 1-day cache, which had kept stale designs visible.
- Editions: migration `00003` (`products.edition_group` + index). The seed fills it on insert and backfills NULLs only. `GET /api/products/{slug}` returns `editions` with live prices. Go tests cover the seed, a pre-00003 backfill and the API.
- Cart: pure reducer and defensive `localStorage` parsing (24 Vitest cases), CartProvider with cross-tab sync, header count badge, `/cart` placeholder with live prices and quantity controls.
- Product page: breadcrumbs, cover, info blocks, edition switcher, description, offers (recommended + others; out of stock last and disabled), sticky buy box with feedback, "You may also like", mobile buy-box placement + fixed bottom bar, skeleton, error, real 404, `document.title`.
- `discountPercent` in `lib/money` uses the API's integer formula (tested), so the card, buy box and offers agree.
- Browser-verified: a game (Elden Ring EUROPE), a gift card, an out-of-stock product (Hogwarts Legacy PC), 404, add to cart up to the stock limit, Buy now → /cart, corrupt and tampered `localStorage`, mobile layout and bottom bar, sticky buy box, "+N offers" jump.

**Key decisions**
- `edition_group` column rather than a `titles` table: only "find siblings" is needed for now. Backfill is write-once (`IS NULL`).
- The cart stores no prices; the server re-checks at checkout.
- The buy box shows the cheapest in-stock offer; the offers list has "Buy" per seller.

**Bugs found while verifying**
- The cart page silently deleted lines whose offer had disappeared. Now only quantities above live stock are lowered, and unavailable lines stay with a label.
- Gift cards showed game activation steps ("Activate a Product on Steam"); they now say "Redeem on …".
- The badge label read "1 items".

**Follow-ups**
- Real cart/checkout with server-side price/stock check and key reservation; homepage blocks; auth.

## 2026-12-01 — Authentication

**Done**
- Merged PR #7; branched `feat/auth`. Redacted the email addresses in two new reference screenshots (pixel fill, built-in zlib only) and committed all six after the user confirmed.
- `golang.org/x/crypto` (bcrypt) added with approval. Cost chosen by benchmarking in Docker at `--cpus=0.1`: cost 10 ≈ 0.55 s, cost 12 ≈ 2.3 s → 10.
- Migration `00004`: users (unique `lower(email)`), sessions (SHA-256 of the token, 30-day expiry, indexes on user and expiry).
- `internal/auth`: register/login/logout/me, HttpOnly/Secure/SameSite=Lax cookie, dummy-hash timing for unknown emails, expired-session cleanup on login, `LoadUser` + `RequireAuth` middleware.
- `httpx`: `RequireJSON` (415, CSRF), per-IP fixed-window rate limiter with a trusted-hops `X-Forwarded-For` read (`chi` RealIP removed: spoofable), 401/409/415/429 client errors.
- Frontend: `useAuth` (TanStack Query on `/api/auth/me`), Eneba-style login/register with inline validation, account menu, `ProtectedRoute` for `/checkout` and `/orders`, `safeNext` against open redirects, `postJson` for mutations.
- Tests: Go integration tests for the whole flow, cookie flags, stored hash, 409/400/401, expired session, 415 and the rate limit; `ClientIP` and limiter unit tests; Vitest for `safeNext` and form validation (131 frontend tests in total).
- Browser-verified locally: redirect to login with `next`, register → back to `/checkout`, reload keeps the session, account menu, sign out, wrong password, case-insensitive login, a hostile `next` ignored, cart survives sign-in/out. curl: 415 for a form POST, 429 on the 11th attempt (also with a forged XFF), no secrets in the log.

**Key decisions**
- Sessions over JWT (instant revocation). Only a token hash is stored.
- CSRF = `SameSite=Lax` + JSON-only mutations, no CSRF tokens.
- `TRUSTED_PROXY_HOPS=2` on Render (Vercel → Render LB); to be verified live after merge.

**Bugs found while verifying**
- Signing out on a protected page landed on `/login?next=…`: clearing the user redirected and unmounted the header before the per-call callback ran. Now it navigates home first, then logs out.

**Follow-ups**
- Live check after merge: register on eneba-tau.vercel.app, reload, still signed in; rate limit not bypassable with a forged XFF.
- Checkout and orders (step 8) use `RequireAuth`.

## 2026-12-01 — Auth live check and proxy hop count

**Done**
- Merged PR #8 (auth). Render deployed `e4e6049`; `/api/auth/me` through Vercel answered 401.
- Live cookie check: the user registered and signed in in the browser pane (I don't enter passwords on the production site). I verified from the page: `/me` 200, still 200 after a reload, `document.cookie` doesn't contain the session (HttpOnly), and after Sign out `/me` is 401.
- PR #9 added a temporary log of the **number** of `X-Forwarded-For` entries on `GET /api/filters` (no addresses). Read in Render's log view: 4 entries through Vercel, still 4 with forged entries (Vercel overwrites the header), 3 straight to Render, 4 there with one forged entry.
- Removed the log line and set `TRUSTED_PROXY_HOPS=4` (was 2: it picked a proxy's address, so all visitors shared one rate-limit bucket).

**Key decisions**
- Measure the proxy chain instead of assuming it; log counts only.
- Documented, not fixed: direct calls to the Render URL can forge their bucket.

**Follow-ups**
- Confirm Render applied `TRUSTED_PROXY_HOPS=4` (Blueprint sync, or set it in the dashboard).
- Optional: only accept API traffic through Vercel (shared secret header).

## 2026-12-01 — Step 8: checkout, orders, key delivery

**Done**
- Merged PR #10. On Render: `TRUSTED_PROXY_HOPS` is `4` (only that value revealed), `/api/health` ok after the redeploy.
- Migration `00005`: `orders` (status, total, `(user_id, idempotency_key)` unique, request hash, failure reason, timestamps), `order_items` (quantity, unit price, product/seller names copied), `keys.order_item_id` with CHECKs tying key status to the link.
- `POST /api/checkout`: validate → release stale reservations → transaction 1 (idempotency check, prices from the DB, pending order, `FOR UPDATE SKIP LOCKED` per offer, 409 with shortages and full rollback) → simulated payment outside any transaction → transaction 2 (fulfilled + keys sold, or failed + keys released). Replays return the original order; another cart with the same key → 422.
- `GET /api/orders`, `GET /api/orders/{id}` (other users' orders → 404). Stale reservations (> 15 min) are expired on startup and before each checkout.
- Frontend: cart with stepper and flagged unavailable lines; `/checkout` like the reference with two labelled test payments (no card fields) and "Pay €X"; one Idempotency-Key per attempt in `sessionStorage`; success → `/orders/:id` with keys and Copy; declined/409/expired messages; `/orders` list.
- Tests: 14 Go integration tests (10 concurrent buyers for 1 key, idempotency incl. parallel double click, decline, expiry, expiry during payment, DB prices, order privacy, validation); 9 new Vitest tests (140 total).
- Browser-checked locally with a throwaway local account: signed-out checkout → login → back; declined → cart kept; success → keys shown, cart cleared, in My orders; sold-out line blocks checkout; a key taken by "another buyer" → 409 and cart lowered; a triple click → one order; no horizontal scroll at 375 px. Screenshots in `docs/design/implementation/checkout-*.jpg`.

**Key decisions**
- `SKIP LOCKED` instead of plain `FOR UPDATE`: buyers of one offer don't queue, and no false "out of stock" from `LIMIT` re-checks.
- Payment outside the transaction; the `reserved` state holds the keys meanwhile. The rest of the request is detached from the client's context so closing the tab can't leave it half done.
- Expiry sweep runs inline (startup + before each checkout), not as a background job: nothing to schedule on the free tier.
- 404 instead of 403 for someone else's order; keys only for fulfilled orders, only to the owner.
- Names and prices copied into order items: an order is a receipt and must not change with the catalog.

**Follow-ups**
- No refund path when a payment outlives its reservation (409 + log only).
- The footer's payment-brand strip (VISA, Mastercard, …) may read as "cards accepted"; consider removing it.
- Live check on eneba-tau.vercel.app after merge (the user signs in; I check the purchase from the page).

## 2026-12-01 — Checkout live check

**Done**
- Merged PR #11 (checkout) after all 6 CI checks passed. Render was serving it about 90 s later: `/api/health` ok, and `GET /api/orders` and `POST /api/checkout` answer 401 when signed out. Migration `00005` ran on startup.
- Live purchase on eneba-tau.vercel.app. The user signed in in the browser pane; I don't enter passwords on the production site.
  - Signed out, Checkout → `/login?next=/checkout` → back to `/checkout` after sign-in, cart intact.
  - Declined test payment: message shown, order #1 `failed`, cart kept, stock unchanged (4).
  - Succeeding test payment: `/orders/2` with one key and a Copy button, cart and attempt key cleared, stock 4 → 3.
  - My orders: #2 Completed above #1 Payment declined. `GET /api/orders/999999` → 404.

**Not checked live**
- Another user's order → 404 (needs a second account; covered by the Go integration tests).

**Follow-ups**
- Unchanged from step 8: no refund path when a payment outlives its reservation; consider removing the footer's payment-brand strip.

## 2026-12-01 — Step 9: homepage from independent blocks

**Done**
- Layout service: `layout.blocks` (id, type, title, endpoint, show_all_href, position, enabled) and `GET /api/home`. The frontend renders exactly that list; hiding or reordering is an `UPDATE`.
- One Go package per block under `internal/home/`, each with its own Postgres schema, endpoint and idempotent seed (migrations `00006`–`00011`):
  - banners: hero + 3 side banners, date window, own gradient/ring artwork + generated covers;
  - shortcuts: icon row of store filter links;
  - deals: curated, in stock only, `ends_at` countdown; expired demo deals renew on restart;
  - bestsellers: ranked by baseline + units sold;
  - gift cards: coloured tiles.
- Blocks get product cards through `catalog.Service.Cards(slugs)`. Bestsellers gets sales through the new `orders.FulfilmentListener`: an event after the fulfilment commit, an idempotent counter per order id, and a replay of the last 30 days on startup.
- `Cache-Control: public, max-age=60` on all homepage endpoints (success only).
- Frontend: a type → component registry (unknown types skipped with `console.warn`); per block its own query, skeleton, error + retry and error boundary; scrolling rows with arrows; deal countdown; the hardcoded "Recommended" section is removed.
- Tests: 6 new Go integration tests through the production router, plus a boundary test that fails if a block queries another module's tables (checked that it does). 10 new Vitest tests (150 total).
- Checked in the browser at 1440 px and 375 px (no horizontal scroll). DB-only demo, each screenshotted (`docs/design/implementation/home-*.jpg`), then reverted:
  - disabling `deals` removed it after the 60 s cache;
  - an unknown block type was skipped with a warning;
  - a missing endpoint showed an error only in that block;
  - data of the wrong shape crashed only that block, caught by its boundary.

**Key decisions**
- Modular monolith: one Render free service and one Neon database. The boundary is real anyway: one schema per module, no cross-module SQL or foreign keys (enforced by a test), and contracts that map 1:1 to HTTP calls or events. The README describes the split step by step.
- Bestsellers doesn't read `orders`. Event after commit + idempotent counter, rather than a cross-module query or a write inside the checkout transaction. Production would use a transactional outbox instead of the startup replay.
- Deals store no price: they show the current cheapest offer, the price checkout charges.
- 60 s browser cache is safe: identical for every visitor, and checkout re-checks price and stock. The cost is that a layout change shows within a minute.
- `href` CHECKs use `LIKE` + `strpos(…, chr(92))` instead of a regex with backslashes. The first version's regex was mangled by the shell; it had only run on my local database, so I fixed the unpushed migration and reset those 6 versions locally.

**Follow-ups**
- After merging: check the live homepage. The first start replays the live site's earlier orders into bestsellers.
- Categories tiles from the reference need genres in the catalog.
- Optional: `s-maxage` + `stale-while-revalidate` at the CDN; a transactional outbox for sales events.

## 2026-12-01 — Step 9 fix: maintenance loop (same PR #13)

**Problem (found in review)**
- Ended demo deals only got a new window on restart. With the keep-warm ping every 10 min, Render rarely restarts: all deals would end within ~6 days and "Deals of the day" would disappear.
- Same for bestsellers: a lost notification was only repaired at the next start.

**Done**
- `internal/maintenance`: a `Loop` with an `Interval` and a list of `Task`s.
  - `RunOnce` runs each task with a 1-minute deadline. Errors and panics are logged and the other tasks still run.
  - `Run` ticks until its context is cancelled.
- Started in `main` every `MAINTENANCE_INTERVAL_MIN` (default 15, in `.env.example`). On shutdown, `main` cancels the loop, shuts down HTTP and waits for the loop before closing the pool.
- Tasks (`server.MaintenanceTasks`):
  - release stale reservations;
  - replay the last 24 h of fulfilled orders to bestsellers;
  - renew ended demo deals, only with `SEED_DEMO_DATA`.
- `deals.RenewEndedDemoDeals`: an update-only statement shared by the seed and the loop. Running, non-demo and deliberately deleted deals are left alone.
- `FulfilmentListener.OrderFulfilled` now reports whether the event was new. `ReplayFulfilled` returns how many orders were actually repaired, so the loop only logs real repairs. The startup replay is no longer fatal.
- Tests:
  - 4 unit tests for the loop: failure isolation, panic recovery, deadline, cancel;
  - `TestMaintenanceRun`: an ended deal is back after one run without a restart (and not with demo data off); running, deleted and non-demo deals are untouched; a lost sale is repaired once; a stale key is released.
- Smoke test with the real binary and `MAINTENANCE_INTERVAL_MIN=1`: a deal ended in the local DB was renewed by the running server.

**Key decisions**
- A goroutine in the API rather than a scheduler. The free tier has no worker or cron service; a GitHub cron would need a protected trigger endpoint and runs late; the tasks are tiny and idempotent.
- With several instances each would run the loop. That's correct, just duplicated work; an advisory lock is the next step then.
- Renewal only UPDATEs, so a demo deal removed on purpose isn't re-inserted every 15 minutes.

**Follow-ups**
- Transactional outbox instead of the replay for production scale.

## 2026-12-01 — Homepage blocks live check

**Done**
- Merged PR #13 (homepage blocks + maintenance loop) after all 6 CI checks passed. The new instance started at 12:28:39Z, about 2 minutes after the merge. Before the merge, live `/api/home` was 404.
- Through the Vercel origin (`https://eneba-tau.vercel.app`), every endpoint answers 200 with `Cache-Control: public, max-age=60`:

  | Endpoint | Content |
  |---|---|
  | `/api/home` | 5 blocks in order: banners, shortcuts, deals, bestsellers, gift-cards |
  | `/api/home/banners` | hero `winter-sale` + 3 side banners (gift-cards, nintendo, subscriptions) |
  | `/api/home/shortcuts` | 11 items |
  | `/api/home/deals` | 12 items, all in stock; the first ends 18:28:39Z (6 h after startup, as seeded) |
  | `/api/home/bestsellers` | 12 items, #1 GTA V (PC), #2 Elden Ring (PC), #3 Minecraft (Xbox) |
  | `/api/home/gift-cards` | 6 items |

- In the browser at 1440 px, all 5 sections render, with no section loading or in error and no horizontal scroll.
- Render startup log (12:28:39Z, in order):
  - `catalog` seeded (88 products, 1996 available keys);
  - `stale reservations released` keys 0;
  - `fulfilled orders replayed to listeners` newly_recorded 1;
  - `maintenance loop started` interval 15m0s, tasks 3;
  - `listening` :10000, production.

**Order #2 in Bestsellers**
- The live purchase from the checkout check (order #2: 1 key of `hades-nintendo-switch-eshop-key-europe`) was placed before the bestsellers block existed. The startup replay counted it: `newly_recorded: 1`, and order #2 is the only fulfilled live order (order #1 was declined).
- It is not visible in the row. That product has no seeded baseline, so it has 1 unit, while the seeded top 12 have 22 to 48 units. That is expected, not a failure.
- I didn't query Neon directly; the log line is the evidence.

**Not checked live**
- A maintenance run itself (the first is due at 12:43:39Z). It was covered locally with `MAINTENANCE_INTERVAL_MIN=1` and by `TestMaintenanceRun`.

**Follow-ups**
- None new. Open from step 9: transactional outbox for production scale; Categories tiles need genres.

## 2026-12-01 — Step 10: search suggestions in the header

**Done**
- Handed the step 9 live check (Render deploy, live homepage, logs, DEV_LOG PR) to its own session, so this step could start.
- `GET /api/search/suggest?q=`: at most 6 `{slug, name, image_url, platform, lowest_price_cents}` plus `total`. It calls the catalog's own `List` (q, page_size 6, relevance sort), so there is no second search. Trimmed and collapsed like the store; q under 2 characters → empty list (200); over 100 → 400. `Cache-Control: public, max-age=30`. About 13 ms locally; `EXPLAIN` shows the trigram GIN index serves the `ILIKE OR <%` filter.
- Header `SearchBox`, a WAI-ARIA combobox:
  - 200 ms debounce (own `useDebouncedValue`);
  - TanStack Query `AbortSignal` passed to `fetch`;
  - rows with cover, bold matched part, platform and price; a "See all results" row;
  - ↑/↓ with wrap, Enter, Escape, Tab, and a click on the dimmed page closes;
  - `aria-activedescendant` and a polite status line;
  - loading / no results / error states; full width on phones.
- Tests: a Go subtest (typo finds Elden Ring, max 6 and the same as the store's first 6, short q empty, long q 400, cache header). 15 Vitest tests: the debouncer with fake timers, `highlightParts`, the keyboard reducer and the Enter target. 165 total.
- Checked in the browser at 1440 px and 375 px:
  - typo results;
  - keyboard highlight and Enter → product, Enter with no highlight → `/store?q=`;
  - Escape keeps the text; click to reopen; Tab closes;
  - a click on the dimmed page over a product card closes without navigating;
  - tap on a phone opens the product;
  - error state with a stubbed 503;
  - cancellation: a request delayed by 1.5 s was aborted when the text changed, and only the newer list was shown.
- Reference captured from eneba.com's own search box (`docs/design/reference-search-dropdown.jpg`), read-only; the cookie banner was left untouched. Screenshots are in `docs/design/implementation/search-*`.

**Key decisions**
- Reuse `List` instead of a dedicated query: one ranking to maintain, and the dropdown can't disagree with the results page.
- No DOM test library (it would be a new dependency). The debounce timing, highlight and keyboard logic live in pure functions that Vitest tests; the hook and component are thin wiring, checked in the browser.
- Options are `li role="option"` with click handlers, not links: in the combobox pattern focus stays in the field, and interactive elements inside options confuse screen readers.
- The backdrop closes on click, not mousedown, so a click can't fall through to the page.

**Follow-ups**
- Text completions above the products (needs a query log).
- The struck retail price in rows, if wanted (adds `retail_price_cents` to the payload).

## 2026-12-01 — Search suggestions live check

**Done**
- Merged PR #14 (the homepage live check from the hand-off session) and PR #15 (search suggestions). PR #15 was first updated from main; the DEV_LOG conflict was resolved by keeping both entries, and CI passed again (6/6) before the merge.
- Render served `/api/search/suggest` about 60 s after the merge; Vercel served the new bundle (it contains the combobox code).
- Live API through the Vercel origin:
  - `eldn ring` → 6 Elden Ring editions, Elden Ring first;
  - `e` → `{"items": [], "total": 0}`; `pizzaa` → empty; 101 characters → 400;
  - `Cache-Control: public, max-age=30` arrives through the rewrite (`X-Vercel-Cache: MISS`, so the CDN does not cache it, as intended).
- Live UI on eneba-tau.vercel.app, desktop 1440 px:
  - `eldn ring` shows 6 rows with "Ring" in bold;
  - ↓↓ highlights row 2 (`aria-activedescendant` set, status "6 results, 6 shown…");
  - Escape closes and keeps the text; ↓↓ Enter opens the highlighted product;
  - `pizzaa` → "No results for “pizzaa” – try another spelling."
- Live UI at 375 px: the list spans the search row (16–359 px), no horizontal scroll, 7 rows; tapping a row opens the product.
- No live screenshots were saved: the header shows the signed-in account.

**Found**
- **Bug: dropdown cover thumbnails don't load** unless the browser already has the image cached (e.g. covers shown on the homepage). The `<img loading="lazy">` in the list is never requested; the cover endpoint itself answers in 0.19 s.
  - Reproduced locally with `factorio`: `/suggest` was requested, the cover never was.
  - Setting `loading="eager"` on the element loaded it at once.
  - The local step 10 screenshots hid it, because those covers were already cached from the homepage.
  - Fix (one line, not in this PR): drop `loading="lazy"` from the dropdown thumbnail. At most 6 tiny SVGs, all visible as soon as the list opens.

**Also**
- Committed the hand-off session's chat log (`2026-11-30_36e04479.md`, scanned for personal data). `docs/ai-logs/README.md` now explains that it is a fork of `9db1d6fc`, so its history up to the fork repeats the main log.

## 2026-12-01 — Step 11: polish (cold API, errors, mobile, accessibility, headers)

**Note from step 10:** PR #17 fixed the search dropdown thumbnails (lazy `<img>` never loaded). It was merged and confirmed live: covers that were never requested before are now fetched and shown.

**Done**
- Cold API:
  - a "Waking up the server…" notice after 3 s or a 502/503/504/network error, until the next success;
  - GETs retry only on those errors (1-2-4 s, 3×); POSTs never retry; mutations `retry: false`;
  - checked by patching `fetch` (a 5 s response; 503, 503, success).
- `GET /api/auth/me` → 200 `{"user": null}` when signed out (was 401, a console error on every first visit). Go tests updated.
- Error pages:
  - one 404 page (route, product, order);
  - a route error page with *Try again* inside each layout (pathless child route with its own `errorElement`);
  - a dev-only `/dev/crash`.
- Footer: payment-brand strip removed; a clear demo-shop / test-payments-only / not-affiliated notice.
- `document.title` on every page; SVG favicon, meta description, `robots.txt`, Open Graph card (own artwork, 800×420).
- Mobile pass at 375 px, measured by a script on every page (signed in, signed out, menu and filter drawer open): before, every page had controls under 44 px; after, none, and no horizontal scroll anywhere. Desktop unchanged.
- Accessibility: contrast tokens lightened to AA; `ink-soft` on the panel colour; store heading order; product skeleton without layout shift; desktop checkbox spacing.
- Lighthouse 12.8 (headless Chrome, production build): accessibility, best practices and SEO 100 on home/store/product, mobile and desktop; performance 95–100 (product desktop was 86).
- Security headers in `vercel.json`: nosniff, referrer policy, XFO DENY + CSP `frame-ancestors 'none'`, Permissions-Policy; full CSP as Report-Only, with zero violations locally. `vite preview` reads the same headers.
- Local end-to-end on the new code with a fresh test account: register → typo search → product → cart → declined → success → key → My orders → sign out.
- Tests: 9 new Vitest tests (retry rules, wake tracker), 174 total; Go auth tests adjusted for `/me`.

**Key decisions**
- Retries live in one place (the TanStack Query default), not in the fetch client, so nothing is retried twice and POSTs can't be retried by accident.
- CSP Report-Only first: a wrong enforced CSP blanks the page for visitors; report-only shows the violations without breaking anything.
- Lighthouse via a one-off `npx lighthouse@12` (the user agreed), not added to `package.json`.
- Tap targets: 44 px below `md` only, so the desktop keeps Eneba's density.

**Not done yet**
- The live end-to-end check (item 9) needs the merge; it then needs a real registration on the production site, which the user does.

**Follow-ups**
- Enforce the CSP after watching the live console; optional `report-to` endpoint.

## 2026-12-01 — Polish live check (end-to-end on eneba-tau.vercel.app)

**Done**
- Merged PR #18 (step 11) after 6/6 checks. Vercel served the new bundle about 30 s later; Render answered `/api/auth/me` with 200 about 75 s later.
- Headers on `/` (curl):
  - `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`;
  - `X-Frame-Options: DENY`, `Content-Security-Policy: frame-ancestors 'none'`;
  - `Permissions-Policy`, and the full `Content-Security-Policy-Report-Only`;
  - Vercel adds `Strict-Transport-Security` itself.
  - The API responses through the rewrite carry nosniff/XFO/frame-ancestors too.
- `/api/auth/me` signed out → `{"user":null}`. `robots.txt`, `favicon.svg` and `og-image.jpg` are served.
- Browser pane:
  - `/no-such-page` → "Page not found | keymart." with the 404 page;
  - the footer shows the demo-shop notice and no card brands;
  - no "Waking up the server…" notice on any of five pages (warm server);
  - zero CSP report-only violations.
- End-to-end, with a throwaway account the user registered in the pane. I don't type passwords on production. The first "Registered" hadn't reached the pane (it was hidden and still held the older account with orders #1 and #2), so I checked for 0 orders before buying.
  1. Search "stardw valley" (typo) → 3 Stardew Valley editions, "Valley" bold, covers loaded → ↓↓ Enter opens the GOG edition.
  2. Add to cart → cart: 1 item, €10.59.
  3. Declined test payment → "Payment declined. Nothing was charged and your cart is unchanged." Order #3 failed; offer 83 stock stays 4.
  4. Succeeding test payment → `/orders/4` "Thanks! Here are your keys", one DEMO key with a Copy button; offer 83 stock 4 → 3.
  5. My orders → #4 Completed, #3 Payment declined.
  6. Sign out → `/me` null; `/api/orders` and `/api/orders/4` → 401; the header shows the sign-in link.
- Console: no JavaScript errors and no CSP reports. A fresh signed-out walk through six pages added no error lines. The only lines are failed-request notices for expected API statuses from the run and my probes (402 for the declined payments, 401s after sign-out).

**Notes**
- No live screenshots saved: the pane's header shows the signed-in account.
- A declined payment answers 402, which Chrome lists as a failed request in the console. That's the intended API status, not a bug.

## 2026-12-01 — Step 12: ready to submit

**Done**
- Merged PR #19 (polish live check).
- **README** rewritten for a reviewer with 5 minutes:
  - live URL and the "demo shop, test payments only" notice;
  - "try it in 2 minutes" with typo searches;
  - a table mapping each assignment requirement → how → where in the code;
  - an architecture diagram, short key decisions with links, limitations with next steps, the deliverables.
  - The long write-ups (1,340 lines) moved to `docs/architecture.md`, with links rewritten and every link and anchor checked. Code comments now point there. The four comments in applied migrations stay unedited.
- **Fresh-clone test:** cloned the repo into an empty temp folder and followed the README exactly.
  - DB, API (migrations + seed of 88 products), frontend and both test suites worked unchanged.
  - The README now states versions (Go 1.27+, Node 24+) and "one terminal per block, from the repo root".
- **Secrets check:** all 138 commits on all branches (`git log -p --all`) for:
  - Neon passwords (`npg_`) and connection strings with credentials;
  - GitHub, Render, AWS and Anthropic/OpenAI keys, private keys, bearer tokens and session cookie values.

  Nothing found; the only Neon host name is a placeholder. `.env.example` now also documents `TEST_DATABASE_URL` and the `KEEP_WARM_URL` repository variable.
- **Free tier:**
  - Render's request log showed its health check calling `/api/health` (a DB query) every 5 s.
  - Neon console, measured with the user signed in: 1.33 CU-h on Dec 1, about 60 CU-h/month projected (limit 100). It stayed under only because Render slept when GitHub ran keep-warm late.
  - Fix: `GET /api/livez` (no DB) for Render's health check (`render.yaml`) and keep-warm; maintenance loop hourly; idle DB connections closed after 1 min. Estimate about 15 CU-h/month plus visitors; to confirm in the console after a few days.
- **Risks checklist:** final; every item is done `[x]` or explained `[-]`.
- **Chat logs:** final export as the last commit; redaction rules extended (git-ignored); `docs/ai-logs/README.md` lists every published session.

**Deliverables**

| Deliverable | Where | Status |
|---|---|---|
| GitHub repository | https://github.com/Autornas/Eneba | public, `main` is the submission |
| Public URL (free tier) | https://eneba-tau.vercel.app (Vercel + Render + Neon) | live; end-to-end checked after every step |
| Full agent chat log | `docs/ai-logs/` (`2026-11-30_9db1d6fc.md` main session, `2026-11-30_36e04479.md` hand-off session) | exported, redacted, scanned |
| How to run, decisions, limitations | `README.md`, `docs/architecture.md` | done |
| Risks and status | `docs/risks-and-recommendations.txt` | all items closed or explained |

**After merging this**
- Render applies the new `healthCheckPath` when its blueprint syncs; check the service's settings show `/api/livez`.
- Check the Neon usage graph a few days later.
