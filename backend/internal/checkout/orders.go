package checkout

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Order is one order as its buyer sees it.
type Order struct {
	ID            int64       `json:"id"`
	Status        string      `json:"status"` // pending, paid, failed or expired
	TotalCents    int64       `json:"totalCents"`
	Currency      string      `json:"currency"`
	CreatedAt     time.Time   `json:"createdAt"`
	ReservedUntil time.Time   `json:"reservedUntil"` // pay before this
	PaymentID     int64       `json:"paymentId"`
	Items         []OrderItem `json:"items"`
}

// OrderItem is one line of an order, as it was when it was ordered.
type OrderItem struct {
	OfferID        int64    `json:"offerId"`
	Title          string   `json:"title"`
	Platform       string   `json:"platform"`
	Region         string   `json:"region"`
	UnitPriceCents int64    `json:"unitPriceCents"`
	Quantity       int      `json:"quantity"`
	Keys           []string `json:"keys,omitempty"` // only in a single paid order, not in the list
}

// Nothing changes a pending order when its time is over, so that is worked out
// here. $1 is the user, $2 the time and $3 one order, or NULL for all of them.
const ordersSQL = `
SELECT o.id, CASE WHEN o.status = 'pending' AND o.reserved_until <= $2 THEN 'expired' ELSE o.status END,
       o.total_cents, o.currency, o.created_at, o.reserved_until, p.id
FROM commerce.orders o
JOIN commerce.payments p ON p.order_id = o.id
WHERE o.user_id = $1 AND ($3::bigint IS NULL OR o.id = $3)
ORDER BY o.created_at DESC, o.id DESC`

const orderItemsSQL = `
SELECT order_id, offer_id, title, platform, region, unit_price_cents, quantity
FROM commerce.order_items
WHERE order_id = ANY($1)
ORDER BY id`

const soldKeysSQL = `
SELECT i.offer_id, k.code_encrypted
FROM commerce.keys k
JOIN commerce.order_items i ON i.id = k.order_item_id
WHERE i.order_id = $1 AND k.status = 'sold'
ORDER BY k.id`

// Orders returns this user's orders, newest first, without their keys.
func (s Service) Orders(ctx context.Context, userID int64) ([]Order, error) {
	return s.queryOrders(ctx, userID, nil)
}

// Order returns one order, with its keys if it is paid. Someone else's order is
// ErrNotFound, the same as one that doesn't exist.
func (s Service) Order(ctx context.Context, userID, orderID int64) (Order, error) {
	found, err := s.queryOrders(ctx, userID, &orderID)
	if err != nil {
		return Order{}, err
	}
	if len(found) == 0 {
		return Order{}, ErrNotFound
	}
	order := found[0]
	if order.Status == "paid" {
		if err := s.addKeys(ctx, order); err != nil {
			return Order{}, err
		}
	}
	return order, nil
}

func (s Service) queryOrders(ctx context.Context, userID int64, orderID *int64) ([]Order, error) {
	rows, err := s.DB.Query(ctx, ordersSQL, userID, s.Now(), orderID)
	if err != nil {
		return nil, fmt.Errorf("query orders: %w", err)
	}
	orders, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Order, error) {
		var o Order
		err := row.Scan(&o.ID, &o.Status, &o.TotalCents, &o.Currency, &o.CreatedAt, &o.ReservedUntil, &o.PaymentID)
		return o, err
	})
	if err != nil {
		return nil, fmt.Errorf("read orders: %w", err)
	}

	position := map[int64]int{} // order ID → its place in orders
	var ids []int64
	for i, o := range orders {
		position[o.ID] = i
		ids = append(ids, o.ID)
	}
	rows, err = s.DB.Query(ctx, orderItemsSQL, ids)
	if err != nil {
		return nil, fmt.Errorf("query order items: %w", err)
	}
	var id int64
	var item OrderItem
	fields := []any{&id, &item.OfferID, &item.Title, &item.Platform, &item.Region, &item.UnitPriceCents, &item.Quantity}
	_, err = pgx.ForEachRow(rows, fields, func() error {
		order := &orders[position[id]]
		order.Items = append(order.Items, item)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read order items: %w", err)
	}
	return orders, nil
}

// addKeys puts the decrypted keys into the order's items.
func (s Service) addKeys(ctx context.Context, order Order) error {
	rows, err := s.DB.Query(ctx, soldKeysSQL, order.ID)
	if err != nil {
		return fmt.Errorf("query sold keys: %w", err)
	}
	codes := map[int64][]string{} // offer ID → its keys
	var offerID int64
	var encrypted []byte
	_, err = pgx.ForEachRow(rows, []any{&offerID, &encrypted}, func() error {
		code, err := s.Cipher.Decrypt(encrypted)
		codes[offerID] = append(codes[offerID], code)
		return err
	})
	if err != nil {
		return fmt.Errorf("read sold keys: %w", err)
	}
	for i := range order.Items {
		order.Items[i].Keys = codes[order.Items[i].OfferID]
	}
	return nil
}

// Payment is what the payment page shows.
type Payment struct {
	ID            int64     `json:"id"`
	OrderID       int64     `json:"orderId"`
	Status        string    `json:"status"` // the order's status
	AmountCents   int64     `json:"amountCents"`
	Currency      string    `json:"currency"`
	ReservedUntil time.Time `json:"reservedUntil"`
}

const orderOfPaymentSQL = `SELECT order_id FROM commerce.payments WHERE id = $1`

// Payment returns one of this user's payments, or ErrNotFound.
func (s Service) Payment(ctx context.Context, userID, paymentID int64) (Payment, error) {
	var orderID int64
	err := s.DB.QueryRow(ctx, orderOfPaymentSQL, paymentID).Scan(&orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, ErrNotFound
	}
	if err != nil {
		return Payment{}, fmt.Errorf("query payment: %w", err)
	}
	found, err := s.queryOrders(ctx, userID, &orderID) // finds nothing if it is someone else's
	if err != nil {
		return Payment{}, err
	}
	if len(found) == 0 {
		return Payment{}, ErrNotFound
	}
	o := found[0]
	return Payment{ID: paymentID, OrderID: o.ID, Status: o.Status, AmountCents: o.TotalCents,
		Currency: o.Currency, ReservedUntil: o.ReservedUntil}, nil
}
