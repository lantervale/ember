package svg_test

import (
	"net/url"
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

// ofSVG is an element of SVG with attributes given by name then value.
func ofSVG(name string, attributes ...string) *ui.Node {
	n := dom.NewElementNS("http://www.w3.org/2000/svg", name)
	for i := 0; i < len(attributes); i += 2 {
		n.SetAttr(attributes[i], attributes[i+1])
	}

	return n
}

func TestAnIconFollowsASymbolOfASheetThatShowsNowhere(t *testing.T) {
	path := ofSVG("path", "d", "M0 0h8v8z")
	symbol := ofSVG("symbol", "id", "bell", "viewBox", "0 0 8 8")
	symbol.Append(path)
	symbols := ofSVG("svg", "class", "symbols")
	symbols.Append(symbol)
	icon := ofSVG("svg", "viewBox", "0 0 8 8", "width", "16")
	icon.Append(ofSVG("use", "href", "#bell"))
	d := usual.Document(css.CSS(".symbols { display: none; }"))
	d.Body().Append(symbols, html.Div(icon))
	size := geom.V2(200, 200)

	d.Layout(size)
	require.Contains(t, drawnFrom(t, icon), "M0 0h8v8z")
	box := d.BorderBox(icon)
	assert.Equal(t, geom.V2(16, 16), geom.V2(box.W, box.H))

	path.SetAttr("d", "M1 1h6v6z")
	d.Layout(size)
	assert.Contains(t, drawnFrom(t, icon), "M1 1h6v6z")
	assert.Equal(t, box, d.BorderBox(icon))
	assert.Empty(t, d.Warnings())
}

// drawnFrom is the address of the picture the svg shows, unescaped.
func drawnFrom(t *testing.T, svg *ui.Node) string {
	t.Helper()
	address, ok := ui.PictureOf(svg)
	require.True(t, ok)
	text, err := url.PathUnescape(address)
	require.NoError(t, err)

	return text
}
