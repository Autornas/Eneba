# keymart. – an Eneba-style digital-key marketplace

**Live: https://eneba-tau.vercel.app** · API health: https://eneba-tau.vercel.app/api/health

A marketplace for game keys, gift cards and subscriptions in the look of eneba.com. It has a
store with filters, a homepage built from independent blocks, typo-tolerant search, product pages
with offers from several sellers, a checkout that delivers a key, and accounts. Internship
assignment ([brief](docs/Eneba%20Internship%20Assignment.pdf)).

> **Demo shop – test payments only.** Checkout has no card fields; you pick "Test payment –
> succeeds" or "Test payment – declined". No money moves, and the keys are generated fake codes.
> Not affiliated with Eneba.

## Try it in 2 minutes

1. **Search with typos** in the header: `eldn ring`, `mincraft`, `cybrpunk`, `mario cart`. The
   dropdown suggests products as you type; ↑/↓ and Enter work.
2. **Browse the store:** filter by platform, region, type and price, sort, and change pages. The URL
   keeps the state, so Back and shared links work.
3. **Open a product:** compare seller offers, switch between platform/region editions, add to cart.
4. **Check out:** create an account (any email-shaped address works; nothing is sent). Pay with
   "Test payment – declined" (nothing is bought, the cart stays), then "Test payment – succeeds".
   You land on the order with your key and a Copy button. *My orders* lists both attempts.
5. **The homepage** is assembled from the API: banners, shortcuts, deals with countdowns,
   bestsellers (your purchase counts) and gift cards.

The API runs on a free instance. If nobody has visited for a while, the first request can take
up to a minute; a "Waking up the server…" notice says so.

## The assignment, requirement by requirement

