// Package checkout owns keys, orders and payments (the "commerce" schema).
//
// Buying takes two steps. Checkout creates an order and reserves its keys for 15
// minutes. Fulfil handles the result of the payment: the keys are sold, or they
// are for sale again.
package checkout

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/catalog"
)

const (
	reservationTime = 15 * time.Minute
	currency        = "EUR" // the only one, see the CHECK in the offers table
)

var (
	ErrNotFound = errors.New("not found")
	ErrExpired  = errors.New("the order was not paid in time")
)

// DB is what checkout needs from the database.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Catalog knows the offers: what they sell and for how much.
type Catalog interface {
	// ProductsByOffer leaves out offers that aren't active.
	ProductsByOffer(ctx context.Context, offerIDs []int64) (map[int64]catalog.OfferedProduct, error)
}

// Sales counts what was sold, for the best sellers.
type Sales interface {
	// AddSold uses our transaction, so an order is counted only if it is really paid.
	AddSold(ctx context.Context, tx pgx.Tx, productID, units int64) error
}

// Service does the buying. main.go connects it to the other modules.
type Service struct {
	DB       DB
	Catalog  Catalog
	Sales    Sales
	Provider PaymentProvider
	Cipher   KeyCipher
	Now      func() time.Time // time.Now, or another time in tests
}

// Item is one line of the cart.
type Item struct {
	OfferID  int64 `json:"offerId"`
	Quantity int   `json:"qty"`
}

// Problem says why an item can't be bought.
type Problem struct {
	OfferID   int64  `json:"offerId"`
	Reason    string `json:"reason"`    // "unavailable" or "out_of_stock"
	Available int    `json:"available"` // how many keys there are
}

// ProblemsError means that nothing was ordered, and why.
type ProblemsError struct{ Problems []Problem }

func (e ProblemsError) Error() string {
	return fmt.Sprintf("%d items can't be bought", len(e.Problems))
}

// Placed is a new order's payment.
type Placed struct {
	PaymentID   int64  `json:"paymentId"`
	RedirectURL string `json:"redirectUrl"`
}

const (
	insertOrderSQL = `
INSERT INTO commerce.orders (user_id, total_cents, currency, reserved_until, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id`

	insertItemSQL = `
INSERT INTO commerce.order_items (order_id, offer_id, product_id, title, platform, region, unit_price_cents, quantity)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id`

	insertPaymentSQL = `INSERT INTO commerce.payments (order_id, provider) VALUES ($1, 'fake') RETURNING id`
)

// keyIsFree is true for keys that can be bought at the time $2. A reservation that
// is over counts as free, so nothing has to clean it up.
const keyIsFree = `(status = 'available' OR (status = 'reserved' AND reserved_until <= $2))`

// FOR UPDATE locks the rows we pick, so nobody else can pick them too. SKIP LOCKED
// passes over rows that another checkout has locked, instead of waiting for it.
const reserveSQL = `
WITH picked AS (
	SELECT id FROM commerce.keys
	WHERE offer_id = $1 AND ` + keyIsFree + `
	ORDER BY id
	LIMIT $3
	FOR UPDATE SKIP LOCKED
)
UPDATE commerce.keys k
SET status = 'reserved', order_item_id = $4, reserved_until = $5
FROM picked
WHERE k.id = picked.id`

// Checkout orders the items for this user and reserves their keys. If an item
// can't be bought it orders nothing and returns a ProblemsError.
func (s Service) Checkout(ctx context.Context, userID int64, items []Item) (Placed, error) {
	// Read before the transaction starts. Each needs its own database connection,
	// and buyers who hold one while waiting for another could block each other.
	var offerIDs []int64
	for _, item := range items {
		offerIDs = append(offerIDs, item.OfferID)
	}
	offers, err := s.Catalog.ProductsByOffer(ctx, offerIDs)
	if err != nil {
		return Placed{}, err
	}

	var problems []Problem
	var total int64
	for _, item := range items {
		offer, ok := offers[item.OfferID]
		if !ok {
			problems = append(problems, Problem{OfferID: item.OfferID, Reason: "unavailable"})
		}
		total += offer.PriceCents * int64(item.Quantity)
	}
	if problems != nil {
		return Placed{}, ProblemsError{problems}
	}

	var placed Placed
	// BeginFunc saves everything if the function returns nil, and nothing if it
	// returns an error.
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		now := s.Now()
		deadline := now.Add(reservationTime)
		var orderID int64
		err := tx.QueryRow(ctx, insertOrderSQL, userID, total, currency, deadline, now).Scan(&orderID)
		if err != nil {
			return fmt.Errorf("insert order: %w", err)
		}
		for _, item := range items {
			offer := offers[item.OfferID]
			p := offer.Product
			var itemID int64
			err := tx.QueryRow(ctx, insertItemSQL, orderID, item.OfferID, p.ID, p.Title, p.Platform, p.Region,
				offer.PriceCents, item.Quantity).Scan(&itemID)
			if err != nil {
				return fmt.Errorf("insert order item: %w", err)
			}
			reserved, err := tx.Exec(ctx, reserveSQL, item.OfferID, now, item.Quantity, itemID, deadline)
			if err != nil {
				return fmt.Errorf("reserve keys: %w", err)
			}
			if n := int(reserved.RowsAffected()); n < item.Quantity {
				problems = append(problems, Problem{OfferID: item.OfferID, Reason: "out_of_stock", Available: n})
			}
		}
		if problems != nil {
			return ProblemsError{problems}
		}

		if err := tx.QueryRow(ctx, insertPaymentSQL, orderID).Scan(&placed.PaymentID); err != nil {
			return fmt.Errorf("insert payment: %w", err)
		}
		placed.RedirectURL, err = s.Provider.CreatePayment(ctx, placed.PaymentID, total, currency)
		if err != nil {
			return fmt.Errorf("create payment: %w", err)
		}
		return nil
	})
	if err != nil {
		return Placed{}, err
	}
	return placed, nil
}

const stockSQL = `
SELECT offer_id, count(*)
FROM commerce.keys
WHERE offer_id = ANY($1) AND ` + keyIsFree + `
GROUP BY offer_id`

// Stock returns how many keys of each offer can be bought now. An offer without
// any isn't in the map, and reading it from there gives 0.
func (s Service) Stock(ctx context.Context, offerIDs []int64) (map[int64]int, error) {
	rows, err := s.DB.Query(ctx, stockSQL, offerIDs, s.Now())
	if err != nil {
		return nil, fmt.Errorf("query stock: %w", err)
	}
	stock := map[int64]int{}
	var offerID int64
	var count int
	_, err = pgx.ForEachRow(rows, []any{&offerID, &count}, func() error {
		stock[offerID] = count
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read stock: %w", err)
	}
	return stock, nil
}
