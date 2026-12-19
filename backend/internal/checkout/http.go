package checkout

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"marketplace/internal/auth"
	"marketplace/internal/platform/httpx"
)

// All handlers here have to be wrapped in auth.Require.

const (
	maxBody     = 4 << 10 // 4 KB
	maxItems    = 20      // different offers in one order
	maxQuantity = 10      // keys of one offer
)

// CheckoutHandler serves POST /api/checkout. The body has no prices. If someone
// adds them, they are ignored.
func (s Service) CheckoutHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Items []Item `json:"items"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&body); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_json", "The request must be JSON with the items to buy.")
		return
	}
	if problem := checkItems(body.Items); problem != "" {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_input", problem)
		return
	}

	placed, err := s.Checkout(r.Context(), auth.UserFrom(r.Context()).ID, body.Items)
	var problems ProblemsError
	if errors.As(err, &problems) {
		// The usual error, plus which items it is about.
		httpx.WriteJSON(w, http.StatusConflict, map[string]any{
			"error": map[string]string{
				"code":    "items_unavailable",
				"message": "Some items in your cart aren't available any more, so nothing was ordered.",
			},
			"items": problems.Problems,
		})
		return
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, placed)
}

// checkItems returns what is wrong, written for the user, or "".
func checkItems(items []Item) string {
	if len(items) == 0 {
		return "Your cart is empty."
	}
	if len(items) > maxItems {
		return fmt.Sprintf("You can buy at most %d different items at once.", maxItems)
	}
	seen := map[int64]bool{}
	for _, item := range items {
		if item.Quantity < 1 || item.Quantity > maxQuantity {
			return fmt.Sprintf("You can buy 1 to %d keys of each item.", maxQuantity)
		}
		if seen[item.OfferID] {
			return "The same item is in the cart twice."
		}
		seen[item.OfferID] = true
	}
	return ""
}

// PaymentHandler serves GET /api/payments/{id}.
func (s Service) PaymentHandler(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	payment, err := s.Payment(r.Context(), auth.UserFrom(r.Context()).ID, id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writePrivate(w, payment)
}

// ConfirmFakeHandler serves POST /api/payments/fake/{id}/confirm: the buttons on
// the simulated payment page. It answers with the order. With a real provider the
// buyer's browser couldn't do this. The provider itself would report the outcome.
func (s Service) ConfirmFakeHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Outcome string `json:"outcome"`
	}
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&body)
	if err != nil || (body.Outcome != OutcomeSuccess && body.Outcome != OutcomeDecline) {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_input", `The outcome must be "success" or "decline".`)
		return
	}
	id, err := pathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	userID := auth.UserFrom(r.Context()).ID
	if _, err := s.Payment(r.Context(), userID, id); err != nil { // not this user's payment
		writeError(w, r, err)
		return
	}
	orderID, err := s.Fulfil(r.Context(), id, body.Outcome)
	if err != nil {
		writeError(w, r, err)
		return
	}
	order, err := s.Order(r.Context(), userID, orderID)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writePrivate(w, order)
}

// OrdersHandler serves GET /api/orders.
func (s Service) OrdersHandler(w http.ResponseWriter, r *http.Request) {
	orders, err := s.Orders(r.Context(), auth.UserFrom(r.Context()).ID)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writePrivate(w, map[string]any{"items": orders})
}

// OrderHandler serves GET /api/orders/{id}.
func (s Service) OrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	order, err := s.Order(r.Context(), auth.UserFrom(r.Context()).ID, id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writePrivate(w, order)
}

// pathID reads the {id} in the address. Text that isn't a number can't be the ID
// of anything, so that is ErrNotFound too.
func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, ErrNotFound
	}
	return id, nil
}

// writePrivate answers with one user's data. Browsers and servers on the way may
// not keep a copy.
func writePrivate(w http.ResponseWriter, v any) {
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, v)
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "There is no such order.")
	case errors.Is(err, ErrExpired):
		httpx.WriteError(w, http.StatusConflict, "expired", "The time to pay for this order is over. Nothing was charged.")
	default:
		slog.Error("checkout", "err", err, "path", r.URL.Path, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Something went wrong. Please try again.")
	}
}
