# Eneba Intern Assignment: Stack, Scope and Architecture Plan

Status: decisions agreed 2026-12-17 (see §11). Days 1 to 6 built 2026-12-19, day 7 on 2026-12-20.

---

## 1. Guiding principle

The brief says *"a few features done extensively beat many fitting minimal requirements."*
So the plan picks **three features to go deep on** and keeps the rest solid but minimal:

| Depth | Feature | Why this one |
|---|---|---|
| **Deep** | Checkout and key delivery | Eneba's core business. It has real engineering problems: stock reservation, idempotent payment confirmation, no double-selling a key. |
| **Deep** | Search (typos, partial names) | Shown everywhere and easy to demo. Typo tolerance is a clear, testable feature. |
| **Deep** | Server-driven homepage | The brief describes an architecture ("each block from its own backend service"), and that is where design gets judged. |
| Solid | Store catalog (filters, sort, pagination) | Required, and mostly the same query engine as search. |
| Solid | Product page with seller offers | Required. Mostly read-only. |
| Minimal | Authentication | Email + password, session cookie, route guards. No email verification, password reset, OAuth or rate limiting. |
| Minimal | Cart | Lives in the browser (localStorage); the server re-checks it at checkout. |
| Out of scope | See §10 | Stated in the README as conscious cuts. |

---

## 2. Stack

