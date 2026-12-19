// Command seed clears the catalog, homepage, key and order tables and refills them
// with demo data. The data is the same on every run. Accounts stay.
//
//	go run ./cmd/seed         # DATABASE_URL
//	go run ./cmd/seed -prod   # PROD_DATABASE_URL (Neon)
//
// If the database is not on this computer, it first asks you to confirm.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/checkout"
	"marketplace/internal/platform/config"
)

func main() {
	prod := flag.Bool("prod", false, "seed PROD_DATABASE_URL instead of DATABASE_URL")
	flag.Parse()
	if err := run(*prod); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(prod bool) error {
	cfg, err := config.Load() // also loads .env, which holds PROD_DATABASE_URL
	if err != nil {
		return err
	}
	// The API has to use the same secret, or it can't read the keys.
	keyCipher, err := checkout.NewKeyCipher(cfg.KeySecret)
	if err != nil {
		return err
	}
	url := cfg.DatabaseURL
	if prod {
		url = os.Getenv("PROD_DATABASE_URL")
		if url == "" {
			return errors.New("PROD_DATABASE_URL is not set in .env")
		}
	}
	connCfg, err := pgx.ParseConfig(url)
	if err != nil {
		return fmt.Errorf("parse database URL: %w", err)
	}

	// Decided by the host, not by the -prod flag, so a live URL pasted into
	// DATABASE_URL by mistake is caught too.
	if !isLocal(connCfg.Host) && !confirm(os.Stdin, os.Stdout, connCfg.Host, connCfg.Database) {
		return errors.New("cancelled, nothing was changed")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	conn, err := pgx.ConnectConfig(ctx, connCfg)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer conn.Close(ctx)

	// All in one transaction: if anything fails, the old data is still there.
	data := generate()
	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error { return write(ctx, tx, data, keyCipher) })
	if err != nil {
		return err
	}
	fmt.Printf("Seeded %s on %s: %d products, %d offers, %d sellers, %d keys\n",
		connCfg.Database, connCfg.Host, len(data.products), len(data.offers), len(data.sellers), len(data.keys))
	return nil
}

func isLocal(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// confirm asks the user to type the database name. Anything else, including no
// input at all (e.g. when run from a script), means no.
func confirm(in io.Reader, out io.Writer, host, database string) bool {
	fmt.Fprintf(out, "WARNING: this is a live database, not one on this computer.\n")
	fmt.Fprintf(out, "  host:     %s\n  database: %s\n", host, database)
	fmt.Fprintf(out, "Seeding deletes every product, offer, seller, sales number and homepage block in it and adds the demo data again.\n")
	fmt.Fprintf(out, "It also deletes every KEY and every ORDER that users placed. Their accounts stay.\n")
	fmt.Fprintf(out, "Type the database name (%s) to continue: ", database)
	answer, _ := bufio.NewReader(in).ReadString('\n')
	return strings.TrimSpace(answer) == database
}

// write replaces everything in the catalog and homepage tables with the given data,
// and deletes all orders.
func write(ctx context.Context, tx pgx.Tx, data catalogData, keyCipher checkout.KeyCipher) error {
	if err := writeCatalog(ctx, tx, data); err != nil {
		return err
	}
	if err := writeHomepage(ctx, tx, data); err != nil {
		return err
	}
	return writeKeys(ctx, tx, data.keys, keyCipher)
}

// writeKeys also deletes the orders, because they belong to the old offers and keys.
func writeKeys(ctx context.Context, tx pgx.Tx, keys []key, keyCipher checkout.KeyCipher) error {
	_, err := tx.Exec(ctx, `TRUNCATE commerce.keys, commerce.payments, commerce.order_items, commerce.orders RESTART IDENTITY`)
	if err != nil {
		return fmt.Errorf("clear orders and keys: %w", err)
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"commerce", "keys"},
		[]string{"offer_id", "code_encrypted"},
		pgx.CopyFromSlice(len(keys), func(i int) ([]any, error) {
			return []any{keys[i].offerID, keyCipher.Encrypt(keys[i].code)}, nil
		}))
	if err != nil {
		return fmt.Errorf("copy keys: %w", err)
	}
	return nil
}

func writeCatalog(ctx context.Context, tx pgx.Tx, data catalogData) error {
	_, err := tx.Exec(ctx, `TRUNCATE catalog.product_aliases, catalog.offers, catalog.products, catalog.sellers RESTART IDENTITY`)
	if err != nil {
		return fmt.Errorf("clear catalog: %w", err)
	}

	// COPY sends all rows in one go; 1,200 separate INSERTs to Neon would be slow.
	// IDs restart at 1 and follow row order, so row i gets ID i+1 (see offer).
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"catalog", "sellers"},
		[]string{"name", "rating", "sales_count", "joined_at"},
		pgx.CopyFromSlice(len(data.sellers), func(i int) ([]any, error) {
			s := data.sellers[i]
			return []any{s.name, s.rating, s.salesCount, s.joinedAt}, nil
		}))
	if err != nil {
		return fmt.Errorf("copy sellers: %w", err)
	}

	_, err = tx.CopyFrom(ctx, pgx.Identifier{"catalog", "products"},
		[]string{"slug", "title", "platform", "region", "type", "genres", "release_date", "cover_url", "description"},
		pgx.CopyFromSlice(len(data.products), func(i int) ([]any, error) {
			p := data.products[i]
			coverURL := "/api/covers/" + p.slug + ".svg" // the placeholder, see catalog.CoverHandler
			return []any{p.slug, p.title, p.platform, p.region, p.kind, p.genres, p.released, coverURL, p.description}, nil
		}))
	if err != nil {
		return fmt.Errorf("copy products: %w", err)
	}

	_, err = tx.CopyFrom(ctx, pgx.Identifier{"catalog", "offers"},
		[]string{"product_id", "seller_id", "price_cents"},
		pgx.CopyFromSlice(len(data.offers), func(i int) ([]any, error) {
			o := data.offers[i]
			return []any{o.productID, o.sellerID, o.priceCents}, nil
		}))
	if err != nil {
		return fmt.Errorf("copy offers: %w", err)
	}

	_, err = tx.CopyFrom(ctx, pgx.Identifier{"catalog", "product_aliases"},
		[]string{"product_id", "alias"},
		pgx.CopyFromSlice(len(data.aliases), func(i int) ([]any, error) {
			a := data.aliases[i]
			return []any{a.productID, a.alias}, nil
		}))
	if err != nil {
		return fmt.Errorf("copy aliases: %w", err)
	}
	return nil
}

