package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const clonedEdges = "border: 3px solid; padding: 2px 10px; margin: 0 7px; box-decoration-break: "

// brokenSpan is the parts a span of that text takes, cut by a br after each word, and its Document.
func brokenSpan(t *testing.T, decoration string, words ...string) []geom.Rect {
	t.Helper()
	content := []ui.Arg{css.Style(clonedEdges + decoration)}
	for i, word := range words {
		if i > 0 {
			content = append(content, html.Br())
		}
		content = append(content, ui.Text(word))
	}
	span := html.Span(content...)
	d := usual.Document(css.CSS("body { margin: 0 }"))
	d.Body().Append(html.Div(span))
	d.Layout(geom.V2(400, 300))

	parts := d.BoxRects(span)
	require.Len(t, parts, len(words))

	return parts
}

func TestAClonedInlineHasItsEdgesOnEachLine(t *testing.T) {
	sliced := brokenSpan(t, "slice", "same", "same", "same")
	cloned := brokenSpan(t, "clone", "same", "same", "same")

	const side = 3 + 10
	for i, part := range cloned {
		assert.InDelta(t, 7, part.X, 0.1, "line %d starts after its own margin", i)
		assert.InDelta(t, cloned[0].W, part.W, 0.1, "line %d is as wide as the first", i)
		assert.InDelta(t, sliced[i].Y, part.Y, 0.1)
		assert.InDelta(t, sliced[i].H, part.H, 0.1)
	}
	assert.InDelta(t, sliced[0].W+side, cloned[0].W, 0.1, "the first has an end")
	assert.InDelta(t, sliced[1].W+2*side, cloned[1].W, 0.1, "the second has both")
	assert.InDelta(t, sliced[2].W+side, cloned[2].W, 0.1, "the last has a start")
}

func TestAnEmptyLineOfAClonedInlineHasItsEdges(t *testing.T) {
	parts := brokenSpan(t, "clone", "one", "", "three")

	assert.InDelta(t, 2*(3+10), parts[1].W, 0.1)
}

func TestAClonedInlineInAnotherStandsInside(t *testing.T) {
	inner := html.Span(css.Style(clonedEdges+"clone"), ui.Text("one"), html.Br(), ui.Text("two"))
	outer := html.Span(css.Style(clonedEdges+"clone"), ui.Text("a"), inner, ui.Text("b"))
	d := usual.Document(css.CSS("body { margin: 0 }"))
	d.Body().Append(html.Div(outer))
	d.Layout(geom.V2(400, 300))

	around, within := d.BoxRects(outer), d.BoxRects(inner)
	require.Len(t, around, 2)
	require.Len(t, within, 2)

	const side, margin = 3 + 10, 7
	first, second := 0, 1
	assert.InDelta(t, around[first].X+around[first].W, within[first].X+within[first].W+margin+side, 0.1,
		"the inner one ends inside the outer one")
	assert.InDelta(t, around[second].X+side+margin, within[second].X, 0.1,
		"and starts inside it on the next line")
}

func TestABoxFitsTheEdgesOfAClonedInline(t *testing.T) {
	width := func(decoration, size string) float32 {
		span := html.Span(css.Style(clonedEdges+decoration), ui.Text("same same"))
		box := html.Div(css.Style("width: "+size), span)
		d := usual.Document()
		d.Body().Append(box)
		d.Layout(geom.V2(400, 300))

		return d.BorderBox(box).W
	}

	const side = 3 + 10 + 7
	assert.InDelta(t, width("slice", "min-content")+side, width("clone", "min-content"), 0.1)
	assert.InDelta(t, width("slice", "max-content"), width("clone", "max-content"), 0.1, "on one line it is the same")
}

func TestADocumentLaysOutAgainWhenAnInlineIsCloned(t *testing.T) {
	span := html.Span(css.Style(clonedEdges+"slice"), ui.Text("one"), html.Br(), ui.Text("two"))
	d := usual.Document()
	d.Body().Append(span)
	d.Layout(geom.V2(400, 300))
	before := d.BoxRects(span)[1].W

	span.SetAttr("style", clonedEdges+"clone")
	d.Layout(geom.V2(400, 300))

	assert.InDelta(t, before+3+10, d.BoxRects(span)[1].W, 0.1)
}
