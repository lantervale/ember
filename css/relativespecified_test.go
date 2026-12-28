package css //nolint:testpackage // tests the unexported serialisation of a specified value

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A relative colour's specified value is written as Chrome writes it: the
// function's modern name, its origin as specified, its channels as given
// with their math simplified, the channels' names kept.
func TestARelativeColourIsSpecifiedAsWritten(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"rgba(from rebeccapurple r g b)", "rgb(from rebeccapurple r g b)"},
		{"rgb(from rgb(20%, 40%, 60%, 80%) r g b / alpha)", "rgb(from rgba(51, 102, 153, 0.8) r g b / alpha)"},
		{"rgb(from rebeccapurple b calc(r * .5) 10)", "rgb(from rebeccapurple b calc(0.5 * r) 10)"},
		{"rgb(from rebeccapurple r calc(b * .5 - g * .5) 10)",
			"rgb(from rebeccapurple r calc((0.5 * b) - (0.5 * g)) 10)"},
		{"rgb(from rgb(none none none) r g b)", "rgb(from color(srgb none none none) r g b)"},
		{"rgb(from rebeccapurple r g b / .25)", "rgb(from rebeccapurple r g b / 0.25)"},
		{"rgb(from rgb(from rebeccapurple r g b) r g b)", "rgb(from rgb(from rebeccapurple r g b) r g b)"},
		{"hsla(from hsl(120deg 20% 50% / none) h s l / alpha)", "hsl(from hsl(120 20% 50% / none) h s l / alpha)"},
		{"hsl(from rebeccapurple 0deg 0% 0%)", "hsl(from rebeccapurple 0deg 0% 0%)"},
		{"hwb(from hwb(120deg 20% 50% / .5) h w none / alpha)", "hwb(from rgba(51, 128, 51, 0.5) h w none / alpha)"},
		{"lab(from lab(-200 -300 -400 / -500%) l a b / alpha)", "lab(from lab(0 -300 -400 / 0) l a b / alpha)"},
		{"lab(from lab(50 -30 40) l calc(a / 3) calc(b / 2))", "lab(from lab(50 -30 40) l calc(0.333333 * a) calc(0.5 * b))"},
		{"color(from color(srgb 0.7 0.5 0.3) SRGB R G B)", "color(from color(srgb 0.7 0.5 0.3) srgb r g b)"},
		{"rgb(from currentcolor r g b / 1)", "rgb(from currentcolor r g b / 1)"},
	} {
		assert.Equal(t, c.want, specified("color", componentsOf(c.src)), c.src)
	}
}
