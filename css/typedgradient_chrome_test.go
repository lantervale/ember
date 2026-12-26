//go:build chrome

package css_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui/style"
)

// writtenByChrome is what Chrome writes where it says a text in fewer words: a
// gradient's default direction, centre and colour space left out.
func writtenByChrome() map[string]string {
	colours := "rgb(255, 0, 0), rgb(0, 0, 255))"

	return map[string]string{
		"position-area: bottom span-right":                      "span-right bottom",
		"position-area: bottom span-all":                        "bottom",
		"position-area: center center":                          "center",
		"background-image: linear-gradient(180deg, " + colours:  "linear-gradient(" + colours,
		"background-image: linear-gradient(in srgb, " + colours: "linear-gradient(" + colours,
		"background-image: conic-gradient(from 45deg at 50% 50% in oklab, " + colours: "conic-gradient(" +
			"from 45deg in oklab, " + colours,
	}
}

// Chrome takes each gradient, turn and area written in Go, writes it back the same,
// and takes none of those a sheet drops but a gradient of one stop, which ember reads
// in no text either.
func TestChromeTakesTheGradientsTurnsAndAreasWrittenInGo(t *testing.T) {
	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	taken := map[string]style.Declaration{}
	maps.Copy(taken, gradientDeclarations())
	maps.Copy(taken, shapedGradientDeclarations())
	maps.Copy(taken, transformDeclarations())
	maps.Copy(taken, areaDeclarations())
	shorter := writtenByChrome()
	for text := range taken {
		name, value := nameAndValue(t, text)
		want, differs := shorter[text]
		if !differs {
			want = value
		}
		assert.Equal(t, want, session.Written(name, value), text)
	}

	refused := map[string]style.Declaration{}
	maps.Copy(refused, refusedGradients())
	maps.Copy(refused, refusedShapedGradients())
	for text := range refused {
		name, value := nameAndValue(t, text)
		ofOneStop := strings.HasSuffix(value, "-gradient(rgb(255, 0, 0))")
		assert.Equal(t, ofOneStop, session.Takes(name, value), text)
	}

	for first, a := range areaWords() {
		for second, b := range areaWords() {
			value := first + " " + second
			assert.Equal(t, a.PairsWith(b), session.Takes("position-area", value), value)
		}
	}
}
