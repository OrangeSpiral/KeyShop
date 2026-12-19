package catalog

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Reader is how other modules read the catalog, since they may not query its tables.
type Reader struct{ DB DB }

const byIDSQL = `
SELECT ` + productColumns + `
FROM catalog.products p
JOIN catalog.offers o ON o.product_id = p.id AND o.is_active
WHERE p.id = ANY($1)
GROUP BY p.id
ORDER BY array_position($1, p.id)`

// ProductsByID returns the products with these IDs, in the same order. Products
// nobody sells right now are left out.
func (r Reader) ProductsByID(ctx context.Context, ids []int64) ([]Product, error) {
	return queryProducts(ctx, r.DB, byIDSQL, ids)
}

// OfferedProduct is a product together with the price of one particular offer.
type OfferedProduct struct {
	Product    Product
	PriceCents int64
}

const activeOffersSQL = `
SELECT id, product_id, price_cents
FROM catalog.offers
WHERE id = ANY($1) AND is_active`

// ProductsByOffer returns the product of each offer, by offer ID. Offers that
// aren't active are left out.
func (r Reader) ProductsByOffer(ctx context.Context, offerIDs []int64) (map[int64]OfferedProduct, error) {
	rows, err := r.DB.Query(ctx, activeOffersSQL, offerIDs)
	if err != nil {
		return nil, fmt.Errorf("query offers by id: %w", err)
	}
	type offerRow struct{ ID, ProductID, PriceCents int64 }
	offers, err := pgx.CollectRows(rows, pgx.RowToStructByPos[offerRow])
	if err != nil {
		return nil, fmt.Errorf("read offers by id: %w", err)
	}

	var productIDs []int64
	for _, o := range offers {
		productIDs = append(productIDs, o.ProductID)
	}
	products, err := r.ProductsByID(ctx, productIDs)
	if err != nil {
		return nil, err
	}
	byID := map[int64]Product{}
	for _, p := range products {
		byID[p.ID] = p
	}

	found := map[int64]OfferedProduct{}
	for _, o := range offers {
		found[o.ID] = OfferedProduct{Product: byID[o.ProductID], PriceCents: o.PriceCents}
	}
	return found, nil
}
