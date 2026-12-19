package catalog

import (
	"errors"
	"fmt"
	"hash/fnv"
	"html"
	"math/rand/v2"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/platform/httpx"
)

// CoverHandler serves GET /api/covers/{file}, where file is "<slug>.svg": a
// placeholder cover with the product's title over a simple drawing.
func CoverHandler(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Go's router can't match "{slug}.svg", only a whole path segment.
		slug, isSVG := strings.CutSuffix(r.PathValue("file"), ".svg")
		if !isSVG {
			httpx.NotFound(w, r)
			return
		}

		var title, productType string
		err := db.QueryRow(r.Context(), `SELECT title, type FROM catalog.products WHERE slug = $1`, slug).
			Scan(&title, &productType)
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
		fmt.Fprint(w, coverSVG(title, productType))
	}
}

// The cover is 300 x 400, with the title at the bottom. The store writes the
// platform's name over the lowest 40, so the title ends above that.
const (
	lineLength  = 12  // characters on a line
	textWidth   = 256 // 300 minus a margin of 22 on both sides
	maxFontSize = 46
	lastLineY   = 338
)

// coverSVG draws the cover. Everything random in it starts from the title, so a
// game looks the same every time, on every platform and in every region.
func coverSVG(title, productType string) string {
	hash := fnv.New32a()
	hash.Write([]byte(title))
	rnd := rand.New(rand.NewPCG(uint64(hash.Sum32()), 0))
	hue := rnd.IntN(360) // an angle on the colour wheel

	draw := drawings[rnd.IntN(len(drawings))]
	if productType == "gift_card" {
		draw = drawGiftCard
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 300 400"><defs>`+
		`<linearGradient id="sky" x1="0" y1="0" x2="0.4" y2="1">`+
		`<stop offset="0" stop-color="hsl(%d, 75%%, 24%%)"/><stop offset="1" stop-color="hsl(%d, 80%%, 52%%)"/>`+
		`</linearGradient>`+
		// Dark at the bottom, so the white title is readable on any colour.
		`<linearGradient id="shade" x1="0" y1="0" x2="0" y2="1">`+
		`<stop offset="0.35" stop-opacity="0"/><stop offset="0.8" stop-opacity="0.8"/>`+
		`</linearGradient></defs>`+
		`<rect width="300" height="400" fill="url(#sky)"/>%s<rect width="300" height="400" fill="url(#shade)"/>%s</svg>`,
		hue, (hue+60)%360, draw(rnd), titleSVG(title))
}

// titleSVG writes the title in capitals, as large as its longest line allows.
func titleSVG(title string) string {
	lines := wrap(strings.ToUpper(title), lineLength)
	longest := 1
	for _, line := range lines {
		longest = max(longest, utf8.RuneCountInString(line))
	}
	// A capital in this font is about 0.8 times as wide as the font size.
	size := min(maxFontSize, textWidth*10/(8*longest))

	var text strings.Builder
	for i, line := range lines {
		y := lastLineY - (len(lines)-1-i)*size
		// Titles can contain & or <, which would break the SVG if not escaped.
		fmt.Fprintf(&text, `<text x="22" y="%d">%s</text>`, y, html.EscapeString(line))
	}
	return fmt.Sprintf(`<g fill="#fff" font-family="'Arial Black', Arial, Helvetica, sans-serif" `+
		`font-size="%d" font-weight="900">%s</g>`, size, text.String())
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
