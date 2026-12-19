package catalog

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// The drawings behind the titles of the placeholder covers. Each one is a few
// white and black shapes with some transparency, so it fits any background
// colour. rnd moves the shapes around, so two games with the same drawing still
// look different.
var drawings = []func(rnd *rand.Rand) string{
	drawMountains, drawPlanet, drawSunset, drawRays, drawTarget, drawCity,
}

// between returns a random number from low up to, but not including, high.
func between(rnd *rand.Rand, low, high int) int {
	return low + rnd.IntN(high-low)
}

// drawMountains: a moon above three mountain ridges, the nearest one darkest.
func drawMountains(rnd *rand.Rand) string {
	var svg strings.Builder
	fmt.Fprintf(&svg, `<circle cx="%d" cy="%d" r="%d" fill="#fff" fill-opacity="0.85"/>`,
		between(rnd, 60, 240), between(rnd, 60, 110), between(rnd, 24, 48))
	for ridge := range 3 {
		base := 170 + ridge*55
		fmt.Fprintf(&svg, `<path fill-opacity="0.3" d="M0 400V%d`, base)
		for x := 50; x <= 300; x += 50 {
			fmt.Fprintf(&svg, "L%d %d", x, base+between(rnd, -55, 25))
		}
		svg.WriteString(`V400Z"/>`)
	}
	return svg.String()
}

// drawPlanet: a planet with a ring, between stars.
func drawPlanet(rnd *rand.Rand) string {
	var svg strings.Builder
	for range 40 {
		fmt.Fprintf(&svg, `<circle cx="%d" cy="%d" r="%d" fill="#fff" fill-opacity="0.6"/>`,
			rnd.IntN(300), rnd.IntN(300), between(rnd, 1, 3))
	}
	x, y, r := between(rnd, 90, 210), between(rnd, 100, 150), between(rnd, 50, 75)
	fmt.Fprintf(&svg, `<circle cx="%d" cy="%d" r="%d" fill="#fff" fill-opacity="0.85"/>`, x, y, r)
	fmt.Fprintf(&svg, `<ellipse cx="%d" cy="%d" rx="%d" ry="%d" transform="rotate(%d %d %d)" `+
		`fill="none" stroke="#000" stroke-opacity="0.45" stroke-width="9"/>`,
		x, y, r*17/10, r/3, between(rnd, -35, 35), x, y)
	return svg.String()
}

// drawSunset: a striped sun above a grid that runs to the horizon.
func drawSunset(rnd *rand.Rand) string {
	var svg strings.Builder
	x, r := between(rnd, 100, 200), between(rnd, 65, 90)
	fmt.Fprintf(&svg, `<circle cx="%d" cy="190" r="%d" fill="#fff" fill-opacity="0.85"/>`, x, r)
	for y := 150; y < 200; y += 14 {
		fmt.Fprintf(&svg, `<rect y="%d" width="300" height="5" fill-opacity="0.35"/>`, y)
	}
	svg.WriteString(`<rect y="200" width="300" height="200" fill-opacity="0.65"/><g stroke="#fff" stroke-opacity="0.5">`)
	for end := -600; end <= 900; end += 100 {
		fmt.Fprintf(&svg, `<path d="M%d 200L%d 400"/>`, x+(end-x)/5, end)
	}
	for y, step := 200, 8; y < 400; y, step = y+step, step+7 {
		fmt.Fprintf(&svg, `<path d="M0 %dH300"/>`, y)
	}
	svg.WriteString(`</g>`)
	return svg.String()
}

// drawRays: beams of light from one point.
func drawRays(rnd *rand.Rand) string {
	var svg strings.Builder
	x, y := between(rnd, 60, 240), between(rnd, 90, 170)
	turn := rnd.IntN(30)
	for angle := 0; angle < 360; angle += 30 {
		fmt.Fprintf(&svg, `<path d="M0 0L500 -65V65Z" transform="translate(%d %d) rotate(%d)" `+
			`fill="#fff" fill-opacity="0.18"/>`, x, y, angle+turn)
	}
	fmt.Fprintf(&svg, `<circle cx="%d" cy="%d" r="%d" fill="#fff" fill-opacity="0.9"/>`, x, y, between(rnd, 28, 50))
	return svg.String()
}

// drawTarget: rings with a cross through them.
func drawTarget(rnd *rand.Rand) string {
	var svg strings.Builder
	x, y, gap := between(rnd, 90, 210), between(rnd, 110, 170), between(rnd, 26, 38)
	svg.WriteString(`<g fill="none" stroke="#fff" stroke-opacity="0.75" stroke-width="7">`)
	for ring := 1; ring <= 3; ring++ {
		fmt.Fprintf(&svg, `<circle cx="%d" cy="%d" r="%d"/>`, x, y, ring*gap)
	}
	fmt.Fprintf(&svg, `<path d="M0 %dH300M%d 0V400" stroke-width="3"/></g>`, y, x)
	fmt.Fprintf(&svg, `<circle cx="%d" cy="%d" r="8" fill="#fff"/>`, x, y)
	return svg.String()
}

// drawCity: a row of towers with some windows lit.
func drawCity(rnd *rand.Rand) string {
	var svg strings.Builder
	fmt.Fprintf(&svg, `<circle cx="%d" cy="90" r="%d" fill="#fff" fill-opacity="0.5"/>`,
		between(rnd, 60, 240), between(rnd, 40, 70))
	for x := 0; x < 300; x += 50 {
		top := between(rnd, 70, 210)
		fmt.Fprintf(&svg, `<rect x="%d" y="%d" width="46" height="400" fill-opacity="0.6"/>`, x, top)
		for y := top + 12; y < 300; y += 20 {
			for _, windowX := range []int{x + 8, x + 27} {
				if rnd.IntN(3) == 0 {
					fmt.Fprintf(&svg, `<rect x="%d" y="%d" width="11" height="9" fill="#fff" fill-opacity="0.8"/>`, windowX, y)
				}
			}
		}
	}
	return svg.String()
}

// drawGiftCard: a card with a ribbon and a bow. Only for gift cards.
func drawGiftCard(rnd *rand.Rand) string {
	return fmt.Sprintf(`<g transform="rotate(%d 150 150)">`+
		`<rect x="45" y="85" width="210" height="135" rx="12" fill="#fff" fill-opacity="0.9"/>`+
		`<path d="M100 85V220M45 135H255" stroke="#000" stroke-opacity="0.4" stroke-width="14"/>`+
		`<path d="M100 135C60 60 40 130 100 135C160 130 140 60 100 135" fill="none" stroke="#000" stroke-opacity="0.65" stroke-width="9"/>`+
		`</g>`, between(rnd, -18, 18))
}