| Requirement | How it's done | Where |
|---|---|---|
| **Store**: browse everything, filter (platform, region, price), sort, search by name | One SQL listing query with whitelisted sort, filters on the cheapest in-stock offer, pagination, facet counts. The page state lives in the URL. | [`catalog/store.go`](backend/internal/catalog/store.go), [`features/store`](frontend/src/features/store) · [details](docs/architecture.md#filtering-sorting-pagination) |
| **Homepage** from blocks, each with its own backend service or database; nothing hardcoded | A layout endpoint lists the blocks from the DB. Each block is its own Go package with its own Postgres schema and endpoint. The frontend picks a component per `type`. A test fails if one block queries another block's tables. | [`backend/internal/home`](backend/internal/home), [`features/home`](frontend/src/features/home) · [details](docs/architecture.md#homepage-blocks) |
| **Search** from anywhere, copes with typos and partial names | `pg_trgm` word similarity (threshold measured on the data) plus prefix/substring ranking. The header dropdown reuses the same query. | [`catalog/store.go`](backend/internal/catalog/store.go), [`catalog/suggest.go`](backend/internal/catalog/suggest.go), [`features/search`](frontend/src/features/search) · [details](docs/architecture.md#search) |
| **Product page** with offers from several sellers | Details, all offers (cheapest in stock first, live stock), and the other platform/region editions of the same title. | [`catalog/store.go`](backend/internal/catalog/store.go) (`Product`), [`features/product`](frontend/src/features/product) · [details](docs/architecture.md#product-page) |
| **Checkout**: cart, pay, receive the key; simulated payment | Keys are reserved with `SELECT … FOR UPDATE SKIP LOCKED` in a transaction. Payment runs outside the transaction. Idempotency-Key, expiry of stale reservations, order history. | [`backend/internal/orders`](backend/internal/orders), [`features/cart`](frontend/src/features/cart), [`features/checkout`](frontend/src/features/checkout), [`features/orders`](frontend/src/features/orders) · [details](docs/architecture.md#checkout) |
| **Authentication**; checkout and orders for signed-in users only | Server-side sessions in an HttpOnly cookie, bcrypt, rate limit, CSRF guard; protected routes in the API and the SPA. | [`backend/internal/auth`](backend/internal/auth), [`features/auth`](frontend/src/features/auth) · [details](docs/architecture.md#authentication) |
| **Eneba styling**: colours, typography, spacing, components | Tokens measured from eneba.com screenshots, a self-hosted Montserrat font, Eneba's card and layout patterns. The artwork is our own (no logos, generated covers). | [`styles/index.css`](frontend/src/styles/index.css), [`docs/design`](docs/design) · [details](docs/architecture.md#styling) |
| React + TypeScript, Go backend (REST), any database | React 19 + TypeScript (strict) + Vite + Tailwind v4 · Go + chi, REST/JSON · PostgreSQL 17 + `pg_trgm` | [`frontend`](frontend), [`backend`](backend), [`migrations`](backend/db/migrations) |
| Free-tier deployment | Vercel (SPA + `/api` rewrite), Render (Docker, Go API), Neon (Postgres) | [`vercel.json`](frontend/vercel.json), [`render.yaml`](render.yaml) |

Screenshots next to the eneba.com references:
- [homepage](docs/architecture.md#homepage-blocks);
- [search dropdown](docs/architecture.md#search-suggestions-header-autocomplete);
- [polish before/after](docs/architecture.md#polish-cold-api-errors-mobile-accessibility-headers);
- all images: [`docs/design/implementation`](docs/design/implementation).

## Architecture

```mermaid
flowchart LR
    B[Browser<br/>React SPA] -->|"/ and /api/* (one origin)"| V[Vercel<br/>static SPA + rewrite]
    V -->|"/api/*"| API
    subgraph API[Render: Go API, one binary]
        C[catalog + search]
        A[auth]
        O[orders / checkout] -->|FulfilmentListener| BS[home/bestsellers]
        L[home/layout]
        HB[home: banners, deals,<br/>shortcuts, gift cards] -->|"Cards(slugs)"| C
        BS -->|"Cards(slugs)"| C
        M[maintenance loop, hourly]
    end
    API --> N[(Neon Postgres 17<br/>public schema + one schema per block)]
```

- **One origin.** Vercel rewrites `/api/*` to Render. The browser only ever talks to
  `eneba-tau.vercel.app`: first-party `SameSite=Lax` cookies, no CORS.
- **Modular monolith.** One Go binary (the free tier is one service), with real boundaries
  between modules. Each homepage block owns a Postgres schema. Modules talk only through two Go
  interfaces, `Cards(slugs)` and `FulfilmentListener`, which map 1:1 to network calls if a block
  is split out. → [how a block becomes its own service](docs/architecture.md#how-a-block-becomes-its-own-service)
- **Layout per feature:** `backend/internal/<feature>/` (handler → service → store),
  `frontend/src/features/<feature>/`. Migrations are embedded and run on startup.

## Key decisions (short; the reasoning is in [docs/architecture.md](docs/architecture.md))

- **Products and offers are separate.** Price, stock and keys belong to a seller's offer, so a
  product page can compare sellers. Each platform/region edition is its own product, as on
  Eneba. → [data model](docs/architecture.md#data-model)
- **Prices are integer cents** end to end, formatted only in the UI.
- **Search is Postgres, not a search engine:** a `pg_trgm` GIN index, a threshold of 0.5 measured
  on the seed, and user input always bound as parameters. → [search](docs/architecture.md#search)
- **Keys can't be sold twice.**
  - Reservations use `FOR UPDATE SKIP LOCKED` (10 concurrent buyers for 1 key → exactly 1 sale).
  - The payment call happens outside any transaction.
  - An Idempotency-Key makes double clicks safe.
  - → [checkout](docs/architecture.md#checkout)
- **Homepage blocks never read each other's tables.** Bestsellers learn about sales from an
  after-commit event with an idempotent counter, not by querying orders.
  → [bestsellers](docs/architecture.md#bestsellers-where-the-sales-numbers-come-from)
- **Sessions, not JWTs:** a revocable server-side session and a hashed token in the DB.
  → [authentication](docs/architecture.md#authentication)
- **Resilience on a free tier:**
  - GETs retry only on 502/503/504 or network errors, POSTs never.
  - A "Waking up" notice explains a cold start.
  - The keep-warm cron and Render's health check use `/api/livez`, which doesn't touch the
    database, so Neon can scale to zero.
  - → [polish](docs/architecture.md#polish-cold-api-errors-mobile-accessibility-headers),
    [free tier](docs/architecture.md#free-tier-budget-render--neon)
- **Security headers:** `nosniff`, framing blocked, a referrer policy, a Permissions-Policy, and
  a CSP shipped as Report-Only first. → [headers](docs/architecture.md#security-headers)

**Quality, measured:**
- Lighthouse (production build) scores 100 for accessibility, best practices and SEO on home,
  store and product, mobile and desktop, and 95–100 for performance.
- Every control on a 375 px screen is at least 44×44 px.
- 174 Vitest tests, plus 32 Go test functions (44 subtests), most of them integration tests
  against a real Postgres.
- → [Lighthouse](docs/architecture.md#lighthouse)

## Known limitations and what I'd do next

| Limitation | Why it's acceptable here | Next step |
|---|---|---|
| The cart lives in `localStorage`, not on the server | A guest cart without an account; the server re-checks every price and stock at checkout | A server cart that merges on sign-in |
| Simulated payments only, no refunds | The brief allows it; no card data at all | Stripe test mode behind the existing `PaymentProvider` interface; a refund path for payments that outlive their reservation |
| No email verification, password reset or "sign out everywhere" | Out of scope for a demo; sessions are server-side, so revoking is one `DELETE` | Email flows; a session list |
| Rate limit is per process; the Render URL can be called directly, bypassing Vercel | One instance; the limit still holds behind Vercel | Shared limiter (Postgres/Redis); accept only traffic carrying a secret header from the edge |
| Typos that break more than half the trigrams (`eldin rng`, `callofduty`) aren't found | Most one- or two-letter typos are | A fallback query with a lower threshold when there are 0 results; `unaccent` |
| CSP is Report-Only | Zero violations seen; enforcing a wrong CSP blanks the page | Enforce after watching reports; add a `report-to` endpoint |
| No browser-level component/E2E tests | The logic is covered by Go and Vitest tests; the flows were checked in a real browser (and live) at every step | Playwright for the purchase flow (a new dependency, so not added without asking) |
| Bestseller events are recovered by a replay, not an outbox | Idempotent; repairs within an hour | A transactional outbox if the block becomes its own service |
| Free-tier cold start: Render sleeps if keep-warm is delayed, and Neon resumes in ~0.5 s | Explained in the UI | A paid instance, or a cron on a provider without delays |

All risks and their status: [`docs/risks-and-recommendations.txt`](docs/risks-and-recommendations.txt).
The day-by-day log: [`docs/DEV_LOG.md`](docs/DEV_LOG.md).

## Run locally

Requirements: **Go 1.27+**, **Node.js 24+** (npm), **Docker** (for Postgres 17). Run each block
from the repository root, in its own terminal: the API and the dev server keep running.

```powershell
docker compose up -d db
```

```powershell
cd backend; $env:DATABASE_URL = "postgres://eneba:eneba@localhost:5432/eneba?sslmode=disable"; $env:COOKIE_SECURE = "false"; go run ./cmd/api
```

```powershell
cd frontend; npm install; npm run dev
```

Open http://localhost:5173 (if that port is taken, Vite picks the next one and prints it). On
start the API runs its migrations and loads the demo catalog: 88 products, 275 offers, about
2,000 keys. `COOKIE_SECURE=false` is only for plain-http localhost. Every setting is documented in
[`backend/.env.example`](backend/.env.example) and [`frontend/.env.example`](frontend/.env.example).
Checked from a fresh clone on 2026-12-01: the steps above and the tests below work unchanged.

### Tests

```powershell
cd backend; $env:TEST_DATABASE_URL = "postgres://eneba:eneba@localhost:5432/eneba?sslmode=disable"; go test -count=1 ./...
```

```powershell
cd frontend; npm test; npm run typecheck; npm run build
```

- The Go integration tests create a throw-away database per test and drop it afterwards.
- Without `TEST_DATABASE_URL` they're skipped locally; CI (`.github/workflows/ci.yml`) runs
  everything against a `postgres:17` service on every push.

## Project layout

```
backend/    Go API: cmd/api (entrypoint), internal/<feature> (handler → service → store),
            db/migrations (goose, embedded)
frontend/   React SPA: src/features/<feature>, src/components (shared UI), src/api (typed client)
docs/       architecture.md (all decisions), DEV_LOG.md, risks, design references, AI chat logs
scripts/    export-chat-logs.mjs (chat log export with redaction)
```

## AI usage

Built with Claude Code (agentic). I set the scope, the order of the steps and the rules
([`CLAUDE.md`](CLAUDE.md)), reviewed every step and decided every merge; the agent wrote code,
tests and docs and checked the results in a browser. The full conversation history, prompts and
responses, is in [`docs/ai-logs/`](docs/ai-logs/) (see its [README](docs/ai-logs/README.md) for
what each file covers).

## Deliverables

| Deliverable | Where |
|---|---|
| GitHub repository | https://github.com/Autornas/Eneba |
| Public URL (free tier) | https://eneba-tau.vercel.app (Vercel + Render + Neon) |
| Full agent chat log | [`docs/ai-logs/`](docs/ai-logs/) |
