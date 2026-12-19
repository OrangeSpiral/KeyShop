// Package catalog owns products, sellers and their offers (the "catalog" schema).
package catalog

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// DB is what catalog needs from the database. *pgxpool.Pool satisfies it,
// and so does pgx.Tx, which tests use so they can roll back.
type DB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Product is one product as shown in a list, with its price taken from its offers.
type Product struct {
	ID            int64  `json:"id"`
	Slug          string `json:"slug"`
	Title         string `json:"title"`
	Platform      string `json:"platform"`
	Region        string `json:"region"`
	Type          string `json:"type"`
	MinPriceCents int64  `json:"minPriceCents"`
	Currency      string `json:"currency"`
	OffersCount   int    `json:"offersCount"`
}

// The JOIN leaves out products nobody is selling right now. Every offer is in
// EUR (a CHECK in the table), so min(currency) is just "the currency".
const newestSQL = `
SELECT p.id, p.slug, p.title, p.platform, p.region, p.type,
       min(o.price_cents), min(o.currency), count(*)
FROM catalog.products p
JOIN catalog.offers o ON o.product_id = p.id AND o.is_active
GROUP BY p.id
ORDER BY p.release_date DESC NULLS LAST, p.id
LIMIT $1`

// Newest returns the most recently released products that have an active offer.
func Newest(ctx context.Context, db DB, limit int) ([]Product, error) {
	rows, err := db.Query(ctx, newestSQL, limit)
	if err != nil {
		return nil, fmt.Errorf("query newest products: %w", err)
	}
	defer rows.Close()

	products := []Product{} // not nil, so an empty list is [] in JSON and not null
	for rows.Next() {
		var p Product
		err := rows.Scan(&p.ID, &p.Slug, &p.Title, &p.Platform, &p.Region, &p.Type,
			&p.MinPriceCents, &p.Currency, &p.OffersCount)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read products: %w", err)
	}
	return products, nil
}

const countSQL = `SELECT count(DISTINCT product_id) FROM catalog.offers WHERE is_active`

// Count returns how many products have an active offer.
func Count(ctx context.Context, db DB) (int, error) {
	var n int
	if err := db.QueryRow(ctx, countSQL).Scan(&n); err != nil {
		return 0, fmt.Errorf("count products: %w", err)
	}
	return n, nil
}
