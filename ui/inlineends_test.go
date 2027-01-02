package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestTheLineAfterALastBreakIsNoPartOfAnInlinesBox(t *testing.T) {
	d := usual.Document(css.CSS(`
		body { margin: 0; font: 16px/18px Go; }
		.placing { position: relative; }
		.tip { position: absolute; inset: 0; }
	`))
	words, tip := html.Span(ui.Text("aaaa")), html.Div(ui.Class("tip"))
	placing := html.Span(ui.Class("placing"), words, html.Br(), tip)
	d.Body().Append(html.Div(placing))

	d.Layout(geom.V2(200, 200))

	line := d.BorderBox(words)
	assert.Positive(t, line.W)
	assert.Equal(t, line, d.BorderBox(placing))
	assert.Equal(t, line, d.BorderBox(tip))
}

func TestAnEmptyPartOfAnInlineDoesNotStretchItsBox(t *testing.T) {
	d := usual.Document(css.CSS(`body { margin: 0; font: 16px/18px Go; }`))
	words := html.Span(ui.Text("aaaa"))
	broken := html.Span(html.Br(), words)
	d.Body().Append(html.Div(broken))

	d.Layout(geom.V2(200, 200))

	second := d.BorderBox(words)
	assert.Positive(t, second.Y)
	assert.Equal(t, second, d.BorderBox(broken), "the part before the break has no width")
}
