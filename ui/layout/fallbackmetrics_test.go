package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

// countingFallback is ahemFonts with fallback faces that draw nothing, counting what it is
// asked.
type countingFallback struct {
	ahemFonts
	asked []string
}

func (f *countingFallback) FallbackMetrics(_ style.Font, text string) (box.Metrics, bool) {
	f.asked = append(f.asked, text)

	return box.Metrics{}, false
}

func TestASCIIWordsAskTheirFallbackOnceAStyle(t *testing.T) {
	normal := func(st *style.Computed) {
		st.Display = style.Block
		st.LineHeight = style.LineHeight{Normal: true}
	}
	root := el(dom.Div, normal,
		el(dom.P, normal, text("the quick brown fox jumps over the lazy dog")),
		el(dom.P, normal, text("and again, the quick brown fox, café included")))
	fonts := &countingFallback{}

	Layout(root, geom.V2(100, 600), fonts)

	// each paragraph's style asked once, then the word that is not ASCII alone, at each of
	// the three passes over its lines (measured, placed, written)
	assert.Equal(t, []string{asciiPrintables, asciiPrintables, "café", "café", "café"}, fonts.asked)
}
