// Package promo owns the temporary discounts (the "promo" schema).
package promo

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/catalog"
	"marketplace/internal/homepage"
)

// DB is what promo needs from the database.
type DB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Deals fills the "deals" block, and tells the product page which offers have a
// discount. This module only knows the discounts; the product and its price come
// from the catalog.
type Deals struct {
	DB      DB
	Catalog catalog.Reader
}

// Deal is one discounted offer.
type Deal struct {
	OfferID       int64           `json:"offerId"`
	Product       catalog.Product `json:"product"`
	PriceCents    int64           `json:"priceCents"`
	OldPriceCents int64           `json:"oldPriceCents"`
	DiscountPct   int64           `json:"discountPct"`
	EndsAt        time.Time       `json:"endsAt"`
}

type dealsData struct {
	Deals []Deal `json:"deals"`
}

type dealRow struct {
	OfferID     int64
	DiscountPct int64
	EndsAt      time.Time
}

const runningDealsSQL = `
SELECT offer_id, discount_pct, ends_at
FROM promo.deals
WHERE ends_at > now()
ORDER BY ends_at, offer_id`

// Fetch returns the deals that still run, the first to end first. Config: {"limit": 8}.
func (d Deals) Fetch(ctx context.Context, config json.RawMessage) (any, error) {
	limit, err := homepage.Limit(config)
	if err != nil {
		return nil, err
	}
	running, err := d.running(ctx)
	if err != nil {
		return nil, err
	}

	var offerIDs []int64
	for _, row := range running {
		offerIDs = append(offerIDs, row.OfferID)
	}
	offers, err := d.Catalog.ProductsByOffer(ctx, offerIDs)
	if err != nil {
		return nil, err
	}

	deals := []Deal{}
	for _, row := range running {
		offer, ok := offers[row.OfferID]
		if !ok || len(deals) == limit { // not ok: the seller stopped selling it
			continue
		}
		deals = append(deals, Deal{
			OfferID:       row.OfferID,
			Product:       offer.Product,
			PriceCents:    offer.PriceCents,
			OldPriceCents: oldPrice(offer.PriceCents, row.DiscountPct),
			DiscountPct:   row.DiscountPct,
			EndsAt:        row.EndsAt.UTC(),
		})
	}
	return dealsData{Deals: deals}, nil
}

// DealsFor returns the running deals of these offers. prices has each offer's price,
// and both maps go by offer ID.
func (d Deals) DealsFor(ctx context.Context, prices map[int64]int64) (map[int64]catalog.Deal, error) {
	running, err := d.running(ctx)
	if err != nil {
		return nil, err
	}
	deals := map[int64]catalog.Deal{}
	for _, row := range running {
		if price, ok := prices[row.OfferID]; ok {
			deals[row.OfferID] = catalog.Deal{
				OldPriceCents: oldPrice(price, row.DiscountPct),
				DiscountPct:   row.DiscountPct,
				EndsAt:        row.EndsAt.UTC(),
			}
		}
	}
	return deals, nil
}

// running reads the deals that haven't ended, the first to end first. There are only
// a few, so it always reads them all.
func (d Deals) running(ctx context.Context) ([]dealRow, error) {
	rows, err := d.DB.Query(ctx, runningDealsSQL)
	if err != nil {
		return nil, fmt.Errorf("query deals: %w", err)
	}
	running, err := pgx.CollectRows(rows, pgx.RowToStructByPos[dealRow])
	if err != nil {
		return nil, fmt.Errorf("read deals: %w", err)
	}
	return running, nil
}

// oldPrice is the price before a discount: €15 after 25% off was €20.
func oldPrice(cents, discountPct int64) int64 {
	return cents * 100 / (100 - discountPct)
}