| Layer | Choice | Reason |
|---|---|---|
| Frontend | **React 19 + TypeScript + Vite** | Required (TS preferred). Vite builds fast and deploys as static files. |
| Routing / data | React Router, TanStack Query | URL-driven filters; caching and loading/error states without hand-rolling them. |
| Styling | Tailwind CSS v4. Design tokens measured from eneba.com (colors, type, spacing, Metropolis font) live in `frontend/src/design/tokens.css` as a Tailwind `@theme` block | Fast to match a reference design. Tailwind v4 reads its theme from CSS, so one CSS file is the single source of tokens. |
| Backend | **Go, kept simple**: standard `net/http` (Go 1.22+ method/path patterns; chi only if middleware gets messy), **pgx** with hand-written SQL, plain `.sql` migration files applied with the golang-migrate CLI (`backend/scripts/migrate.ps1` reads `.env`) | No frameworks or ORM, so every line can be explained. Single small binary that starts in milliseconds. |
| API style | **REST + JSON** | Simpler to build, debug and explain in 7 days. |
| Database | **PostgreSQL** (Neon free tier) | `pg_trgm` gives typo-tolerant search with no extra service. Neon's free tier doesn't expire. |
| Payments | **Simulated provider** (`FakeProvider`) behind a `PaymentProvider` interface. Stripe test mode is a stretch goal only. | No external dependency; the interface leaves room for Stripe later without touching checkout logic. |
| Images | **Placeholders**, a `cover_url` per product | Seed URLs point to a backend endpoint that renders an SVG (a simple drawing + title). No third-party image host and no copyright issues; swapping in real art means changing the URL. |
| Hosting | Frontend on **Vercel**, API on **Render** (native Go runtime, free), DB on **Neon** | All free. Render builds with `go build`, so no Dockerfile is needed (and Docker isn't installed locally to test one). Vercel rewrites `/api/*` to Render, so the browser sees one origin and the cookies stay simple. |
| Local dev | Native PostgreSQL 19 on Windows (databases `eneba` and `eneba_test`); plain `go` / `npm` commands, no Makefile or Docker | `make` and Docker aren't installed. |

---

## 3. Architecture

```
                         Browser (React SPA)
                                │  same-origin /api/* (Vercel rewrite)
                                ▼
┌──────────────────────────── Go API (modular monolith) ────────────────────────────┐
│  http layer (net/http): routing, auth middleware, JSON errors, request IDs          │
│                                                                                     │
│  catalog (+ search)     homepage           auth           checkout (+ orders)       │
│     │                   aggregator ──┐       │                │                     │
│     │                      │         │       │         PaymentProvider              │
│     │               ┌──────┼──────┐  │       │       (Fake; Stripe = stretch)       │
│     │             banner bestsell deals      │                │                     │
│     │              svc    svc     svc        │                │                     │
└─────┼───────────────┼──────┼───────┼─────────┼────────────────┼─────────────────────┘
      ▼               ▼      ▼       ▼         ▼                ▼
   catalog schema   marketing  analytics  promo     identity        commerce schema
   (products,       schema     schema     schema    schema          (orders, keys,
    offers, sellers) (banners) (sales     (deals)   (users,          payments)
                               counter)             sessions)
```

**Modular monolith.** Each module owns its own tables in its own Postgres schema, and
modules talk only through Go interfaces, never through each other's tables.

### Homepage (server-driven UI)

- `homepage_layout` table: `position, block_type, title, config (jsonb), enabled`.
- `GET /api/homepage` reads the layout, then **calls each block's provider concurrently**
  with a per-block timeout (300 ms).
- Response: `{ blocks: [{ id, type, title, data }] }`. A block that fails or times out is
  **left out**, and the page still renders.
- The frontend has a `blockType → component` registry. It holds no content, only renderers.
  An unknown block type is skipped.
- Block providers, each behind `type BlockProvider interface { Fetch(ctx, config) (any, error) }`:
  - `hero_banner` → `marketing.banners` (with active-from/active-to dates)
  - `best_sellers` → `analytics.product_sales` (units sold, incremented when an order is paid)
  - `deals` → `promo.deals` (discount %, ends_at, shown as a countdown)

#### Why modules in one service, not separate services

The requirement is really about **ownership and independence**: each block has its own data
source, the frontend doesn't know where content comes from, and one block failing doesn't
break the page. Modules give all of that. Each one has its own schema, sits behind an
interface, and the aggregator treats it like a remote call (timeout, failure means the block
is omitted). Separate services would add cost here and no benefit:

- **Free-tier cold starts add up.** Each Render service sleeps on its own. A homepage built
  from four sleeping services would wait on several wake-ups of up to a minute each, or drop
  every block on a first visit.
- **N× the operations work**: deploys, env vars, health checks, service-to-service auth,
  and logs spread across services, all for a one-person, 7-day project.
- **The usual reasons for microservices don't apply**: independent scaling, independent
  deploys and team autonomy matter at Eneba's size, not in a demo.
- **The split point already exists.** Moving a block out means writing an HTTP-client
  implementation of `BlockProvider`. The aggregator, the response contract and the frontend
  stay as they are.

Enforced by: each block package queries only its own schema (no cross-schema joins), and
modules import each other only through their exported interfaces.

### Search

- The code is part of the `catalog` module (`search.go`), because it reads the product tables.
- Postgres `pg_trgm` + `unaccent` on a normalized `search_title`, with a GIN trigram index.
- It runs first and gives the matching product IDs, best first. Those IDs are then one more
  store filter, so `q` combines with platform, region, price, counts and paging.
- Ranking: exact prefix match > `word_similarity` > `similarity`, with a minimum threshold (0.6).
- **Bigger typos**: only if nothing is found, it searches once more with a threshold of 0.5 (`mincraft`, `hadse`).
  Good matches never get weaker ones next to them. The API then sends `similar: true`, and the page says
  "No exact match, showing similar results".
- A `product_aliases` table (`"gta 5"` → Grand Theft Auto V, `"rdr2"` → Red Dead Redemption 2)
  covers what trigrams can't.
- Endpoints: `GET /api/search/suggest?q=` (top 6, for the header dropdown, debounced
  200 ms on the client; one row per game, opening its Global listing or else the cheapest) and the full results via the catalog endpoint with `q=`.
- **Platform words**: `steam`, `xbox`, `ps5`, `switch`… in a search become the platform filter. The
  word is taken out, along with words like `key` and `cheap`, and the API reports what it understood (`searchedAs`), so the page can move to
  `/search?q=hades&platform=steam`, where the Steam box is ticked and can be unticked. A `platform`
  in the URL wins over the word. `ea` is not a platform word, because it is part of titles ("EA
  Sports FC 26"). If no title is left ("steam", "steam key"), the search runs as typed.
- **Extra words**: if a search without a platform word finds nothing, it is tried once more without
  words that describe the key and not the game (`key`, `cheap`, `global`…). If it already finds
  something, it doesn't change.
- No match above the threshold shows a plain empty state.

### Checkout and key delivery

1. **Cart**: kept in **localStorage** for every visitor, signed in or not, so it survives
   reloads and signing in with nothing to merge. It holds **offer IDs + quantities** (a
   seller + price), not products. The server never stores a cart.
2. **Checkout** (signed in only): `POST /api/checkout` receives the cart items, checks
   that each offer is still active and takes prices from the DB. Then, in one transaction: creates the `order` (status `pending`) → **reserves keys**
   with `SELECT … FOR UPDATE SKIP LOCKED` (keys go to `reserved` with
   `reserved_until = now() + 15 min`) → `PaymentProvider.CreatePayment(order)` → returns a
   payment ID + redirect URL. If anything is invalid it returns `409` with the details, and
   the cart page shows which item changed.
3. **Payment (simulated)**: `/pay/{paymentId}` shows the order total with **Pay** and
   **Decline** buttons. It has no card fields, so we never collect anything card-like.
   The buttons call `POST /api/payments/fake/{paymentId}/confirm` with `{ outcome }`.
4. **Fulfilment**: one function, `checkout.Fulfil(paymentID, outcome)`, which a Stripe
   webhook would also call later. It is **idempotent**: `UPDATE payments SET status=…
   WHERE id=$1 AND status='pending'`, and if no row changes, the payment was already
   handled, so it returns the current state. On success, keys go `reserved → sold` and the
   order is `paid`. On decline, keys go back to `available` and the order is `failed`.
5. **Expiry (lazy, no background job)**: the reservation query treats a key as available when
   `status = 'available'` **or** `status = 'reserved' AND reserved_until < now()`. So an
   abandoned reservation frees itself the moment someone else needs the key. `Fulfil` checks
   the deadline too: confirming a payment after `reserved_until` marks the order `expired` and
   returns `409`. This stays correct even while Render is asleep, when a background job
   wouldn't run at all.
6. **Delivery**: the order page shows the keys (masked, with a reveal + copy button). Keys are
   encrypted at rest (AES-GCM, with the key from an environment variable).
7. Order history at `/account/orders`. A `pending` order past its deadline is shown as expired.
8. **Coming back without paying**: if the cart has an item that is also in an unpaid order, the cart and checkout
   pages link to that order's payment, and say "Reserved for you" instead of "Sold out".

### Authentication

- Argon2id password hashing. An opaque session token is stored as a hash in `identity.sessions`
  and sent in an `HttpOnly; Secure; SameSite=Lax` cookie. Sessions can be revoked on logout.
- `requireAuth` middleware on checkout, orders and account. The frontend has a
  `<ProtectedRoute>` that redirects to `/login?next=…`.
- No login rate limiting. An in-memory limiter would reset every time Render sleeps; listed as a known gap.

### Cold start ("waking up the server")

Render's free tier sleeps after ~15 minutes idle, and the first request can take close to
a minute. A visitor, or an evaluator, could easily think the site is broken. Mitigations:

1. **Wake early.** The SPA calls `GET /api/health` as soon as it loads, before the user does
   anything, so the wake-up starts right away. Health always answers `200` while the process
   is up (so Render's health check passes) with `{ status, db: "ok" | "unavailable" }`. The
   frontend counts the server as up only when `db` is `ok`, which also covers Neon resuming.
   `ok` means three database connections are open, one per homepage block. Otherwise the first
   homepage after a sleep would spend its 300 ms per block on connecting, and lose blocks.
2. **Say what's happening.** If `/api/health` hasn't answered within **3 s**, a full-width
   banner says *"Waking up the server. Free hosting sleeps when idle, so the first load can
   take up to a minute."* It shows a spinner and the seconds elapsed. Pages render their
   skeleton loaders underneath instead of error screens.
3. **Retry instead of failing.** The health check is repeated with backoff (1, 2, 4, 8 s… for up to
   ~90 s total). The other requests wait until it answers, and then start on their own. Only after ~90 s does it show an error, with a
   **Retry** button.
4. **README note**: right next to the public URL, a line saying the first visit may take up to
   a minute while the free server wakes.
5. **Optional keep-warm**: a free uptime monitor pinging `/api/health` every 10 minutes during
   the evaluation window. Check Render's monthly free-instance-hours limit first, since one
   always-on service uses most of it.

The database can sleep too: Neon's free compute suspends when idle, but it wakes in about a
second, so the banner covers it.

---

## 4. Acceptance criteria (deep features + cold start)

Each item is a testable statement. **[core]** items are never cut; **[cut n]** refers to the
cut line in §9. *Verified by*: **IT** = Go integration test against a real Postgres,
**UT** = Go unit test, **M** = manual check, listed in the README.

### Homepage

- **H1 [core]** `GET /api/homepage` returns only `enabled` blocks, in ascending `position` order. *IT*
- **H2 [core]** Setting `enabled=false` on a layout row with SQL removes that block from the live
  page on the next load, with no frontend rebuild or redeploy. *IT + M*
- **H3 [core]** Changing `position` values reorders the blocks on the page. *IT + M*
- **H4 [core]** If one provider returns an error, the response is still `200` with all other blocks,
  and the failure is logged with the block ID. *UT (stub provider)*
- **H5 [core]** If one provider hangs, the endpoint still responds within 300 ms timeout + 100 ms,
  which shows the providers run concurrently and not one after another. *UT (sleeping stub)*
- **H6 [core]** `frontend/src` contains no product, banner or deal content. A block with an
  unknown `type` renders nothing and logs a warning; the page doesn't crash. *M (grep) + component test*
- **H7** A banner outside its `active_from`/`active_to` window, or a deal past `ends_at`, is not
  returned. *IT*
- **H8** After an order is paid, that product's `units_sold` goes up and the `best_sellers`
  block reflects it on the next load. *IT*

### Search

- **S1 [core]** Each query below returns the expected product in the **top 3** results
  (the seed includes these titles):

  | Query | Expected | Tests |
  |---|---|---|
  | `eldn ring` | Elden Ring | typo (missing letter) |
  | `cyberpnk` | Cyberpunk 2077 | typo |
  | `witcher` | The Witcher 3: Wild Hunt | partial, skips article |
  | `minecr` | Minecraft | prefix |
  | `red ded` | Red Dead Redemption 2 | typo across words |
  | `gta 5` | Grand Theft Auto V | alias [cut 4] |
  | `POKEMON` | Pokémon … | case + accent |
  *IT, table-driven*
- **S2 [core]** A nonsense query (`zzqxv`) returns 0 results and the empty state, not unrelated
  low-score matches. *IT*
- **S3 [core]** The header search bar is on every route. Typing 2+ characters shows up to 6
  suggestions within 200 ms debounce + response. ↑/↓ move the selection, Enter opens the
  selected product, and Enter with nothing selected goes to `/search?q=…`. *M*
- **S4 [core]** A slow response for an older query never overwrites results for a newer query
  (the previous request is aborted or ignored). *Component test or M with network throttling*
- **S5 [core]** `q` combines with the store filters: `q=witcher&platform=xbox` returns only Xbox
  products matching "witcher". *IT*
- **S6** `/api/search/suggest` answers in under 100 ms p95 on the seeded data set (local). *M (benchmark)*
- **S7** `hades steam key`, `elden ring xbox` and `gta 5 steam` find their game, and only on that
  platform. `steam gift card` finds only Steam gift cards, `ea sports fc 26` still finds every
  platform, and `zzqxv steam key` still finds nothing. *IT*
- **S8** Bigger typos find their game in the top 3: `mincraft`, `minecarft`, `hadse`, `starfeild`, `wicher`,
  `stardw valey`. Games that aren't sold here (`fortnite`, `valorant`, `rocket league`) still find nothing. *IT*

### Checkout and key delivery

- **C1 [core]** `POST /api/checkout` without a session returns `401`. In the UI, a signed-out user
  who clicks Checkout is sent to `/login?next=/checkout` and lands back on checkout after signing
  in, with the cart unchanged. *IT + M*
- **C2 [core]** The server ignores prices sent by the client. The order total is computed from the
  current offer prices in the DB (tamper test: send a price of 1 cent, get the real total). *IT*
- **C3 [core]** Asking for more units than an offer has available keys, or for an inactive offer,
  returns `409` naming that offer, and no order or reservation is created. *IT*
- **C4 [core]** **Race test**: 10 concurrent checkouts for an offer with exactly 1 available key
  give exactly 1 success and 9 × `409`. The key is reserved exactly once. *IT (goroutines)*
- **C5 [core]** Confirming a payment with `success` marks the order `paid` and its keys `sold`,
  linked to the order items. The order page then shows the keys. *IT + M*
- **C6 [core]** Confirming the same payment twice (a replay) is a no-op the second time: `200`
  with the same order state, and no extra keys assigned. *IT*
- **C7 [core]** Confirming with `decline` marks the order `failed` and returns its keys to
  `available` immediately. *IT*
- **C8 [core]** `GET /api/orders/{id}` for another user's order returns `404`. `GET /api/orders`
  lists only the caller's orders, newest first. *IT*
- **C9 [core]** Changing an offer's price after purchase doesn't change the existing order's
  total or line prices (snapshot). *IT*
- **C10 [core]** After its 15-minute deadline, with no background job running, a reserved key
  can be reserved by another checkout. Confirming the old payment then returns `409 expired`
  and assigns no keys. *IT (clock injected)*
- **C11 [cut 3]** The `keys.code_encrypted` column never contains a plaintext key. Decrypted keys
  are returned only to the order owner of a `paid` order. *IT*

### Cold start

- **W1 [core]** With the API stopped or delayed (e.g. a proxy holding requests), the frontend shows
  the "waking up" banner within 3 s of loading, not an error page. *M (stop the API locally)*
- **W2 [core]** Once the API answers, the banner disappears and the page content loads on its
  own, without a manual refresh. *M*
- **W3** If the API never answers, after ~90 s the banner turns into an error with a working
  **Retry** button. *M*

---

## 5. Data model (core tables)

```
catalog.products   id, slug, title, search_title, description, platform (steam|xbox|psn|nintendo|ea|ubisoft…),
                   region (global|eu|na|…), type (game|dlc|gift_card|subscription), genres[], release_date,
                   cover_url (placeholder SVG endpoint)
                   (lowest price and offer count are calculated from offers, not stored)
catalog.sellers    id, name, rating, sales_count, joined_at
catalog.offers     id, product_id, seller_id, price_cents, currency, is_active
catalog.product_aliases  product_id, alias

commerce.keys      id, offer_id, code_encrypted, status (available|reserved|sold), reserved_until, order_item_id
commerce.orders    id, user_id, status (pending|paid|failed|expired), total_cents, currency, reserved_until, created_at
commerce.order_items  id, order_id, offer_id, product_id, title, platform, region, unit_price_cents, quantity
                   (copied when ordering, so later changes in the catalog don't change the order)
commerce.payments  id, order_id, provider (fake), status (pending|succeeded|declined)
                   (Stripe would add its own reference)

identity.users     id, email (unique, citext), password_hash, created_at
identity.sessions  token_hash, user_id, expires_at

marketing.banners       id, position, title, subtitle, image_url, cta_url, active_from, active_to
promo.deals             offer_id, discount_pct, ends_at
analytics.product_sales product_id, units_sold
homepage.homepage_layout id, position, block_type, title, config, enabled
```

A product is one **platform + region listing** (e.g. "Elden Ring, Steam, Global"), as on
Eneba. Several sellers sell it through **offers**, and each offer has a pool of **keys**.

**Seed data**: a Go seed command generates about 300 products × 2–6 offers each, ~25 sellers,
fake keys, banners and deals. It always includes the fixed titles used in criterion S1.
Seeding again also deletes all keys and orders, because the offers they point to are replaced.
Accounts stay.

---

## 6. API (REST)

```
GET  /api/health                        cheap liveness check, used for the wake-up banner
GET  /api/homepage
GET  /api/products?q=&platform=&region=&type=&genre=&price_min=&price_max=&sort=relevance|price_asc|price_desc|newest|popular&page=
     → { items, total, pageSize, facets: { platform: [{value,count}], region: [{value,count}] }, genres: [..],
         searchedAs?: { text, platforms } }   only when q had a platform word that became a filter
         similar?: true   only when nothing matched q well and the items just look like it
     platform, region, type and genre can repeat (platform=steam&platform=xbox). Prices are whole euros.
     Each facet's counts ignore its own selection. sort=popular uses the sales counter.
     The default sort is popular, or relevance ("Best match") when there is a q.
     Anything invalid → 400
GET  /api/products/{slug}              → product + offers (sorted by price, seller info)
                                         + the same title on other platforms and regions
                                         Each offer has its stock: how many keys can be bought now,
                                         and its deal if one runs: { oldPriceCents, discountPct, endsAt }
GET  /api/offers?ids=1,2               → { items } current product, seller, price and stock for the cart page.
                                         An offer that isn't sold any more is left out
GET  /api/search/suggest?q=            → { items } (same product shape as the store)
GET  /api/covers/{slug}.svg            placeholder cover art
POST /api/auth/register | /api/auth/login | /api/auth/logout ;  GET /api/auth/me
POST /api/checkout   { items: [{offerId, qty}] }   → { paymentId, redirectUrl }
                     | 409 { error, items: [{offerId, reason, available}] }
                     At most 20 offers, and 10 keys of each
GET  /api/payments/{paymentId}          → amount, status and deadline, for the simulated payment page
POST /api/payments/fake/{paymentId}/confirm   { outcome: "success" | "decline" }   → the order | 409 expired
GET  /api/orders ; GET /api/orders/{id} (keys included when paid)
     Checkout, payments and orders need a session. Someone else's payment or order is a 404
```

Errors use a consistent `{ error: { code, message } }` format. Request IDs are logged.

---

## 7. Frontend structure

```
frontend/src/
  app/            router, providers, layout (Header with global search, footer), WakeUpBanner
  design/         tokens.css, buttons, Icon, labels, ProductCard, loading and error boxes
  features/
    homepage/     BlockRenderer + one component per block type, ProductRow
    catalog/      StorePage, FiltersSidebar (URL-synced), Pagination
    search/       SearchBar (autocomplete, keyboard nav); /search is the StorePage with a q
    product/      ProductPage, BuyBox, OffersList
    cart/         CartPage, OrderSummary, WaitingOrder, AddToCartButton, cartStore (localStorage)
    checkout/     CheckoutPage, PaymentPage (simulated), CheckoutSteps
    auth/         AuthPage (login and register), ProtectedRoute, useAuth
    orders/       OrdersPage, OrderPage (also the result of a payment; key reveal/copy)
  api/            typed fetch client (retry/backoff + wake-up state)
```

**Styling and branding:** Eneba's look, with our own name and logo (working name TBD).
Colors, fonts, radii and spacing were measured from eneba.com's computed styles into
`src/design/tokens.css`, and the components are built to match. The footer on every page says the site
is a demo and not affiliated with Eneba. It's responsive, with the header search collapsing on mobile.

---

## 8. Repository layout

```
/frontend            Vite React app (deployed to Vercel)
/backend
  cmd/api            main.go
  cmd/seed           seed data generator
  internal/{catalog,homepage,marketing,promo,analytics,auth,checkout,health,platform/…}
  migrations/        SQL migrations (one schema per module)
  scripts/migrate.ps1  runs golang-migrate with the URL from .env
/README.md           setup, architecture, scope justification, AI usage notes, cold-start note
/docs/chat-log/      exported agent conversations, one file per session (a required deliverable)
/scripts/export-chat-log.mjs  generates docs/chat-log/ and redacts secrets
/PLAN.md, /CLAUDE.md
```

---

## 9. Seven-day schedule and cut line

| Day | Goal | Done when |
|---|---|---|
| 1 | Scaffold both apps, DB migrations, seed, `/api/health`; **deploy a skeleton end to end** (Vercel → Render → Neon) | The public URL shows products from the DB |
| 2 | Catalog API + Store page: filters, platform/region facet counts, sort (newest, price), pagination, URL sync, cover placeholders | Filters combine and the URL can be shared |
| 3 | Search (trigram + aliases + suggest) + header autocomplete; product page with offers and links to the game's other platforms and regions | S1, S2, S5 pass |
| 4 | Search with extra words ("hades steam key"); homepage aggregator + 3 blocks + frontend block registry; "popular" sort; **auth** (register, login, logout, sessions, route guards) | H1–H6 and S7 pass; `/account` redirects signed-out users |
| 5 | Cart (localStorage), checkout, key reservation with lazy expiry, simulated payment, order history | C1–C10 pass |
| 6 | Eneba styling pass, responsive, loading/empty/error states, wake-up banner; remaining criteria | Side-by-side with eneba.com looks close; W1–W2 pass |
| 7 | README (architecture diagram, scope justification, trade-offs, cold-start note), export chat logs, buffer | All three deliverables ready |

### Cut line

If a day ends with its "done when" not met, drop items **from the top of this list** until
the schedule fits again. Every cut goes into the README's "conscious cuts" section.

| # | Cut | What replaces it | Saves |
|---|---|---|---|
| 1 | Stripe test mode (already a stretch) | Simulated provider only | ½–1 day |
| 2 | Deal countdown timer, key reveal/copy polish | Static "ends on" date, plain key text | 1–2 h |
| 3 | Key encryption at rest (C11) | Plaintext in DB, noted as a production must-have | 1–2 h |
| 4 | Search alias table | Trigram search only | 1–2 h |
| 5 | Facet counts | Filters without counts | 1–2 h |
| 6 | Responsive / mobile layout | Desktop only | ½ day |

**Never cut (the floor):** the three deliverables (GitHub, public URL, chat log), README scope
justification and cold-start note, and every **[core]** criterion in §4.

### Risks

| Risk | Mitigation |
|---|---|
| Render free tier sleeps (wake-up close to a minute); the site looks broken | §3 "Cold start": early health ping, wake-up banner, retry with backoff, README note, optional keep-warm |
| Simulated payment looks trivial | It goes through the same `PaymentProvider` interface and idempotent `Fulfil` path a real webhook would; C6/C7/C10 show it |
| Cross-origin cookie issues | Same-origin through Vercel rewrites |
| Scope creep on styling | Fix the tokens on day 1; polish only on day 6 |
| Losing the chat log | Run `node scripts/export-chat-log.mjs` at the end of each session; it writes one file per session into `docs/chat-log/` |

---

## 10. Out of scope (stated in the README)

Seller dashboard, reviews, wishlist, multi-currency, admin UI, email verification,
password reset, OAuth, real images, login rate limiting, server-synced cart (no cart on
another device), "did you mean" suggestions, facet counts beyond platform and region,
background jobs.

---

## 11. Decisions log

| Date | Decision |
|---|---|
| 2026-12-17 | Backend: Go, kept simple: `net/http` (or chi), pgx, no heavy frameworks |
| 2026-12-17 | Payment: simulated provider behind an interface first; Stripe test mode only if time allows |
| 2026-12-17 | Images: placeholders, stored as a URL per product |
| 2026-12-17 | Branding: own name and logo, Eneba's look, "not affiliated" footer |
| 2026-12-17 | Cart in localStorage only; no server cart or merge |
| 2026-12-17 | Reservation expiry is lazy (checked in queries), no background job |
| 2026-12-17 | Dropped "did you mean" and login rate limiting |
| 2026-12-17 | Facet counts for platform and region only |
| 2026-12-17 | Auth moves to day 4, next to the homepage |
| 2026-12-17 | Cold-start mitigation: early health ping, "waking up" banner, retry with backoff, README note |
| 2026-12-18 | Render runs the API on its native Go runtime, not Docker (Docker isn't installed locally to test a Dockerfile) |
| 2026-12-18 | Design tokens live in `tokens.css` (Tailwind v4 `@theme`), not `tokens.ts` |
| 2026-12-18 | `/api/health` is always `200` with a `db` field; the frontend waits for `db: ok` |
| 2026-12-18 | Local development uses a native PostgreSQL 19 install |
| 2026-12-19 | The chat log is a folder, `docs/chat-log/`, with one generated file per session, not a single `docs/chat-log.md` |
| 2026-12-19 | Lowest price and offer count are calculated from the offers, not stored on the product (about 1,200 offers, so it is fast and can't go stale) |
| 2026-12-19 | The seed clears and refills the catalog. On any database that isn't local it first asks for the database name to be typed |
| 2026-12-19 | The store shows one card per listing (platform + region), as eneba.com does, not one card per game |
| 2026-12-19 | The product page links to the same title on other platforms and regions (day 3) |
| 2026-12-19 | The "popular" sort moves to day 4, when the sales counter it needs exists. Until then the default is "newest" |
| 2026-12-19 | `GET /api/products` also returns the list of genres (no counts), so the frontend doesn't hardcode them |
| 2026-12-19 | Search lives in the `catalog` module, not its own one: it reads the product tables, which only `catalog` may query |
| 2026-12-19 | Search suggestions show one row per game, not per listing, so one game can't fill all 6 rows. A row opens the Global listing, or else the cheapest |
| 2026-12-19 | New sort "Best match" (`relevance`), the default when searching |
| 2026-12-19 | Day 4 also makes searches with extra words work ("hades steam key"): a search that finds nothing is retried without words like "steam" and "key" |
| 2026-12-19 | Platform words in a search ("hades steam key") become a visible platform filter instead of being ignored. "Retry without extra words" stays, but only for words like "key" and "cheap" |
| 2026-12-19 | New dependency `golang.org/x/crypto`, for Argon2id password hashing: Go's standard library doesn't have it |
| 2026-12-19 | An offer's price is always the real price. A deal only adds the discount and end date, and the crossed-out old price is calculated from them |
| 2026-12-19 | `/api/health` opens three database connections before it says `db: ok`, because the first homepage after a sleep could miss a block. The 300 ms block timeout stays |
| 2026-12-19 | Checkout, payments and orders are one module, `checkout`: all three use the same tables |
| 2026-12-19 | The cart is a page, `/cart`, not a drawer. The order page also shows the result of a payment |
| 2026-12-19 | Key encryption (C11) is built on day 5 with the rest of key delivery, not on day 6 |
| 2026-12-19 | Seeding again also deletes all keys and orders. Accounts stay |
| 2026-12-19 | The store's default sort is "Most popular", as on eneba.com, not "newest": newest put the same new game next to itself four times |
| 2026-12-20 | A search that finds nothing is repeated with a lower threshold (0.5), because common typos like `mincraft` found nothing. Not lower: then unrelated games show up |
| 2026-12-20 | The product page shows a running deal, with the old price and the time left, like the homepage |
| 2026-12-20 | The cart and checkout pages show an unpaid order with the same items, because leaving the payment page made your own reservation look sold out |
