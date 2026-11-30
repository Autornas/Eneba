# Eneba Marketplace (internship assignment)

An Eneba-style digital-key marketplace: store with filters, homepage blocks, typo-tolerant search,
product page with seller offers, checkout with key delivery, and authentication.

> Status: **skeleton** — only the end-to-end health check (frontend → API → database) is implemented.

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

_To be filled in as features land._

1. **Scope** — what is built in depth, what is left out, and why.
2. **Hosting topology** — Vercel rewrites `/api/*` to Render, so the browser sees one origin
   (first-party `SameSite=Lax` cookies, no CORS). Cold starts mitigated by a keep-warm cron.
3. **Homepage blocks** — modular monolith; one module/endpoint/table per block, layout from the DB.
4. **Data model** — ERD; products vs. offers vs. sellers vs. keys; prices in integer cents.
5. **Search** — `pg_trgm` ranking (prefix first, then `word_similarity`), thresholds, limits.
6. **Filtering, sorting, pagination**
7. **Authentication** — sessions vs. JWT, password hashing, cookie flags, CSRF.
8. **Cart** — guest vs. server cart, merge on sign-in.
9. **Checkout** — simulated payment, order states, `FOR UPDATE SKIP LOCKED` key reservation, idempotency.
10. **Styling** — Eneba design tokens and what is approximated.
11. **Seed data & images**
12. **Testing strategy**
13. **Known limitations / production next steps**

## AI usage

Built with Claude Code. Full conversation history: [`docs/ai-logs/`](docs/ai-logs/)
(export with `node scripts/export-chat-logs.mjs`).
Stack risks and the improvement checklist: [`docs/risks-and-recommendations.txt`](docs/risks-and-recommendations.txt).
