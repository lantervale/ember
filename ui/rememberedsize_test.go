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

const rememberedSheet = `body {
	margin: 0;
}

.test {
	width: max-content;
	height: max-content;
}

.big {
	width: 100px;
	height: 50px;
}

.small {
	width: 75px;
	height: 25px;
}

.auto-width {
	contain-intrinsic-size: auto 1px 2px;
}

.auto-both {
	contain-intrinsic-size: auto 1px auto 2px;
}

.fixed {
	contain-intrinsic-size: 5px 6px;
}

.contained {
	contain: size;
}

.skipped {
	content-visibility: hidden;
}`

// remembering is a Document holding an element of contain-intrinsic-size
// classes around a box of 100 by 50.
func remembering(classes ...string) (*ui.Document, *ui.Node, *ui.Node) {
	doc := usual.Document(css.CSS(rememberedSheet))
	contents := html.Div(ui.Class("big"))
	target := html.Div(ui.Class(append([]string{"test"}, classes...)...), contents)
	doc.Body().Append(target)

	return doc, target, contents
}

func sizeOf(doc *ui.Document, n *ui.Node) geom.Vec2 {
	doc.Layout(geom.V2(800, 600))
	r, _ := doc.BoxOf(n)

	return geom.V2(r.W, r.H)
}

// An element of contain-intrinsic-size: auto keeps its content box as a
// rendering ends, its contents shown, and content-visibility: hidden then
// sizes it by that size where it is auto, by the length elsewhere. A
// layout a script asks for between renderings keeps nothing. From WPT's
// contain-intrinsic-size/auto-006 and auto-007.
func TestASkippedElementKeepsTheSizeTheLastRenderingShowed(t *testing.T) {
	doc, target, contents := remembering("auto-both", "skipped")
	assert.Equal(t, geom.V2(1, 2), sizeOf(doc, target), "nothing remembered yet")

	target.RemoveClass("skipped")
	assert.Equal(t, geom.V2(100, 50), sizeOf(doc, target))
	ui.Rendered(doc)
	target.AddClass("skipped")
	contents.RemoveClass("big")
	contents.AddClass("small")
	assert.Equal(t, geom.V2(100, 50), sizeOf(doc, target), "the size the rendering showed")

	target.RemoveClass("skipped")
	assert.Equal(t, geom.V2(75, 25), sizeOf(doc, target))
	target.AddClass("skipped")
	assert.Equal(t, geom.V2(100, 50), sizeOf(doc, target), "a layout between renderings keeps nothing")

	doc, target, _ = remembering("auto-width")
	sizeOf(doc, target)
	ui.Rendered(doc)
	target.AddClass("skipped")
	assert.Equal(t, geom.V2(100, 2), sizeOf(doc, target), "the width remembered, the height given")
}

// Size containment alone sizes by the length, the remembered size kept
// for when the contents are skipped. From WPT's auto-004.
func TestSizeContainmentAloneSizesByTheLength(t *testing.T) {
	doc, target, _ := remembering("auto-both")
	sizeOf(doc, target)
	ui.Rendered(doc)

	target.AddClass("contained")

	assert.Equal(t, geom.V2(1, 2), sizeOf(doc, target))
}

// An element that loses auto forgets its size at once, and one taken out
// of the Document forgets it once a rendering ends without it. From WPT's
// auto-006.
func TestARememberedSizeIsForgotten(t *testing.T) {
	doc, target, _ := remembering("auto-both")
	sizeOf(doc, target)
	ui.Rendered(doc)
	target.RemoveClass("auto-both")
	target.AddClass("fixed")
	sizeOf(doc, target)
	target.RemoveClass("fixed")
	target.AddClass("auto-both")
	target.AddClass("skipped")
	assert.Equal(t, geom.V2(1, 2), sizeOf(doc, target), "forgotten once auto went")

	doc, target, _ = remembering("auto-both")
	sizeOf(doc, target)
	ui.Rendered(doc)
	target.AddClass("skipped")
	doc.Body().Remove(target)
	doc.Body().Append(target)
	assert.Equal(t, geom.V2(100, 50), sizeOf(doc, target), "kept, put back before a rendering")

	doc.Body().Remove(target)
	ui.Rendered(doc)
	doc.Body().Append(target)
	assert.Equal(t, geom.V2(1, 2), sizeOf(doc, target), "forgotten, out of the Document as a rendering ended")
}

// An element under display: none is laid out without being rendered: it
// keeps its size though it loses auto there. From WPT's auto-006.
func TestAnElementUnderDisplayNoneKeepsItsRememberedSize(t *testing.T) {
	doc, target, _ := remembering("auto-both")
	sizeOf(doc, target)
	ui.Rendered(doc)
	css.SetStyle(doc.Body(), "display: none")
	target.RemoveClass("auto-both")
	sizeOf(doc, target)
	ui.Rendered(doc)

	css.SetStyle(doc.Body(), "")
	target.AddClass("auto-both")
	target.AddClass("skipped")

	assert.Equal(t, geom.V2(100, 50), sizeOf(doc, target))
}
