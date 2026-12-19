package catalog

import (
	"encoding/xml"
	"errors"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestWrap(t *testing.T) {
	tests := []struct {
		text string
		want []string
	}{
		{"", nil},
		{"Hades", []string{"Hades"}},
		{"The Witcher 3: Wild Hunt", []string{"The Witcher 3:", "Wild Hunt"}}, // first line is exactly 14
		{"Pokémon Violet", []string{"Pokémon Violet"}},                        // 14 characters, 15 bytes
		{"A Supercalifragilistic Game", []string{"A", "Supercalifragilistic", "Game"}},
	}
	for _, tt := range tests {
		if got := wrap(tt.text, 14); !slices.Equal(got, tt.want) {
			t.Errorf("wrap(%q) = %q, want %q", tt.text, got, tt.want)
		}
	}
}

func TestCoverSVGIsValidXML(t *testing.T) {
	checkXML(t, coverSVG(`Cats & Dogs <script>"hi"</script>`, "game"))
	checkXML(t, coverSVG("", "gift_card"))
}

// A game only shows one of the drawings, so this checks all of them.
func TestDrawingsAreValidXML(t *testing.T) {
	for _, draw := range append(drawings, drawGiftCard) {
		checkXML(t, "<svg>"+draw(rand.New(rand.NewPCG(1, 0)))+"</svg>")
	}
}

// Reading the whole SVG as XML fails if a title wasn't escaped.
func checkXML(t *testing.T, svg string) {
	t.Helper()
	decoder := xml.NewDecoder(strings.NewReader(svg))
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Fatalf("invalid SVG: %v\n%s", err, svg)
		}
		if el, ok := token.(xml.StartElement); ok && el.Name.Local == "script" {
			t.Fatal("the title was not escaped")
		}
	}
}

func TestCoverHandler(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("GET /api/covers/{file}", CoverHandler(withFixture(t)))

	tests := []struct {
		path       string
		wantStatus int
		wantType   string
		wantBody   string
	}{
		{"/api/covers/witcher-steam.svg", 200, "image/svg+xml", ">WITCHER</text>"},
		{"/api/covers/nope.svg", 404, "application/json; charset=utf-8", `"not_found"`},
		{"/api/covers/witcher-steam.png", 404, "application/json; charset=utf-8", `"not_found"`},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest("GET", tt.path, nil))
			if rec.Code != tt.wantStatus || rec.Header().Get("Content-Type") != tt.wantType {
				t.Errorf("got %d %s", rec.Code, rec.Header().Get("Content-Type"))
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body %q does not contain %q", rec.Body, tt.wantBody)
			}
		})
	}
}

// The same game has the same cover on every platform.
func TestCoverIsTheSameForEveryListing(t *testing.T) {
	handler := CoverHandler(withFixture(t))
	cover := func(file string) string {
		req := httptest.NewRequest("GET", "/api/covers/"+file, nil)
		req.SetPathValue("file", file)
		rec := httptest.NewRecorder()
		handler(rec, req)
		return rec.Body.String()
	}
	if cover("witcher-steam.svg") != cover("witcher-xbox.svg") {
		t.Error("the Steam and Xbox listings have different covers")
	}
}
