// Package marketing owns the homepage's banners (the "marketing" schema).
package marketing

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// DB is what marketing needs from the database.
type DB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Banner is one large picture with a text that links somewhere.
type Banner struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	ImageURL string `json:"imageUrl"`
	CtaURL   string `json:"ctaUrl"`
}

// HeroBanner fills the "hero_banner" block.
type HeroBanner struct{ DB DB }

type heroData struct {
	Banners []Banner `json:"banners"`
}

const activeBannersSQL = `
SELECT id, title, subtitle, image_url, cta_url
FROM marketing.banners
WHERE active_from <= now() AND (active_to IS NULL OR active_to > now())
ORDER BY position, id`

// Fetch returns the banners that are active right now. It has no settings.
func (h HeroBanner) Fetch(ctx context.Context, _ json.RawMessage) (any, error) {
	rows, err := h.DB.Query(ctx, activeBannersSQL)
	if err != nil {
		return nil, fmt.Errorf("query banners: %w", err)
	}
	banners, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Banner])
	if err != nil {
		return nil, fmt.Errorf("read banners: %w", err)
	}
	return heroData{Banners: banners}, nil
}
