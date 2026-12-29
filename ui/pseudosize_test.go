package ui_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// getComputedStyle(el, "::before").width is the used width of the pseudo-element's box,
// as an element's is: its content box, its border box under box-sizing: border-box. An
// inline pseudo-element keeps its computed value, auto.
func TestAPseudoElementsWidthAndHeightAreThoseLayoutUsed(t *testing.T) {
	d := usual.Document(css.CSS(`
body { margin: 0; font: 20px/1 monospace; }
.sized::before {
	content: ""; display: inline-block; box-sizing: content-box;
	width: 40px; height: 10px; padding: 5px; border: 2px solid;
}
.bordered::before {
	content: ""; display: block; box-sizing: border-box;
	width: 40px; height: 10px; padding: 5px; border: 2px solid;
}
.text::after { content: "ab"; display: inline-block; }
.inline::before { content: "ab"; }
`))
	sized := html.P(ui.Class("sized"))
	bordered := html.P(ui.Class("bordered"))
	text := html.P(ui.Class("text"))
	inline := html.P(ui.Class("inline"))
	ref := html.Div(css.Style("width: max-content"), ui.Text("ab"))
	d.Body().Append(sized, bordered, text, inline, ref)

	d.Layout(geom.V2(300, 300))

	width, _ := css.ComputedPseudoValue(d, sized, "before", "width")
	height, _ := css.ComputedPseudoValue(d, sized, "before", "height")
	assert.Equal(t, "40px", width, "the content box, as written")
	assert.Equal(t, "10px", height)
	width, _ = css.ComputedPseudoValue(d, bordered, "before", "width")
	height, _ = css.ComputedPseudoValue(d, bordered, "before", "height")
	assert.Equal(t, "40px", width, "the border box, which box-sizing sizes")
	assert.Equal(t, "14px", height, "the border box, as wide as its padding and borders where the height is less")
	width, _ = css.ComputedPseudoValue(d, text, "after", "width")
	assert.Equal(t, usedPx(d.BorderBox(ref).W), width, "an inline-block's content: its text's width")
	width, _ = css.ComputedPseudoValue(d, inline, "before", "width")
	assert.Equal(t, "auto", width, "an inline box keeps the computed value")
	assert.Empty(t, d.Warnings())
}

// usedPx is w as getComputedStyle writes a used length.
func usedPx(w float32) string {
	rounded := math.Round(float64(w)*1000) / 1000

	return strconv.FormatFloat(rounded, 'f', -1, 64) + "px"
}
