package marketing

import (
	"context"
	"testing"

	"marketplace/internal/platform/testdb"
)

// H7: only banners that are active now, in order of position.
func TestOnlyActiveBanners(t *testing.T) {
	tx := testdb.Begin(t)
	_, err := tx.Exec(context.Background(), `
		TRUNCATE marketing.banners;
		INSERT INTO marketing.banners (position, title, subtitle, image_url, cta_url, active_from, active_to) VALUES
			(1, 'over',       '', '', '', now() - interval '2 days', now() - interval '1 second'),
			(2, 'not yet',    '', '', '', now() + interval '1 hour', NULL),
			(4, 'no end',     '', '', '', now() - interval '1 day',  NULL),
			(3, 'still runs', '', '', '', now() - interval '1 day',  now() + interval '1 hour');`)
	if err != nil {
		t.Fatal(err)
	}
	data, err := HeroBanner{DB: tx}.Fetch(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := data.(heroData).Banners
	if len(got) != 2 || got[0].Title != "still runs" || got[1].Title != "no end" {
		t.Errorf("got %+v, want 'still runs' and 'no end'", got)
	}
}
