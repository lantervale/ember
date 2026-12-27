package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// longPage is n paragraphs of prose in a block, each wrapping over a few lines at
// 300 points.
func longPage(n int) (*dom.Node, []*dom.Node) {
	var paras []*dom.Node
	page := el(dom.Div, block)
	for i := range n {
		words := fmt.Sprintf("paragraph %d of the page, with enough words to wrap over a few lines", i)
		p := el(dom.P, block, text(words))
		paras = append(paras, p)
		page.Append(p)
	}

	return page, paras
}

func TestAOneParagraphChangeOnALongPagePlacesThatParagraphAndMovesTheRest(t *testing.T) {
	const n = 2000
	page, paras := longPage(n)
	var r Retained
	layKept(&r, page, 300)

	rewritten := "a paragraph rewritten, long enough to wrap over more lines than before, and then some"
	paras[1000].Children()[0].SetText(rewritten)
	lookups := 0
	tr := Layout(page, geom.V2(300, 600), ahemFonts{}, Retain(&r), countLookups(&lookups))

	assert.Less(t, lookups, n/20, "a one-paragraph edit lays that paragraph out, not every one")
	assert.Equal(t, boxes(lay(page, 300)), boxes(tr), "as a fresh layout")
}

func BenchmarkAOneParagraphChangeOnALongPage(b *testing.B) {
	page, paras := longPage(2000)
	var r Retained
	layKept(&r, page, 300)
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		i++
		paras[1000].Children()[0].SetText(fmt.Sprintf("rewritten %d times, a paragraph with words to wrap over lines", i))
		layKept(&r, page, 300)
	}
}
