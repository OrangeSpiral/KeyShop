package catalog

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/platform/httpx"
)

// maxSuggestions is how many rows the header's search dropdown shows.
const maxSuggestions = 6

// searchSQL finds the products that look like the search text ($1), best first.
//
// pg_trgm cuts words into groups of three letters and compares those, so a
// missing or wrong letter only changes a few of them. "a <% b" means "a looks
// like some part of b": word_similarity is at least 0.6, Postgres' default.
// That limit is what keeps nonsense from matching anything.
//
// A title can match by itself and through an alias, hence the GROUP BY.
const searchSQL = `
WITH q AS (
	SELECT catalog.search_text($1) AS text
), matches AS (
	SELECT p.id,
	       starts_with(p.search_title, q.text) AS is_start,
	       word_similarity(q.text, p.search_title) AS part_score,
	       similarity(q.text, p.search_title) AS whole_score
	FROM q JOIN catalog.products p ON q.text <% p.search_title
	UNION ALL
	SELECT a.product_id, true, 1, 1 -- a nickname counts as a perfect match
	FROM q JOIN catalog.product_aliases a ON q.text <> '' AND starts_with(a.alias, q.text)
)
SELECT id
FROM matches
GROUP BY id
ORDER BY bool_or(is_start) DESC, max(part_score) DESC, max(whole_score) DESC, id`

// Search returns the IDs of the products that match the text, best match first.
// The list is empty, not nil, if nothing matches: see Filter.IDs.
func Search(ctx context.Context, db DB, text string) ([]int64, error) {
	rows, err := db.Query(ctx, searchSQL, text)
	if err != nil {
		return nil, fmt.Errorf("search products: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, fmt.Errorf("read search results: %w", err)
	}
	return ids, nil
}

// suggestSQL picks one listing per title, so that one game can't fill the whole
// dropdown: the Global one, or else the cheapest. DISTINCT ON (title) keeps the
// first row of each title in the ORDER BY next to it.
const suggestSQL = `
WITH one_per_title AS (
	SELECT DISTINCT ON (p.title) ` + productColumns + `
	FROM catalog.products p
	JOIN catalog.offers o ON o.product_id = p.id AND o.is_active
	WHERE p.id = ANY($1)
	GROUP BY p.id
	ORDER BY p.title, p.region = 'global' DESC, price, p.id
)
SELECT * FROM one_per_title
ORDER BY array_position($1, id)
LIMIT $2`

// Suggest returns the best matches for the header's search dropdown.
func Suggest(ctx context.Context, db DB, text string) ([]Product, error) {
	ids, err := Search(ctx, db, text)
	if err != nil {
		return nil, err
	}
	return queryProducts(ctx, db, suggestSQL, ids, maxSuggestions)
}

type suggestResponse struct {
	Items []Product `json:"items"`
}

// SuggestHandler serves GET /api/search/suggest?q=.
func SuggestHandler(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		text, err := parseSearchText(r.URL.Query())
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", err.Error())
			return
		}
		items, err := Suggest(r.Context(), db, text)
		if err != nil {
			writeInternalError(w, r, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, suggestResponse{Items: items})
	}
}