// writeHomepage fills the homepage's layout and the tables its blocks read.
func writeHomepage(ctx context.Context, tx pgx.Tx, data catalogData) error {
	_, err := tx.Exec(ctx, `TRUNCATE analytics.product_sales, marketing.banners, promo.deals, homepage.homepage_layout RESTART IDENTITY`)
	if err != nil {
		return fmt.Errorf("clear homepage: %w", err)
	}

	_, err = tx.CopyFrom(ctx, pgx.Identifier{"analytics", "product_sales"},
		[]string{"product_id", "units_sold"},
		pgx.CopyFromSlice(len(data.sales), func(i int) ([]any, error) {
			return []any{int64(i + 1), data.sales[i]}, nil
		}))
	if err != nil {
		return fmt.Errorf("copy sales: %w", err)
	}

	now := time.Now()
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"promo", "deals"},
		[]string{"offer_id", "discount_pct", "ends_at"},
		pgx.CopyFromSlice(len(data.deals), func(i int) ([]any, error) {
			d := data.deals[i]
			return []any{d.offerID, d.discountPct, now.AddDate(0, 0, d.days)}, nil
		}))
	if err != nil {
		return fmt.Errorf("copy deals: %w", err)
	}

	_, err = tx.CopyFrom(ctx, pgx.Identifier{"marketing", "banners"},
		[]string{"position", "title", "subtitle", "image_url", "cta_url", "active_from"},
		pgx.CopyFromSlice(len(banners), func(i int) ([]any, error) {
			b := banners[i]
			// Since yesterday, in case the clocks of this computer and the database differ.
			return []any{i + 1, b.title, b.subtitle, b.imageURL, b.ctaURL, now.AddDate(0, 0, -1)}, nil
		}))
	if err != nil {
		return fmt.Errorf("copy banners: %w", err)
	}

	_, err = tx.CopyFrom(ctx, pgx.Identifier{"homepage", "homepage_layout"},
		[]string{"position", "block_type", "title", "config"},
		pgx.CopyFromSlice(len(layout), func(i int) ([]any, error) {
			b := layout[i]
			// Steps of 10 leave room to move a block in between by hand.
			return []any{(i + 1) * 10, b.blockType, b.title, b.config}, nil
		}))
	if err != nil {
		return fmt.Errorf("copy layout: %w", err)
	}
	return nil
}
