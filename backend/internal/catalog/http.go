package catalog

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"marketplace/internal/platform/httpx"
)

// The values the CHECKs in the products table allow.
var (
	platforms = []string{"steam", "xbox", "psn", "nintendo", "ea", "ubisoft"}
	regions   = []string{"global", "eu", "na", "latam"}
	types     = []string{"game", "dlc", "gift_card", "subscription"}
	sorts     = []string{SortRelevance, SortPopular, SortNewest, SortPriceAsc, SortPriceDesc}
)

const (
	maxPage  = 10_000
	maxEuros = 999_999
	maxQuery = 100 // characters in a search
)

type listResponse struct {
	Items    []Product `json:"items"`
	Total    int       `json:"total"`
	PageSize int       `json:"pageSize"`
	Facets   facets    `json:"facets"`
	Genres   []string  `json:"genres"`

	// Only there if a platform word in q was used as a filter.
	SearchedAs *searchedAs `json:"searchedAs,omitempty"`

	// True if nothing matched q well, so the items only look like it.
	Similar bool `json:"similar,omitempty"`
}

// searchedAs says how a search was understood: "hades steam" is the text
// "hades" on the platform steam.
type searchedAs struct {
	Text      string   `json:"text"`
	Platforms []string `json:"platforms"`
}

type facets struct {
	Platform []FacetValue `json:"platform"`
	Region   []FacetValue `json:"region"`
}

// Sales says what sells best. The sales counter belongs to another module, which
// main.go passes in.
type Sales interface {
	// BestSelling returns product IDs, the most sold first.
	BestSelling(ctx context.Context) ([]int64, error)
}

// ListHandler serves GET /api/products: one page of products, plus what the
// store's filters need. The parameters are in PLAN.md §6.
func ListHandler(db DB, sales Sales) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		text, err := parseSearchText(r.URL.Query())
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", err.Error())
			return
		}
		f, sort, page, err := parseListQuery(r.URL.Query())
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", err.Error())
			return
		}

		ctx := r.Context()
		res := listResponse{PageSize: PageSize}
		if text != "" {
			found, err := Search(ctx, db, text)
			if err != nil {
				writeInternalError(w, r, err)
				return
			}
			f.IDs = found.IDs
			res.Similar = found.Similar
			// A platform chosen in the filters wins over one named in the text.
			if f.Platforms == nil && found.Platforms != nil {
				f.Platforms = found.Platforms
				res.SearchedAs = &searchedAs{Text: found.Text, Platforms: found.Platforms}
			}
		}
		order := f.IDs // for SortRelevance
		if sort == SortPopular {
			if order, err = sales.BestSelling(ctx); err != nil {
				writeInternalError(w, r, err)
				return
			}
		}
		if res.Items, err = List(ctx, db, f, sort, order, page); err != nil {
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

// parseSearchText reads and checks q. An empty or missing q means "no search".
func parseSearchText(q url.Values) (string, error) {
	text := strings.TrimSpace(q.Get("q"))
	if utf8.RuneCountInString(text) > maxQuery {
		return "", fmt.Errorf("q must be at most %d characters", maxQuery)
	}
	// Postgres can't store these, so it would answer with an error.
	if !utf8.ValidString(text) || strings.Contains(text, "\x00") {
		return "", errors.New("q is not valid text")
	}
	return text, nil
}

// parseListQuery reads and checks the filters, sort and page. Its errors are written for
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

	sort = SortPopular
	if strings.TrimSpace(q.Get("q")) != "" {
		sort = SortRelevance
	}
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
