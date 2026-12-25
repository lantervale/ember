package css //nolint:testpackage // reads what the declarations keep of their text

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/testpages"
)

// tokens is the page of design tokens, built, with its sheet.
func tokens(tb testing.TB, own bool) (*dom.Node, []*Sheet) {
	tb.Helper()
	root, _ := testpages.Built(tb, testpages.TokenPage(400, own))
	s, warns := Parse("tokens.css", testpages.TokenSheet())
	require.Empty(tb, warns)

	return root, []*Sheet{s}
}

// tokenStyles are a Transitions that has styled root as a Document does.
func tokenStyles(root *dom.Node, sheets []*Sheet) *cascade.Transitions {
	tr := cascade.NewTransitions()
	tr.BrowserSheets()
	tr.ScrollingViewport()
	tr.SetMedia(Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, sheets)
	laidOut(root)

	return tr
}

func TestThePageOfDesignTokensIsOne(t *testing.T) {
	root, sheets := tokens(t, true)
	tokenStyles(root, sheets)

	late, all := 0, 0
	for _, r := range sheets[0].Rules {
		for _, d := range r.Declarations() {
			if strings.HasPrefix(d.Name(), "--") {
				continue
			}
			all++
			if hasVar(sourceOf(&d).value) {
				late++
			}
		}
	}
	assert.Equal(t, all, late, "every declaration that is no token reads one")
	assert.Greater(t, testpages.ElementCount(root), 5000)

	widths := map[float32]bool{}
	root.Walk(func(n *dom.Node) bool {
		if n.HasClass("bar") {
			widths[dom.Data(n).Style.Size.Width.Percent] = true
		}
		return true
	})
	assert.Len(t, widths, 400, "each bar is as wide as its own token says")
}
