package css //nolint:testpackage // uses the unexported test helpers (sheet, page) and reads computed styles off dom

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

// A Document's own initial font-family is what the root inherits and
// what initial gives back; without one it is sans-serif.
func TestTheInitialFamilyIsTheDocumentsOwn(t *testing.T) {
	sp := dom.NewElement(dom.Span)
	reset := el(dom.Div, "reset")
	d := with(el(dom.Div, ""), sp, reset)
	root := page(d)
	sheets := []*Sheet{sheet(t, `
* { font: inherit }
#reset { font-family: monospace; }
#reset { font-family: initial; }
`)}
	tr := cascade.NewTransitions()
	tr.SetInitialFamily([]string{"Times"})

	tr.Compute(root, sheets)

	assert.Equal(t, []string{"Times"}, styleOf(root).Font.Family)
	assert.Equal(t, []string{"Times"}, styleOf(sp).Font.Family)
	assert.Equal(t, []string{"Times"}, styleOf(reset).Font.Family)

	plain := page(dom.NewElement(dom.Span))
	cascade.NewTransitions().Compute(plain, sheets)

	assert.Equal(t, []string{"sans-serif"}, styleOf(plain).Font.Family)
}

// getComputedStyle writes the Document's initial family where the
// cascade gives initial, and on a root that inherits it.
func TestGetComputedStyleWritesTheInitialFamily(t *testing.T) {
	reset := el(dom.Div, "reset")
	root := page(reset)
	sheets := []*Sheet{sheet(t, `html { font-family: inherit } #reset { font-family: initial }`)}
	tr := cascade.NewTransitions()
	tr.SetInitialFamily([]string{"Times New Roman"})
	tr.Compute(root, sheets)

	resetFamily, _ := Inspect(tr.Element(reset)).ComputedValue("font-family")
	rootFamily, _ := Inspect(tr.Element(root)).ComputedValue("font-family")

	assert.Equal(t, `"Times New Roman"`, resetFamily)
	assert.Equal(t, `"Times New Roman"`, rootFamily)
}

// The user-agent sheet names no family on html where the Document has
// an initial one, as Chrome's names none: a page naming no family draws
// in it. Without one, html is ember's Go.
func TestTheAgentSheetLeavesTheRootToTheInitialFamily(t *testing.T) {
	for _, browser := range []bool{false, true} {
		root := page()
		tr := cascade.NewTransitions()
		if browser {
			tr.BrowserSheets()
		}
		tr.SetInitialFamily([]string{"Times"})
		tr.Compute(root, nil)

		plain := page()
		cascade.NewTransitions().Compute(plain, nil)

		assert.Equal(t, []string{"Times"}, styleOf(root).Font.Family, "browser %v", browser)
		assert.Equal(t, []string{"Go", "sans-serif"}, styleOf(plain).Font.Family)
	}
}
