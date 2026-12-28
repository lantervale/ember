package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
)

func TestAFilteredElementHoldsItsFixedAndAbsoluteDescendants(t *testing.T) {
	p := newScrollingPage(t, "body { filter: grayscale(1); }")
	assert.Equal(t, geom.Rect{X: 320, Y: pageHeight - 30, W: 50, H: 20}, p.doc.BorderBox(p.badge),
		"a fixed box is placed in the filtered body, not the viewport")
	p.key(input.KeyEnd)
	assert.InDelta(t, pageHeight-30-p.scrolled(), p.doc.BorderBox(p.badge).Y, 1e-3, "and scrolls with it")

	q := newTallPage(t, "#lead { filter: blur(1px); margin-left: 7px; } #lead > div { position: absolute; top: 3px; }")
	in := html.Div(css.Style("width: 5px; height: 5px"))
	q.doc.Body().Children()[0].Append(in)
	q.w.RunFrames(2)
	assert.Equal(t, geom.Rect{X: 7, Y: 3, W: 5, H: 5}, dom.BorderBoxOf(in), "an absolute box too, though it is static")
}

func TestAnElementFilteringItsBackdropHoldsItsFixedDescendants(t *testing.T) {
	held := geom.Rect{X: 320, Y: pageHeight - 30, W: 50, H: 20}
	p := newScrollingPage(t, "body { backdrop-filter: invert(1); }")
	assert.Equal(t, held, p.doc.BorderBox(p.badge), "a fixed box is placed in the body, not the viewport")
	m := newScrollingPage(t, "body { mix-blend-mode: multiply; }")
	assert.NotEqual(t, held, dom.BorderBoxOf(m.badge), "a blend mode holds none")
}
