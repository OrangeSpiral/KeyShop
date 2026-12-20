package catalog

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/platform/httpx"
)

// ProductDetails is everything the product page shows.
type ProductDetails struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Platform    string    `json:"platform"`
	Region      string    `json:"region"`
	Type        string    `json:"type"`
	CoverURL    string    `json:"coverUrl"`
	Description string    `json:"description"`
	Genres      []string  `json:"genres"`
	ReleaseDate *string   `json:"releaseDate"` // YYYY-MM-DD; null for gift cards and subscriptions
	Offers      []Offer   `json:"offers"`      // cheapest first; empty if nobody sells it now
	Versions    []Product `json:"versions"`    // the same title on other platforms and regions
}

// Offer is one seller's price for a product.
type Offer struct {
	ID         int64  `json:"id"`
	PriceCents int64  `json:"priceCents"`
	Currency   string `json:"currency"`
	Seller     Seller `json:"seller"`
	Stock      int    `json:"stock"`          // keys that can be bought now; ProductHandler fills it in
	Deal       *Deal  `json:"deal,omitempty"` // only if there is one; ProductHandler fills it in
}

// Deal is the discount that is already in an offer's price.
type Deal struct {
	OldPriceCents int64     `json:"oldPriceCents"`
	DiscountPct   int64     `json:"discountPct"`
	EndsAt        time.Time `json:"endsAt"`
}

// Deals says which offers have a discount now. The deals belong to another module,
// which main.go passes in.
type Deals interface {
	// DealsFor takes prices by offer ID and returns the deals by offer ID.
	DealsFor(ctx context.Context, prices map[int64]int64) (map[int64]Deal, error)
}

// Seller is the part of a seller that buyers see next to an offer.
type Seller struct {
	Name       string  `json:"name"`
	Rating     float64 `json:"rating"` // 0.0 to 5.0
	SalesCount int     `json:"salesCount"`
}

const productSQL = `
SELECT id, slug, title, platform, region, type, cover_url, description, genres,
       to_char(release_date, 'YYYY-MM-DD')
FROM catalog.products
WHERE slug = $1`

const offersSQL = `
SELECT o.id, o.price_cents, o.currency, s.name, s.rating, s.sales_count
FROM catalog.offers o
JOIN catalog.sellers s ON s.id = o.seller_id
WHERE o.product_id = $1 AND o.is_active
ORDER BY o.price_cents, s.rating DESC, o.id`

const versionsSQL = `
SELECT ` + productColumns + `
FROM catalog.products p
JOIN catalog.offers o ON o.product_id = p.id AND o.is_active
WHERE p.title = $1 AND p.id <> $2
GROUP BY p.id
ORDER BY p.platform, p.region`

// Get returns one product with its offers and other versions. If there is no
// product with this slug, the error is pgx.ErrNoRows.
func Get(ctx context.Context, db DB, slug string) (ProductDetails, error) {
	var p ProductDetails
	err := db.QueryRow(ctx, productSQL, slug).Scan(&p.ID, &p.Slug, &p.Title, &p.Platform, &p.Region,
		&p.Type, &p.CoverURL, &p.Description, &p.Genres, &p.ReleaseDate)
	if err != nil {
		return p, fmt.Errorf("query product: %w", err)
	}
	if p.Offers, err = offers(ctx, db, p.ID); err != nil {
		return p, err
	}
	p.Versions, err = queryProducts(ctx, db, versionsSQL, p.Title, p.ID)
	return p, err
}

func offers(ctx context.Context, db DB, productID int64) ([]Offer, error) {
	rows, err := db.Query(ctx, offersSQL, productID)
	if err != nil {
		return nil, fmt.Errorf("query offers: %w", err)
	}
	defer rows.Close()

	list := []Offer{}
	for rows.Next() {
		var o Offer
		err := rows.Scan(&o.ID, &o.PriceCents, &o.Currency, &o.Seller.Name, &o.Seller.Rating, &o.Seller.SalesCount)
		if err != nil {
			return nil, fmt.Errorf("scan offer: %w", err)
		}
		list = append(list, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read offers: %w", err)
	}
	return list, nil
}

// ProductHandler serves GET /api/products/{slug}.
func ProductHandler(db DB, stock Stock, deals Deals) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		product, err := Get(r.Context(), db, r.PathValue("slug"))
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "no such product")
			return
		}
		if err != nil {
			writeInternalError(w, r, err)
			return
		}
		var offerIDs []int64
		prices := map[int64]int64{}
		for _, o := range product.Offers {
			offerIDs = append(offerIDs, o.ID)
			prices[o.ID] = o.PriceCents
		}
		inStock, err := stock.Stock(r.Context(), offerIDs)
		if err != nil {
			writeInternalError(w, r, err)
			return
		}
		running, err := deals.DealsFor(r.Context(), prices)
		if err != nil {
			writeInternalError(w, r, err)
			return
		}
		for i, o := range product.Offers {
			product.Offers[i].Stock = inStock[o.ID]
			if deal, ok := running[o.ID]; ok {
				product.Offers[i].Deal = &deal
			}
		}
		httpx.WriteJSON(w, http.StatusOK, product)
	}
}
