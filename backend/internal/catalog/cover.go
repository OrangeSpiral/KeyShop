package catalog

import (
	"errors"
	"fmt"
	"hash/fnv"
	"html"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/platform/httpx"
)

// CoverHandler serves GET /api/covers/{file}, where file is "<slug>.svg": a
// placeholder cover with the product's title on a gradient.
func CoverHandler(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Go's router can't match "{slug}.svg", only a whole path segment.
		slug, isSVG := strings.CutSuffix(r.PathValue("file"), ".svg")
		if !isSVG {
			httpx.NotFound(w, r)
			return
		}

		var title string
		err := db.QueryRow(r.Context(), `SELECT title FROM catalog.products WHERE slug = $1`, slug).Scan(&title)
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "no such product")
			return
		}
		if err != nil {
			writeInternalError(w, r, fmt.Errorf("query cover title: %w", err))
			return
		}

		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "public, max-age=86400") // a day: a title rarely changes
		fmt.Fprint(w, coverSVG(title))
	}
}

// The cover is 300 x 400. At this font size about 14 characters fit on a line.
const (
	lineLength = 14
	lineHeight = 36
)

// coverSVG draws the cover. The colour comes from the title, so a game looks the
// same on every platform and in every region.
func coverSVG(title string) string {
	hash := fnv.New32a()
	hash.Write([]byte(title))
	hue := hash.Sum32() % 360 // an angle on the colour wheel

	var text strings.Builder
	for i, line := range wrap(title, lineLength) {
		// Titles can contain & or <, which would break the SVG if not escaped.
		fmt.Fprintf(&text, `<text x="24" y="%d">%s</text>`, 60+i*lineHeight, html.EscapeString(line))
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 300 400">`+
		`<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1">`+
		`<stop offset="0" stop-color="hsl(%d, 65%%, 38%%)"/><stop offset="1" stop-color="hsl(%d, 70%%, 14%%)"/>`+
		`</linearGradient></defs>`+
		`<rect width="300" height="400" fill="url(#g)"/>`+
		`<g fill="#fff" font-family="Arial, Helvetica, sans-serif" font-size="30" font-weight="700">%s</g>`+
		`</svg>`, hue, (hue+50)%360, text.String())
}

// wrap splits text into lines of at most max characters, breaking at spaces.
// SVG text doesn't wrap by itself. A single longer word gets its own line.
func wrap(text string, max int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		switch {
		case line == "":
			line = word
		case utf8.RuneCountInString(line+" "+word) <= max:
			line += " " + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}
