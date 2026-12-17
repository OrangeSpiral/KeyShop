# CLAUDE.md

An Eneba-style digital key marketplace, built as the Eneba Intern Assignment 2027.
**[PLAN.md](PLAN.md) is the source of truth** for scope, architecture, acceptance criteria
(H*, S*, C*, W*) and the cut line. Read it before starting a feature.

## Rules

1. **Keep the code simple enough to explain line by line.** The author must be able to
   explain all of it. Use the standard library first, with no frameworks, ORMs or clever
   abstractions. Don't add a dependency without saying why it's needed.
2. **Run the tests before saying something is done.** Report which commands you ran and
   their results. If something can't be run (e.g. no database), say so plainly. Don't call
   it done.
3. **Ask before changing a decision in PLAN.md**: stack, scope, cut line, acceptance
   criteria or architecture. Propose the change and wait for a yes. Then update PLAN.md and
   add a row to its decisions log (§11).

## Stack

- **Frontend:** React + TypeScript (strict) + Vite, React Router, TanStack Query, Tailwind → Vercel
- **Backend:** Go, `net/http` (1.22+ routing patterns), pgx, hand-written SQL, golang-migrate → Render (Docker)
- **Database:** PostgreSQL with `pg_trgm` + `unaccent` → Neon
- **Payments:** simulated `FakeProvider` behind a `PaymentProvider` interface (Stripe test mode is a stretch goal)

## Layout

```
frontend/   React app (features/<name>/, design/ for tokens and shared components, api/ for the fetch client)
backend/    cmd/api, cmd/seed, internal/<module>/, migrations/
docs/       chat-log.md (required deliverable)
```

## Run and test

Prerequisites: Go 1.22+, Node 24+, PostgreSQL 16+ (local or a Neon dev branch).
Copy `.env.example` to `.env` and set `DATABASE_URL`. There's no Makefile (`make` isn't on Windows by default).

PowerShell syntax, one command per line:

```
# backend (from backend/)
migrate -path migrations -database $env:DATABASE_URL up
go run ./cmd/seed
go run ./cmd/api
go vet ./...
go test ./...                # integration tests need TEST_DATABASE_URL; they skip without it

# frontend (from frontend/)
npm install
npm run dev                  # proxies /api to the local backend
npm run typecheck
npm run lint
npm test
```

Keep this section up to date when commands change.

## Conventions

**Go**
- One package per module under `internal/`. A module queries **only its own Postgres schema**
  and talks to other modules through exported interfaces, never their tables.
- Handlers stay thin: decode → call the module → encode. Logic lives in the module.
- `ctx context.Context` is the first parameter of anything that does I/O. Wrap errors with `fmt.Errorf("…: %w", err)`.
- SQL sits next to the code that uses it, as `const` strings, with `$1` parameters. Never build SQL from strings.
- Money is integer cents (`int64`) plus a currency code. Times are UTC `timestamptz`.
- API errors always use `{ "error": { "code": "…", "message": "…" } }`.
- Migrations: never edit one that has been applied. Add a new numbered file.
- Tests are table-driven where it fits. Integration tests use a real Postgres, not mocks of SQL.

**TypeScript / React**
- `strict` mode, no `any`. API response types live in `api/`.
- Server state goes through TanStack Query. Store filters and search live in the URL query string.
- The frontend never hardcodes content (products, banners, deals). It only renders what the API returns.
- Colors, spacing and radii come from the design tokens. No one-off hex values in components.

**General**
- Secrets only in `.env` (gitignored). Add every new variable to `.env.example`.
- Branding is our own name and logo with Eneba's look, plus a "not affiliated with Eneba" footer.
  Don't use Eneba's logo or trademarks.
- Small, focused commits with messages in the imperative ("Add trigram search index").
