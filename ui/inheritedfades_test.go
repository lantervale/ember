package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

const fadeSheet = `
@keyframes fade {
	from {
		opacity: 0;
	}

	to {
		opacity: 1;
	}
}

.fading {
	animation: fade 1s linear;
}

.plain {
	opacity: inherit;
}
`

// An element that inherits what fades above it is shown, and read, with it at each frame,
// and restyled at none; once the fade is over it is as its own style has it.
func TestAnInheritedFadeIsShownAtEachFrameWithNoRestyle(t *testing.T) {
	inner := html.Div(ui.Class("plain"), ui.Text("text"))
	outer := html.Div(ui.Class("plain"), inner)
	parent := html.Div(outer)
	l := liveDocWith(t, []ui.DocumentOption{css.CSS(fadeSheet)}, parent)
	parent.AddClass("fading")
	l.frames(2)
	restyled := ui.Restyled(l.doc)

	seen := map[float32]bool{}
	for range 40 {
		l.frames(1)
		now := dom.Data(parent).Shown.Opacity
		seen[now] = true
		for _, n := range []*ui.Node{outer, inner, dom.FirstChild(inner)} {
			assert.InDelta(t, now, dom.Data(n).Shown.Opacity, 0.0001)
		}
		own, _ := css.ComputedValue(l.doc, parent, "opacity")
		read, _ := css.ComputedValue(l.doc, inner, "opacity")
		assert.Equal(t, own, read)
	}
	assert.Greater(t, len(seen), 35, "it fades")
	assert.Equal(t, restyled, ui.Restyled(l.doc))

	l.frames(30)
	assert.InDelta(t, 1, dom.Data(inner).Shown.Opacity, 0.0001)
	assert.Same(t, dom.Data(inner).Style, dom.Data(inner).Shown, "nothing moves on it any more")
}

// A fade above elements that inherit nothing of it leaves them as they are.
func TestAFadeCarriesNothingToThoseThatDoNotInheritIt(t *testing.T) {
	other := html.Div(css.Style("opacity: 0.5"))
	parent := html.Div(ui.Class("fading"), other, html.Div(ui.Class("plain")))
	l := liveDocWith(t, []ui.DocumentOption{css.CSS(fadeSheet)}, parent)

	l.frames(20)

	assert.Same(t, dom.Data(other).Style, dom.Data(other).Shown)
}
