package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// Keyframes in a unit of the container follow it when it is resized, as the same length
// outside them does.
func TestKeyframesInContainerUnitsFollowTheirContainer(t *testing.T) {
	for _, unit := range []string{"cqw", "cqh", "cqi", "cqb", "cqmin", "cqmax"} {
		for name, keyframe := range map[string]string{
			"its width":             "width: 10%s",
			"a custom property":     "--size: 10%s; width: var(--size)",
			"a registered property": "--length: 10%s; width: var(--length)",
			"a sum":                 "width: calc(10%s + 0px)",
		} {
			t.Run(unit+", "+name, func(t *testing.T) {
				doc := usual.Document(css.CSS(fmt.Sprintf(`
@property --length {
	syntax: "<length>";
	inherits: false;
	initial-value: 0px;
}

@keyframes sized {
	from, to {
		%s;
	}
}

.container {
	container-type: size;
}

.plain {
	width: 10%s;
}

.moving,
.pseudo::before {
	animation: sized 10s linear;
}

.pseudo {
	display: flex;
}

.pseudo::before {
	content: "";
}
`, fmt.Sprintf(keyframe, unit), unit)))
				plain, moving := html.Div(ui.Class("plain")), html.Div(ui.Class("moving"))
				pseudo := html.Div(ui.Class("pseudo"))
				container := html.Div(ui.Class("container"), plain, moving, pseudo)
				doc.Body().Append(container)

				for _, size := range []string{"400px; height: 300px", "600px; height: 200px", "200px; height: 700px"} {
					container.SetAttr("style", "width: "+size)
					doc.Layout(geom.V2(1000, 800))

					before, _ := css.ComputedPseudoValue(doc, pseudo, "before", "width")
					assert.InDelta(t, doc.BorderBox(plain).W, doc.BorderBox(moving).W, 0.01, size)
					assert.Equal(t, fmt.Sprintf("%vpx", doc.BorderBox(plain).W), before, "::before, %s", size)
				}
			})
		}
	}
}

// The container of a keyframe's units may come, go, or be resized by an animation of
// its own.
func TestKeyframesInContainerUnitsFollowAnotherContainer(t *testing.T) {
	const sheet = `
@keyframes sized {
	from,
	to {
		width: 10cqw;
	}
}

@keyframes grows {
	from {
		width: 200px;
	}

	to {
		width: 1200px;
	}
}

.outer {
	container-type: inline-size;
	width: 500px;
}

.inner {
	width: 300px;
}

.held {
	container-type: inline-size;
}

.growing {
	animation: grows 1s linear;
}

.plain {
	width: 10cqw;
}

.moving {
	animation: sized 10s linear infinite;
}
`
	plain, moving := html.Div(ui.Class("plain")), html.Div(ui.Class("moving"))
	inner := html.Div(ui.Class("inner"), plain, moving)
	outer := html.Div(ui.Class("outer"), inner)
	l := liveDocWith(t, []ui.DocumentOption{css.CSS(sheet)}, outer)
	alike := func(want float32, when string) {
		t.Helper()
		if want > 0 {
			assert.InDelta(t, want, l.doc.BorderBox(plain).W, 0.01, when)
		}
		assert.InDelta(t, l.doc.BorderBox(plain).W, l.doc.BorderBox(moving).W, 0.01, when)
	}

	l.frames(1)
	alike(50, "the outer container's")

	inner.AddClass("held")
	l.frames(1)
	alike(30, "a nearer container")

	inner.AddClass("growing")
	widths := map[float32]bool{}
	for frame := range 30 {
		l.frames(1)
		alike(0, fmt.Sprintf("a container that grows, frame %d", frame))
		widths[l.doc.BorderBox(moving).W] = true
	}
	assert.Greater(t, len(widths), 20, "the container's animation resizes it at each frame")

	inner.RemoveClass("growing")
	inner.RemoveClass("held")
	l.frames(1)
	alike(50, "the outer container's again")

	outer.RemoveClass("outer")
	l.frames(1)
	alike(0, "no container, so the window's")
}
