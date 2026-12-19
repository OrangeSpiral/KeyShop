package catalog

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"marketplace/internal/platform/httpx"
)

const maxOfferIDs = 20 // as many as one order can have

// Stock says how many keys there are. The keys belong to another module, which
// main.go passes in.
type Stock interface {
	// Stock returns the number of keys by offer ID. Offers without any are left out.
	Stock(ctx context.Context, offerIDs []int64) (map[int64]int, error)
}

// cartOffer is one offer as the cart shows it.
type cartOffer struct {
	ID         int64   `json:"id"`
	Product    Product `json:"product"`
	SellerName string  `json:"sellerName"`
	PriceCents int64   `json:"priceCents"`
	Stock      int     `json:"stock"`
}

// OffersHandler serves GET /api/offers?ids=1,2: what the offers in a cart cost
// now. Offers that aren't active are left out.
func OffersHandler(db DB, stock Stock) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, err := parseIDs(r.URL.Query().Get("ids"))
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", err.Error())
			return
		}
		offers, err := Reader{DB: db}.ProductsByOffer(r.Context(), ids)
		if err != nil {
			writeInternalError(w, r, err)
			return
		}
		inStock, err := stock.Stock(r.Context(), ids)
		if err != nil {
			writeInternalError(w, r, err)
			return
		}
		items := []cartOffer{}
		for _, id := range ids {
			if o, ok := offers[id]; ok {
				items = append(items, cartOffer{ID: id, Product: o.Product, SellerName: o.SellerName,
					PriceCents: o.PriceCents, Stock: inStock[id]})
			}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
	}
}

// parseIDs reads "1,2,3". Its errors are written for the API's caller.
func parseIDs(text string) ([]int64, error) {
	parts := strings.Split(text, ",")
	if len(parts) > maxOfferIDs {
		return nil, fmt.Errorf("ids can have at most %d numbers", maxOfferIDs)
	}
	var ids []int64
	for _, part := range parts {
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, errors.New("ids must be numbers separated by commas")
		}
		ids = append(ids, id)
	}
	return ids, nil
}
