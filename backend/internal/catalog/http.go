package catalog

import (
	"log/slog"
	"net/http"

	"marketplace/internal/platform/httpx"
)

const pageSize = 24

type listResponse struct {
	Items []Product `json:"items"`
	Total int       `json:"total"`
}

// ListHandler serves GET /api/products: the newest products and the total count.
func ListHandler(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := Newest(r.Context(), db, pageSize)
		if err != nil {
			writeInternalError(w, r, err)
			return
		}
		total, err := Count(r.Context(), db)
		if err != nil {
			writeInternalError(w, r, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, listResponse{Items: items, Total: total})
	}
}

// writeInternalError logs the real error and sends the client a generic one.
func writeInternalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("list products", "err", err, "request_id", httpx.RequestIDFrom(r.Context()))
	httpx.WriteError(w, http.StatusInternalServerError, "internal", "could not load products")
}
