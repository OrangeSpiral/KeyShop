package catalog

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/platform/httpx"
)

// maxSuggestions is how many rows the header's search dropdown shows.
const maxSuggestions = 6

// platformWords are the words that say which platform a key is for. In a search
// they become the platform filter. "ea" is not here, because it is part of
// titles: "EA Sports FC 26" is also sold for Xbox.
var platformWords = map[string]string{
	"steam":       "steam",
	"xbox":        "xbox",
	"psn":         "psn",
	"ps4":         "psn",
	"ps5":         "psn",
	"playstation": "psn",
	"nintendo":    "nintendo",
	"switch":      "nintendo",
	"ubisoft":     "ubisoft",
	"uplay":       "ubisoft",
}

// extraWords describe the key and not the game. They are left out of a search
// that names a platform, or that finds nothing with them.
var extraWords = []string{"key", "keys", "code", "codes", "cheap", "cheapest", "buy", "price", "pc", "global"}

// Found is what a search found, and how its text was understood.
type Found struct {
	IDs       []int64  // the matching products, best first; empty, not nil, if there are none
	Text      string   // the text that was searched for, without the words that were left out
	Platforms []string // the platforms named in the text; nil if there were none
	Similar   bool     // nothing matched well, so these only look like the text
}

// Search finds products by a text that may also name a platform: "hades steam
// key". IDs are the matches on every platform. The caller filters on Platforms.
func Search(ctx context.Context, db DB, text string) (Found, error) {
	var found Found
	var err error
	found.Text, found.Platforms = splitPlatforms(text)
	if found.IDs, err = findIDs(ctx, db, found.Text); err != nil || len(found.IDs) > 0 {
		return found, err
	}

	text = found.Text
	if shorter := withoutExtraWords(text); shorter != "" && shorter != text {
		text = shorter
		if found.IDs, err = findIDs(ctx, db, text); err != nil || len(found.IDs) > 0 {
			found.Text = text
			return found, err
		}
	}

	// Still nothing: maybe it has a bigger typo.
	if found.IDs, err = queryIDs(ctx, db, typoSQL, text, typoLimit); len(found.IDs) > 0 {
		found.Text, found.Similar = text, true
	}
	return found, err
}

// splitPlatforms takes the platform words out of a search, and the extra words
// with them: "Hades Steam key" → "Hades" and steam.
//
// If no title is left ("steam", "steam key", "playstation 5"), it returns the
// text as it was, and no platforms.
func splitPlatforms(text string) (rest string, platforms []string) {
	var title []string
	hasTitle := false // a lone letter or digit isn't one, see "playstation 5"
	for _, word := range strings.Fields(text) {
		if platform, ok := platformWords[strings.ToLower(word)]; ok {
			if !slices.Contains(platforms, platform) {
				platforms = append(platforms, platform)
			}
		} else if !isExtraWord(word) {
			title = append(title, word)
			hasTitle = hasTitle || utf8.RuneCountInString(word) > 1
		}
	}
	if !hasTitle || platforms == nil {
		return text, nil
	}
	return strings.Join(title, " "), platforms
}

func withoutExtraWords(text string) string {
	return strings.Join(slices.DeleteFunc(strings.Fields(text), isExtraWord), " ")
}

func isExtraWord(word string) bool {
	return slices.Contains(extraWords, strings.ToLower(word))
}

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

// typoLimit is how much of a title has to look like the search text if the normal
// limit of 0.6 finds nothing. One typo in a short word changes many of its trigrams:
// "mincraft" scores 0.58 and "hadse" 0.5. Much lower, and it finds unrelated games.
const typoLimit = 0.5

// typoSQL is the second try, for bigger typos. It only runs when searchSQL found
// nothing, so good matches never get worse ones next to them.
const typoSQL = `
WITH q AS (
	SELECT catalog.search_text($1) AS text
)
SELECT p.id
FROM q JOIN catalog.products p ON word_similarity(q.text, p.search_title) >= $2
ORDER BY word_similarity(q.text, p.search_title) DESC, similarity(q.text, p.search_title) DESC, p.id`

// findIDs returns the IDs of the products that match the text, best match first.
func findIDs(ctx context.Context, db DB, text string) ([]int64, error) {
	return queryIDs(ctx, db, searchSQL, text)
}

// queryIDs runs one of the searches above. The list is empty, not nil, if nothing
// matches: see Filter.IDs.
func queryIDs(ctx context.Context, db DB, sql string, args ...any) ([]int64, error) {
	rows, err := db.Query(ctx, sql, args...)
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
	WHERE p.id = ANY($1) AND ($3::text[] IS NULL OR p.platform = ANY($3))
	GROUP BY p.id
	ORDER BY p.title, p.region = 'global' DESC, price, p.id
)
SELECT * FROM one_per_title
ORDER BY array_position($1, id)
LIMIT $2`

// Suggest returns the best matches for the header's search dropdown.
func Suggest(ctx context.Context, db DB, text string) ([]Product, error) {
	found, err := Search(ctx, db, text)
	if err != nil {
		return nil, err
	}
	return queryProducts(ctx, db, suggestSQL, found.IDs, maxSuggestions, found.Platforms)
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
