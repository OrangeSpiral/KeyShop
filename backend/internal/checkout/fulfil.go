package checkout

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// What a payment provider can report.
const (
	OutcomeSuccess = "success"
	OutcomeDecline = "decline"
)

const (
	// Only one request can change a payment from pending to something else. A second
	// one at the same moment waits for the first, and then finds no pending payment.
	finishPaymentSQL = `
UPDATE commerce.payments SET status = $2
WHERE id = $1 AND status = 'pending'
RETURNING order_id`

	refusePaymentSQL = `UPDATE commerce.payments SET status = 'declined' WHERE id = $1`

	orderByPaymentSQL = `
SELECT o.id, o.status
FROM commerce.payments p
JOIN commerce.orders o ON o.id = p.order_id
WHERE p.id = $1`

	orderToFulfilSQL = `
SELECT o.reserved_until, (SELECT sum(quantity) FROM commerce.order_items WHERE order_id = o.id)
FROM commerce.orders o
WHERE o.id = $1`

	// Locks the keys, so that no checkout can take them until we are done.
	lockKeysSQL = `
SELECT k.id
FROM commerce.keys k
JOIN commerce.order_items i ON i.id = k.order_item_id
WHERE i.order_id = $1 AND k.status = 'reserved'
FOR UPDATE OF k`

	sellKeysSQL = `UPDATE commerce.keys SET status = 'sold', reserved_until = NULL WHERE id = ANY($1)`

	freeKeysSQL = `
UPDATE commerce.keys SET status = 'available', reserved_until = NULL, order_item_id = NULL
WHERE id = ANY($1)`

	finishOrderSQL = `UPDATE commerce.orders SET status = $2 WHERE id = $1`

	// In a fixed order, so two payments that count the same products can't block each other.
	unitsPerProductSQL = `
SELECT product_id, sum(quantity)
FROM commerce.order_items
WHERE order_id = $1
GROUP BY product_id
ORDER BY product_id`
)

// Fulfil handles the result of a payment and returns the order's ID. It may be
// called more than once: only the first call changes something, and the others
// return the same order.
//
// If the payment came too late, the order is expired and the error is ErrExpired.
func (s Service) Fulfil(ctx context.Context, paymentID int64, outcome string) (orderID int64, err error) {
	var status string
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var err error
		orderID, status, err = s.finish(ctx, tx, paymentID, outcome)
		return err
	})
	if err != nil {
		return 0, err
	}
	// Only now: an error inside the transaction would undo what it changed.
	if status == "expired" {
		return orderID, ErrExpired
	}
	return orderID, nil
}

// finish does the work of Fulfil inside its transaction, and returns the order
// and its new status.
func (s Service) finish(ctx context.Context, tx pgx.Tx, paymentID int64, outcome string) (orderID int64, status string, err error) {
	paymentStatus := "declined"
	if outcome == OutcomeSuccess {
		paymentStatus = "succeeded"
	}
	err = tx.QueryRow(ctx, finishPaymentSQL, paymentID, paymentStatus).Scan(&orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		// Handled before, or it doesn't exist.
		err = tx.QueryRow(ctx, orderByPaymentSQL, paymentID).Scan(&orderID, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, "", ErrNotFound
		}
		if err != nil {
			return 0, "", fmt.Errorf("query order of payment: %w", err)
		}
		return orderID, status, nil
	}
	if err != nil {
		return 0, "", fmt.Errorf("update payment: %w", err)
	}

	var deadline time.Time
	var units int
	if err := tx.QueryRow(ctx, orderToFulfilSQL, orderID).Scan(&deadline, &units); err != nil {
		return 0, "", fmt.Errorf("query order: %w", err)
	}
	rows, err := tx.Query(ctx, lockKeysSQL, orderID)
	if err != nil {
		return 0, "", fmt.Errorf("lock keys: %w", err)
	}
	keyIDs, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return 0, "", fmt.Errorf("read locked keys: %w", err)
	}

	// Fewer keys than ordered means that someone took them right at the deadline.
	tooLate := !s.Now().Before(deadline) || len(keyIDs) < units
	keysSQL := freeKeysSQL
	switch {
	case tooLate:
		status = "expired"
		if _, err := tx.Exec(ctx, refusePaymentSQL, paymentID); err != nil {
			return 0, "", fmt.Errorf("refuse payment: %w", err)
		}
	case outcome == OutcomeSuccess:
		status = "paid"
		keysSQL = sellKeysSQL
		if err := s.countSales(ctx, tx, orderID); err != nil {
			return 0, "", err
		}
	default:
		status = "failed"
	}
	if _, err := tx.Exec(ctx, keysSQL, keyIDs); err != nil {
		return 0, "", fmt.Errorf("update keys: %w", err)
	}
	if _, err := tx.Exec(ctx, finishOrderSQL, orderID, status); err != nil {
		return 0, "", fmt.Errorf("update order: %w", err)
	}
	return orderID, status, nil
}

// countSales raises the sales counter of every product in the order.
func (s Service) countSales(ctx context.Context, tx pgx.Tx, orderID int64) error {
	rows, err := tx.Query(ctx, unitsPerProductSQL, orderID)
	if err != nil {
		return fmt.Errorf("query sold products: %w", err)
	}
	type sold struct{ ProductID, Units int64 }
	products, err := pgx.CollectRows(rows, pgx.RowToStructByPos[sold])
	if err != nil {
		return fmt.Errorf("read sold products: %w", err)
	}
	for _, p := range products {
		if err := s.Sales.AddSold(ctx, tx, p.ProductID, p.Units); err != nil {
			return err
		}
	}
	return nil
}
