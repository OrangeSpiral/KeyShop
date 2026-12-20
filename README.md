# Keyshop

A marketplace for digital game keys in the style of [eneba.com](https://www.eneba.com), built for the
Eneba Intern Assignment 2027. You can browse and search for games, compare sellers, pay with a button
and get a key.

**Live site: https://key-shop-mocha.vercel.app**

> The first visit can take up to a minute. The free server sleeps when nobody uses it, and a banner
> tells you when it is waking up.

![The Keyshop homepage](docs/homepage.jpg)

This is a demo. It is not affiliated with Eneba, the keys are fake and no money moves.

## Try it

1. Search for `mincraft` or `gta 5 steam`, or click a deal on the homepage.
2. Compare the sellers on the product page and put an offer in the cart.
3. Register at checkout. A made-up email address is fine, because nothing is sent to it. Use a password
   you don't use anywhere else.
4. Press **Pay** or **Decline** on the simulated payment page. After paying, your order shows the key.

## What I focused on, and why

The assignment says that a few features done extensively beat many minimal ones. So I chose three to
do well:

| Feature | Why |
|---|---|
| **Checkout and keys** | This is the core of a key shop. The same key must never be sold twice, and paying twice must not give extra keys. |
| **Search** | It is on every page, and people make typos. |
| **Homepage** | The assignment asks for blocks that each have their own source. |

The store, product page, accounts and cart work fully, but I kept them simple.

**Left out on purpose:** real payments, real game covers, seller and admin pages, reviews, wishlists,
other currencies, email verification, password reset, and a cart that follows you to another device.
They would take time from the three features above, without showing much that is new.

## How it's built

```mermaid
flowchart LR
  B["Browser<br/>React + TypeScript"] --> V["Vercel<br/>the website"]
  V -- "/api/*" --> A
  subgraph A["Render: one Go API"]
    direction TB
    H["homepage"] --> M["marketing<br/>banners"]
    H --> P["promo<br/>deals"]
    H --> S["analytics<br/>best sellers"]
    C["catalog<br/>products, search"]
    U["auth<br/>accounts"]
    K["checkout<br/>orders, keys, payments"]
  end
  A --> D[("Neon<br/>PostgreSQL")]
```

| Part | Choice | Why |
|---|---|---|
| Frontend | React, TypeScript, Vite, Tailwind | Required, and it deploys as plain files |
| Backend | Go with its standard library, REST | Few dependencies, so I can explain every line |
| Database | PostgreSQL, with SQL written by hand | It can also do typo-tolerant search, so no extra service is needed |

**Why one API and not a service per homepage block?** Each module has its own tables and doesn't touch
those of another module. So every block already has its own source, and the page still works if one
fails. Separate services would each have to wake up on free hosting. If a block ever needs its own
service, only its module has to change.

## The interesting parts

**Two people can't buy the same key.** Checkout reserves the keys for 15 minutes while you pay. It locks
the rows it picks, and others skip locked rows. A test lets ten buyers go for one key at the same moment:
one gets it and nine hear that it's sold out. If nobody pays, the key is free again after 15 minutes,
without a background job.

**Paying twice changes nothing.** Payment companies sometimes report a payment more than once. Only the
first report has an effect. The simulated payment sits behind an interface, so a real provider could
replace it.

**Search forgives typos.** PostgreSQL compares groups of three letters, so `eldn ring` still looks like
"Elden Ring". If nothing is found, it tries again less strictly, which finds `mincraft`, and says that there was no exact match. A list of
nicknames covers `gta 5`, and in `hades steam key` the word "steam" becomes a filter.

**The homepage comes from the database.** One table says which blocks there are and in what order. The API
loads them at the same time, and leaves out a block that fails or takes longer than 300 ms. The frontend
only draws what it gets.

[docs/how-it-works.md](docs/how-it-works.md) explains all of this step by step.

## How I used AI

- I used [Claude Code](https://claude.com/claude-code) to plan, build and test the whole project.
- I approved every plan before anything was built, and tested each feature myself on the live site.
- Secrets, such as passwords and keys, never went into the chat.

The work was split into days, each with its own goal in [PLAN.md](PLAN.md). That file also has the list of
criteria the app has to meet, and a log of the decisions. [CLAUDE.md](CLAUDE.md) has the rules the AI had to
follow, such as keeping the code simple and running the tests before calling something done. On the last day,
a separate AI agent that hadn't seen the earlier work checked the project like a reviewer. It found problems
that were then fixed, such as typos that search didn't understand.

**The conversations are in [docs/chat-log](docs/chat-log), one file per session.** My prompts and the AI's
replies are there in full. Each tool call is one line, without its output. The export removes secrets.

## Run it yourself

You need Go 1.27, Node 24, PostgreSQL (I used 19) and the migration tool:

```powershell
go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

1. Create two databases, `eneba` and `eneba_test`.
2. Copy `.env.example` to `.env` and fill in your database password. For `KEY_ENCRYPTION_KEY`, use 32 random
   bytes in base64:

   ```powershell
   node -e "console.log(crypto.randomBytes(32).toString('base64'))"
   ```

3. Start the API, from `backend/`:

   ```powershell
   .\scripts\migrate.ps1
   go run ./cmd/seed
   go run ./cmd/api
   ```

4. Start the website in a second terminal, from `frontend/`, and open http://localhost:5173:

   ```powershell
   npm install
   npm run dev
   ```

`cmd/seed` fills the shop with products. Running it again resets the products and deletes all orders.

To run the tests:

```powershell
# from backend/
.\scripts\migrate.ps1 -Test
go vet ./...
go test ./...

# from frontend/
npm run typecheck
npm run lint
npm test
```

Without `TEST_DATABASE_URL`, the tests that need a database are skipped.

## What was checked

There are 76 Go tests and 94 frontend tests, and all of them pass. The Go tests use a real PostgreSQL. They
cover nearly all criteria in [PLAN.md §4](PLAN.md#4-acceptance-criteria-deep-features--cold-start). These were
checked by hand:

| Checked by hand | Where |
|---|---|
| The server waking up: the banner shows, then the page loads by itself (W1, W2) | Live |
| The error and **Retry** button if the server never answers (W3) | Local |
| Search suggestions with the keyboard, and a slow old answer not replacing a new one (S3, S4) | Live |
| Suggestions answer within 100 ms (S6): 95% took under 5 ms | Local |
| A full purchase, up to seeing the key (C5) | Live |
| Signing in on the way to checkout and keeping the cart (C1) | Local |
| Leaving the payment page, coming back, declining, and paying | Local |

Switching homepage blocks off and changing their order (H2, H3) is tested on the API, not by hand on the page.

## Known limits

- **Search** still misses some typos, such as `sekrio` and `godofwar`. For a game that isn't sold here, it
  can show one with a similar name, with a note that there was no exact match.
- **Reservations and logins have no limit.** One account could reserve many keys without paying, and
  passwords can be tried without a pause. A real shop has to prevent both.
- **If the server falls asleep while a page is open**, the next click waits without showing the banner.
- **The store shows a "From" price** even if the product is sold out. The product page has the real stock.
- **The cart, checkout and search bar** have no automated tests in a browser.
