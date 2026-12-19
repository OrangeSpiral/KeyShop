// Package catalog owns products, sellers and their offers (the "catalog" schema).
package catalog

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// PageSize is how many products one page of the store shows. 24 fills complete
// rows in a grid of 2, 3 or 4 columns.
const PageSize = 24

// DB is what catalog needs from the database. *pgxpool.Pool satisfies it,
// and so does pgx.Tx, which tests use so they can roll back.
type DB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Product is one product as shown in a list, with its price taken from its offers.
type Product struct {
	ID            int64  `json:"id"`
	Slug          string `json:"slug"`
	Title         string `json:"title"`
	Platform      string `json:"platform"`
	Region        string `json:"region"`
	Type          string `json:"type"`
	CoverURL      string `json:"coverUrl"`
	MinPriceCents int64  `json:"minPriceCents"`
	Currency      string `json:"currency"`
	OffersCount   int    `json:"offersCount"`
}

// Filter says which products to list. A nil field means "don't filter on this".
// Values inside one field are alternatives (Steam or Xbox); different fields
// must all match (Steam or Xbox, and Europe).
type Filter struct {
	IDs           []int64 // what Search found; empty but not nil means it found nothing
	Platforms     []string
	Regions       []string
	Types         []string
	Genres        []string
	PriceMinCents *int64
	PriceMaxCents *int64
}

// Sort orders for List. Anything else sorts by newest.
const (
	SortRelevance = "relevance" // the order in which Search found them
	SortPopular   = "popular"   // most sold first
	SortNewest    = "newest"
	SortPriceAsc  = "price_asc"
	SortPriceDesc = "price_desc"
)

// FacetValue is one filter option and how many products it would show.
type FacetValue struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// productColumns are the columns of Product, in the order queryProducts reads
// them. The query needs products as p, their active offers as o, and GROUP BY p.id.
//
// Every offer is in EUR (a CHECK in the table), so min(currency) is just "the currency".
const productColumns = `p.id, p.slug, p.title, p.platform, p.region, p.type, p.cover_url,
	min(o.price_cents) AS price, min(o.currency) AS currency, count(*) AS offers`

// filteredSQL is the shared start of the queries below: the products that match
// a Filter, each with its lowest price. $1 to $7 are Filter.args.
//
// The JOIN leaves out products nobody is selling right now.
const filteredSQL = `
WITH filtered AS (
	SELECT ` + productColumns + `, p.release_date
	FROM catalog.products p
	JOIN catalog.offers o ON o.product_id = p.id AND o.is_active
	WHERE ($1::text[] IS NULL OR p.platform = ANY($1))
	  AND ($2::text[] IS NULL OR p.region = ANY($2))
	  AND ($3::text[] IS NULL OR p.type = ANY($3))
	  AND ($4::text[] IS NULL OR p.genres && $4) -- && means "have at least one in common"
	  AND ($7::bigint[] IS NULL OR p.id = ANY($7))
	GROUP BY p.id
	HAVING ($5::bigint IS NULL OR min(o.price_cents) >= $5)
	   AND ($6::bigint IS NULL OR min(o.price_cents) <= $6)
)`

func (f Filter) args() []any {
	return []any{f.Platforms, f.Regions, f.Types, f.Genres, f.PriceMinCents, f.PriceMaxCents, f.IDs}
}

// The database doesn't know the order for "relevance" and "popular": $9 is the
// list of IDs in that order. A product that isn't in it has no position (NULL),
// and Postgres puts NULLs last.
//
// A CASE that doesn't match is NULL for every row, so it doesn't affect the
// order. Ending on the unique id keeps equal rows in the same order on every
// page; otherwise a product could show up on two pages, or on none.
const listSQL = filteredSQL + `
SELECT id, slug, title, platform, region, type, cover_url, price, currency, offers
FROM filtered
ORDER BY CASE WHEN $8 IN ('relevance', 'popular') THEN array_position($9::bigint[], id) END ASC,
         CASE WHEN $8 = 'price_asc' THEN price END ASC,
         CASE WHEN $8 = 'price_desc' THEN price END DESC,
         release_date DESC NULLS LAST, id
LIMIT $10 OFFSET $11`

// List returns one page (starting at 1) of the products that match the filter.
// order is only used by SortRelevance and SortPopular: product IDs, first to last.
func List(ctx context.Context, db DB, f Filter, sort string, order []int64, page int) ([]Product, error) {
	return queryProducts(ctx, db, listSQL, append(f.args(), sort, order, PageSize, (page-1)*PageSize)...)
}

// queryProducts runs a query that returns productColumns.
func queryProducts(ctx context.Context, db DB, sql string, args ...any) ([]Product, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	products := []Product{} // not nil, so an empty list is [] in JSON and not null
	for rows.Next() {
		var p Product
		err := rows.Scan(&p.ID, &p.Slug, &p.Title, &p.Platform, &p.Region, &p.Type, &p.CoverURL,
			&p.MinPriceCents, &p.Currency, &p.OffersCount)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read products: %w", err)
	}
	return products, nil
}

const countSQL = filteredSQL + ` SELECT count(*) FROM filtered`

// Count returns how many products match the filter, on all pages together.
func Count(ctx context.Context, db DB, f Filter) (int, error) {
	var n int
	if err := db.QueryRow(ctx, countSQL, f.args()...).Scan(&n); err != nil {
		return 0, fmt.Errorf("count products: %w", err)
	}
	return n, nil
}

const (
	platformFacetSQL = filteredSQL + `
SELECT platform, count(*) FROM filtered GROUP BY platform ORDER BY count(*) DESC, platform`
	regionFacetSQL = filteredSQL + `
SELECT region, count(*) FROM filtered GROUP BY region ORDER BY count(*) DESC, region`
)

// PlatformFacet counts the matching products per platform. It ignores the
// platform filter itself: with Steam ticked, the number next to Xbox should say
// what ticking Xbox would add, not 0.
func PlatformFacet(ctx context.Context, db DB, f Filter) ([]FacetValue, error) {
	f.Platforms = nil // f is a copy, so the caller's filter doesn't change
	return facet(ctx, db, platformFacetSQL, f)
}

// RegionFacet is the same for regions.
func RegionFacet(ctx context.Context, db DB, f Filter) ([]FacetValue, error) {
	f.Regions = nil
	return facet(ctx, db, regionFacetSQL, f)
}

func facet(ctx context.Context, db DB, sql string, f Filter) ([]FacetValue, error) {
	rows, err := db.Query(ctx, sql, f.args()...)
	if err != nil {
		return nil, fmt.Errorf("query facet: %w", err)
	}
	defer rows.Close()

	values := []FacetValue{}
	for rows.Next() {
		var v FacetValue
		if err := rows.Scan(&v.Value, &v.Count); err != nil {
			return nil, fmt.Errorf("scan facet: %w", err)
		}
		values = append(values, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read facet: %w", err)
	}
	return values, nil
}

// unnest turns each genres array into one row per genre. array_agg gives NULL
// for no rows at all, so COALESCE makes that an empty list.
const genresSQL = `
SELECT COALESCE(array_agg(DISTINCT genre ORDER BY genre), '{}')
FROM catalog.products, unnest(genres) AS genre`

// Genres returns every genre in the catalog, A to Z.
func Genres(ctx context.Context, db DB) ([]string, error) {
	var genres []string
	if err := db.QueryRow(ctx, genresSQL).Scan(&genres); err != nil {
		return nil, fmt.Errorf("query genres: %w", err)
	}
	return genres, nil
}
