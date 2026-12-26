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

// writtenByChrome is what Chrome writes where it says a text in fewer words.
func writtenByChrome() map[string]string {
	return map[string]string{
		"position-area: bottom span-right": "span-right bottom",
		"position-area: bottom span-all":   "bottom",
		"position-area: center center":     "center",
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

	for text := range refusedGradients() {
		name, value := nameAndValue(t, text)
		ofOneStop := strings.HasSuffix(value, "linear-gradient(rgb(255, 0, 0))")
		assert.Equal(t, ofOneStop, session.Takes(name, value), text)
	}

	for first, a := range areaWords() {
		for second, b := range areaWords() {
			value := first + " " + second
			assert.Equal(t, a.PairsWith(b), session.Takes("position-area", value), value)
		}
	}
}
