package svg_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/svg"
)

// TestElementAtIsWhatAPointerFinds has the answers of Chrome 158's elementFromPoint.
func TestElementAtIsWhatAPointerFinds(t *testing.T) {
	const box = `x="10" y="10" width="20" height="20"`
	for _, c := range []struct {
		name, inside string
		at           svg.Point
		want         int
	}{
		{"a rect", `<rect ` + box + `/>`, svg.Point{X: 20, Y: 20}, 1},
		{"beside it", `<rect ` + box + `/>`, svg.Point{X: 31, Y: 20}, 0},
		{"the last on top", `<g><rect ` + box + `/><rect ` + box + ` opacity="0"/></g>`, svg.Point{X: 20, Y: 20}, 3},
		{"clear paint", `<rect fill="transparent" ` + box + `/>`, svg.Point{X: 20, Y: 20}, 1},
		{"no fill", `<rect fill="none" stroke="red" ` + box + `/>`, svg.Point{X: 20, Y: 20}, 0},
		{"no fill, its stroke", `<rect fill="none" stroke="red" ` + box + `/>`, svg.Point{X: 9.7, Y: 20}, 1},
		{"no fill, all events", `<rect fill="none" pointer-events="all" ` + box + `/>`, svg.Point{X: 20, Y: 20}, 1},
		{"no events, from above", `<g pointer-events="none"><rect ` + box + `/></g>`, svg.Point{X: 20, Y: 20}, 0},
		{"hidden", `<rect visibility="hidden" ` + box + `/>`, svg.Point{X: 20, Y: 20}, 0},
		{"outside a path", `<path d="M10 10h20v20z"/>`, svg.Point{X: 12, Y: 28}, 0},
		{"a gap of dashes", `<path stroke="red" stroke-width="8" stroke-dasharray="4 8" d="M10 20h40"/>`,
			svg.Point{X: 17, Y: 20}, 0},
		{
			"a dash of a path said to be shorter",
			`<path stroke="red" stroke-width="8" pathLength="20" stroke-dasharray="4 8" d="M10 20h40"/>`,
			svg.Point{X: 17, Y: 20}, 1,
		},
		{"out of a clip", `<clipPath id="c"><rect width="15" height="99"/></clipPath><rect clip-path="url(#c)" ` + box + `/>`,
			svg.Point{X: 20, Y: 20}, 0},
		{"in a clip", `<clipPath id="c"><rect width="15" height="99"/></clipPath><rect clip-path="url(#c)" ` + box + `/>`,
			svg.Point{X: 12, Y: 20}, 3},
		{"out of a mask", `<mask id="m"><rect width="15" height="99" fill="white"/></mask><rect mask="url(#m)" ` + box + `/>`,
			svg.Point{X: 20, Y: 20}, 3},
		{"a use", `<defs><rect id="r" ` + box + `/></defs><use href="#r" x="40"/>`, svg.Point{X: 60, Y: 20}, 3},
		{"moved", `<g transform="translate(40 0)"><rect ` + box + `/></g>`, svg.Point{X: 60, Y: 20}, 2},
		{"a text, in the room of a letter", `<text x="10" y="40" font-size="30">il</text>`, svg.Point{X: 11, Y: 20}, 1},
		{"a nested svg, bare", `<svg x="10" width="50" height="50"><rect width="5" height="5"/></svg>`,
			svg.Point{X: 40, Y: 40}, 0},
		{"a nested svg, its shape", `<svg x="10" width="50" height="50"><rect width="5" height="5"/></svg>`,
			svg.Point{X: 12, Y: 2}, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			const root = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">`
			p, err := svg.NewPicture([]byte(root + c.inside + `</svg>`))
			require.NoError(t, err)

			got, found := p.ElementAt(c.at, 100, 100)
			assert.Equal(t, c.want, got)
			assert.Equal(t, c.want != 0, found)

			double, _ := p.ElementAt(svg.Point{X: 2 * c.at.X, Y: 2 * c.at.Y}, 200, 200)
			assert.Equal(t, c.want, double, "shown twice as large")
		})
	}
}
