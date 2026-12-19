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

- **Frontend:** React + TypeScript (strict) + Vite, Tailwind v4, Vitest, oxlint (React Router and TanStack Query when needed) → Vercel
- **Backend:** Go, `net/http` (1.22+ routing patterns), pgx, hand-written SQL, golang-migrate CLI → Render (native Go runtime, no Docker)
- **Database:** PostgreSQL with `pg_trgm` + `unaccent` → Neon
- **Payments:** simulated `FakeProvider` behind a `PaymentProvider` interface (Stripe test mode is a stretch goal)

## Layout

```
frontend/   React app: app/ (shell, wake-up banner), api/ (fetch client, wake logic),
            design/ (tokens.css + shared components), features/<name>/
backend/    cmd/api, cmd/seed, internal/<module>/, internal/platform/ (config, db, httpx),
            migrations/, scripts/migrate.ps1
docs/       chat-log/ (required deliverable, one file per session, generated)
scripts/    export-chat-log.mjs
```

## Run and test

Prerequisites: Go 1.27 (see `backend/go.mod`), Node 24+, PostgreSQL 19 installed natively
(databases `eneba` and `eneba_test`), and the golang-migrate CLI (`go install -tags postgres
github.com/golang-migrate/migrate/v4/cmd/migrate@latest`). No Docker, no Makefile.
Copy `.env.example` to `.env` at the repo root. The user fills in the passwords: **never ask for
them, print them or put them in a command line.** The API and `migrate.ps1` read `.env` themselves.
`KEY_ENCRYPTION_KEY` (32 random bytes in base64) must be the same for the API and the seed, also on Render.

PowerShell syntax, one command per line:

```
# backend (from backend/)
.\scripts\migrate.ps1        # apply migrations to DATABASE_URL
.\scripts\migrate.ps1 -Test  # same for TEST_DATABASE_URL
.\scripts\migrate.ps1 -Prod  # same for PROD_DATABASE_URL (Neon): only when the user asks
go run ./cmd/api             # API on :8080; GET /api/health
go vet ./...
go test ./...                # integration tests need TEST_DATABASE_URL; they skip without it
go run ./cmd/seed            # clears and refills the catalog, homepage and keys in DATABASE_URL, and
                             # deletes all orders (accounts stay)
go run ./cmd/seed -prod      # same for PROD_DATABASE_URL (Neon): only when the user asks. It asks for the
                             # database name; the user types that answer, never Claude

# frontend (from frontend/)
npm install
npm run dev                  # http://localhost:5173, proxies /api to :8080
npm run typecheck
npm run lint
npm test

# chat log (from the repo root)
node scripts/export-chat-log.mjs   # sessions -> docs/chat-log/, secrets redacted; re-run to refresh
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
- Colors, type sizes, spacing and radii come from `src/design/tokens.css` (Tailwind `@theme`,
  measured from eneba.com). No hex values or arbitrary values like `h-[50px]` in components:
  add a token instead.

**General**
- Secrets only in `.env` (gitignored). Add every new variable to `.env.example`.
- Branding is our own name and logo with Eneba's look, plus a "not affiliated with Eneba" footer.
  Don't use Eneba's logo or trademarks.
- Small, focused commits with messages in the imperative ("Add trigram search index").
