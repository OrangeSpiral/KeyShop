package catalog

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"marketplace/internal/platform/httpx"
)

// The values the CHECKs in the products table allow.
var (
	platforms = []string{"steam", "xbox", "psn", "nintendo", "ea", "ubisoft"}
	regions   = []string{"global", "eu", "na", "latam"}
	types     = []string{"game", "dlc", "gift_card", "subscription"}
	sorts     = []string{SortNewest, SortPriceAsc, SortPriceDesc}
)

const (
	maxPage  = 10_000
	maxEuros = 999_999
)

type listResponse struct {
	Items    []Product `json:"items"`
	Total    int       `json:"total"`
	PageSize int       `json:"pageSize"`
	Facets   facets    `json:"facets"`
	Genres   []string  `json:"genres"`
}

type facets struct {
	Platform []FacetValue `json:"platform"`
	Region   []FacetValue `json:"region"`
}

// ListHandler serves GET /api/products: one page of products, plus what the
// store's filters need. The parameters are in PLAN.md §6.
func ListHandler(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, sort, page, err := parseListQuery(r.URL.Query())
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", err.Error())
			return
		}

		ctx := r.Context()
		res := listResponse{PageSize: PageSize}
		if res.Items, err = List(ctx, db, f, sort, page); err != nil {
			writeInternalError(w, r, err)
			return
		}
		if res.Total, err = Count(ctx, db, f); err != nil {
			writeInternalError(w, r, err)
			return
		}
		if res.Facets.Platform, err = PlatformFacet(ctx, db, f); err != nil {
			writeInternalError(w, r, err)
			return
		}
		if res.Facets.Region, err = RegionFacet(ctx, db, f); err != nil {
			writeInternalError(w, r, err)
			return
		}
		if res.Genres, err = Genres(ctx, db); err != nil {
			writeInternalError(w, r, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

// parseListQuery reads and checks the query string. Its errors are written for
// the API's caller.
func parseListQuery(q url.Values) (f Filter, sort string, page int, err error) {
	// A missing parameter is a nil slice, which Filter reads as "don't filter".
	f = Filter{Platforms: q["platform"], Regions: q["region"], Types: q["type"], Genres: q["genre"]}
	for _, p := range []struct {
		name            string
		values, allowed []string
	}{
		{"platform", f.Platforms, platforms},
		{"region", f.Regions, regions},
		{"type", f.Types, types},
	} {
		for _, v := range p.values {
			if !slices.Contains(p.allowed, v) {
				return f, "", 0, fmt.Errorf("unknown %s %q", p.name, v)
			}
		}
	}

	if f.PriceMinCents, err = parseEuros(q, "price_min"); err != nil {
		return f, "", 0, err
	}
	if f.PriceMaxCents, err = parseEuros(q, "price_max"); err != nil {
		return f, "", 0, err
	}

	sort = SortNewest
	if q.Has("sort") {
		sort = q.Get("sort")
		if !slices.Contains(sorts, sort) {
			return f, "", 0, fmt.Errorf("unknown sort %q", sort)
		}
	}

	page = 1
	if q.Has("page") {
		page, err = strconv.Atoi(q.Get("page"))
		if err != nil || page < 1 || page > maxPage {
			return f, "", 0, fmt.Errorf("page must be a whole number from 1 to %d", maxPage)
		}
	}
	return f, sort, page, nil
}

// parseEuros reads a price in whole euros and returns it in cents, or nil if
// the parameter is missing.
func parseEuros(q url.Values, name string) (*int64, error) {
	if !q.Has(name) {
		return nil, nil
	}
	euros, err := strconv.ParseInt(q.Get(name), 10, 64)
	if err != nil || euros < 0 || euros > maxEuros {
		return nil, fmt.Errorf("%s must be a whole number of euros from 0 to %d", name, maxEuros)
	}
	cents := euros * 100
	return &cents, nil
}

// writeInternalError logs the real error and sends the client a generic one.
func writeInternalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("catalog", "err", err, "path", r.URL.Path, "request_id", httpx.RequestIDFrom(r.Context()))
	httpx.WriteError(w, http.StatusInternalServerError, "internal", "could not load products")
}
