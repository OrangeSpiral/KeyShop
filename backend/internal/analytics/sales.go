// Package analytics counts what is sold (the "analytics" schema).
package analytics

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/catalog"
	"marketplace/internal/homepage"
)

// DB is what analytics needs from the database.
type DB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Sales reads and raises the sales counter.
type Sales struct{ DB DB }

const bestSellingSQL = `
SELECT product_id
FROM analytics.product_sales
WHERE units_sold > 0
ORDER BY units_sold DESC, product_id`

// BestSelling returns the IDs of all products that were ever sold, the most
// sold first.
func (s Sales) BestSelling(ctx context.Context) ([]int64, error) {
	rows, err := s.DB.Query(ctx, bestSellingSQL)
	if err != nil {
		return nil, fmt.Errorf("query sales: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, fmt.Errorf("read sales: %w", err)
	}
	return ids, nil
}

const addSoldSQL = `
INSERT INTO analytics.product_sales AS s (product_id, units_sold) VALUES ($1, $2)
ON CONFLICT (product_id) DO UPDATE SET units_sold = s.units_sold + EXCLUDED.units_sold`

// AddSold raises a product's counter. It uses the caller's transaction, so the
// sale and the counter are always saved together.
func (Sales) AddSold(ctx context.Context, tx pgx.Tx, productID, units int64) error {
	if _, err := tx.Exec(ctx, addSoldSQL, productID, units); err != nil {
		return fmt.Errorf("add to sales: %w", err)
	}
	return nil
}

// BestSellers fills the "best_sellers" block. This module only knows product
// IDs and numbers; the titles and prices come from the catalog.
type BestSellers struct {
	Sales   Sales
	Catalog catalog.Reader
}

type bestSellersData struct {
	Products []catalog.Product `json:"products"`
}

// Fetch returns the most sold products. Config: {"limit": 8}.
func (b BestSellers) Fetch(ctx context.Context, config json.RawMessage) (any, error) {
	limit, err := homepage.Limit(config)
	if err != nil {
		return nil, err
	}
	ids, err := b.Sales.BestSelling(ctx)
	if err != nil {
		return nil, err
	}
	// Limited only now, because products nobody sells any more are left out.
	products, err := b.Catalog.ProductsByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	return bestSellersData{Products: products[:min(limit, len(products))]}, nil
}
