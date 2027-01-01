package svg_test

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/svg"
)

// TestAPartOfAPictureIsAsInTheWhole draws pictures whole, and in parts of nine: the same pixels.
func TestAPartOfAPictureIsAsInTheWhole(t *testing.T) {
	const w, h, scale = 300, 240, 2
	for name, inside := range map[string]string{
		"shapes": `<circle cx="50" cy="40" r="30" fill="teal" stroke="red" stroke-width="7" stroke-dasharray="9 4"/>` +
			`<path d="M5 5C90 5 5 75 95 75" fill="none" stroke="navy" stroke-width="3"/>`,
		"a gradient and opacity": `<linearGradient id="g"><stop stop-color="red"/><stop offset="1" stop-color="blue"/>` +
			`</linearGradient><g opacity=".5"><rect width="90" height="70" fill="url(#g)"/>` +
			`<rect x="40" width="50" height="80"/></g>`,
		"a stroke that does not scale": `<path d="M10 10L90 70" stroke="red" stroke-width="5" ` +
			`vector-effect="non-scaling-stroke"/>`,
		"a clip and a mask": `<clipPath id="c"><circle cx="50" cy="40" r="35"/></clipPath>` +
			`<mask id="m"><rect width="60" height="80" fill="white"/></mask>` +
			`<g clip-path="url(#c)"><rect mask="url(#m)" width="100" height="80" fill="green"/></g>`,
		"a blur": `<filter id="f"><feGaussianBlur stdDeviation="4"/></filter>` +
			`<rect filter="url(#f)" x="20" y="20" width="60" height="40" fill="purple"/>`,
		"a pattern": `<pattern id="p" width="9" height="7" patternUnits="userSpaceOnUse">` +
			`<circle cx="4" cy="3" r="3"/></pattern>` +
			`<rect width="100" height="80" fill="url(#p)"/>`,
		"a text": `<text x="8" y="50" font-size="30">Shapes</text>`,
	} {
		t.Run(name, func(t *testing.T) {
			p, err := svg.NewPicture([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 80">` + inside + `</svg>`))
			require.NoError(t, err)
			whole, err := p.RasteriseScaled(w, h, scale)
			require.NoError(t, err)

			for _, x := range []int{0, 100, 200} {
				for _, y := range []int{0, 80, 160} {
					part := image.NewRGBA(image.Rect(0, 0, w/3, h/3))
					p.DrawScaled(part, image.Rect(-x, -y, w-x, h-y), scale)

					apart := 0
					for py := range h / 3 {
						for px := range w / 3 {
							a, b := part.RGBAAt(px, py), whole.RGBAAt(x+px, y+py)
							for _, d := range [4]int{int(a.R) - int(b.R), int(a.G) - int(b.G), int(a.B) - int(b.B), int(a.A) - int(b.A)} {
								apart = max(apart, d, -d)
							}
						}
					}
					assert.LessOrEqual(t, apart, 1, "the part from %d, %d", x, y)
				}
			}
		})
	}
}

func TestAPartOfAPictureFarLargerThanAnyImage(t *testing.T) {
	const file = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">` +
		`<rect x="5" y="5" width="5" height="5" fill="red"/></svg>`
	p, err := svg.NewPicture([]byte(file))
	require.NoError(t, err)

	const side = 200_000
	part := image.NewRGBA(image.Rect(0, 0, 20, 20))
	p.DrawScaled(part, image.Rect(-side/2+10, -side/2+10, side/2+10, side/2+10), 1)

	assert.Zero(t, part.RGBAAt(5, 15).A, "before the middle")
	assert.Equal(t, uint8(255), part.RGBAAt(15, 15).R, "past it")
}
