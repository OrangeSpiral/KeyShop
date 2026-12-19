// Command seed clears the catalog tables and refills them with demo data.
// The data is the same on every run.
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
	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error { return write(ctx, tx, data) })
	if err != nil {
		return err
	}
	fmt.Printf("Seeded %s on %s: %d products, %d offers, %d sellers\n",
		connCfg.Database, connCfg.Host, len(data.products), len(data.offers), len(data.sellers))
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
	fmt.Fprintf(out, "Seeding deletes every product, offer and seller in it and adds the demo data again.\n")
	fmt.Fprintf(out, "Type the database name (%s) to continue: ", database)
	answer, _ := bufio.NewReader(in).ReadString('\n')
	return strings.TrimSpace(answer) == database
}

// write replaces everything in the catalog tables with the given data.
func write(ctx context.Context, tx pgx.Tx, data catalogData) error {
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
