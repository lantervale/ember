package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const (
	htmlSpace = "http://www.w3.org/1999/xhtml"
	svgSpace  = "http://www.w3.org/2000/svg"
)

// What each says is what HTML has of a name, as Chrome 159 answers.
func TestAnElementOfAPagesOwnNameIsDefinedOnceItIsBuilt(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		node *ui.Node
		want bool
	}{
		"a tag of HTML":              {dom.NewElement("p"), true},
		"a name unknown to HTML":     {dom.NewElement("menuitem"), true},
		"a name of the page's own":   {dom.NewElement("x-menu"), false},
		"one in capitals":            {dom.NewElementNS(htmlSpace, "x-Menu"), true},
		"one that begins with a one": {dom.NewElementNS(htmlSpace, "1-menu"), true},
		"a name SVG has":             {dom.NewElement("font-face"), true},
		"one in an svg":              {dom.NewElementNS(svgSpace, "x-menu"), true},
	} {
		selectors, err := css.ParseSelectors(":defined")
		require.NoError(t, err)
		defined := func() bool { return selectors[0].Matches(c.node) }

		assert.Equal(t, c.want, defined(), name)
		dom.MarkDefined(c.node)
		assert.True(t, defined(), "%s, built", name)
	}
}

func TestWhatASheetSaysOfDefinedFollowsAsAnElementIsBuilt(t *testing.T) {
	t.Parallel()
	menu, child, after := dom.NewElement("x-menu"), html.Div(), html.Div()
	menu.Append(child)
	doc := usual.Document(css.CSS(`
		x-menu {
			display: block;
		}

		x-menu:not(:defined) {
			width: 1px;
		}

		x-menu:defined {
			width: 2px;
		}

		x-menu:defined div {
			width: 3px;
		}

		x-menu:defined + div {
			width: 4px;
		}

		body:has(:not(:defined)) {
			width: 5px;
		}
	`))
	doc.Body().Append(menu, after)
	widths := func() []string {
		doc.Layout(geom.V2(200, 200))
		var said []string
		for _, n := range []*ui.Node{menu, child, after, doc.Body()} {
			width, ok := css.ComputedValue(doc, n, "width")
			require.True(t, ok)
			said = append(said, width)
		}

		return said
	}

	before := widths()
	assert.Equal(t, "1px", before[0])
	assert.NotContains(t, before[1:3], "3px")
	assert.NotContains(t, before[1:3], "4px")
	assert.Equal(t, "5px", before[3])

	dom.MarkDefined(menu)

	built := widths()
	assert.Equal(t, []string{"2px", "3px", "4px"}, built[:3])
	assert.NotEqual(t, "5px", built[3])
}
