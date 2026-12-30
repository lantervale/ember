package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestATransitionStartedDuringAnotherKeepsItsStart has the width of an element begin to move
// while its opacity already does: it goes from where it stood at an even pace.
func TestATransitionStartedDuringAnotherKeepsItsStart(t *testing.T) {
	d := usual.Document()
	css.AddSheet(d, `
		.changes {
			width: 100px;
			opacity: 1;
			transition: width 10s linear, opacity 10s linear;
		}

		.faint {
			opacity: 0;
		}

		.wide {
			width: 500px;
		}
	`)
	n := html.Div(ui.Class("changes"))
	d.Body().Append(n)
	tr := css.NewTransitions()
	moved := func(seconds float32) float32 {
		tr.Step(seconds)
		tr.Compute(d.HTML(), d.Sheets())

		return dom.Data(n).Shown.Size.Width.Px
	}
	tr.Compute(d.HTML(), d.Sheets())
	n.AddClass("faint")
	tr.Compute(d.HTML(), d.Sheets())
	moved(1)
	n.AddClass("wide")
	tr.Compute(d.HTML(), d.Sheets())

	for _, want := range []float32{140, 180, 220, 260, 300} {
		assert.InDelta(t, want, moved(1), 0.01)
	}
}

// TestAChangeLongAfterAnAnimationIsTakenAwayIsATransition takes the animation away that an
// element has from the document's first style. Its own next change, some frames later, moves.
func TestAChangeLongAfterAnAnimationIsTakenAwayIsATransition(t *testing.T) {
	d := usual.Document()
	css.AddSheet(d, `
		@keyframes away {
			from {
				width: 200px;
			}

			to {
				width: 300px;
			}
		}

		.changes {
			width: 100px;
			transition: width 10s linear;
		}

		.animated {
			animation: away 10s linear;
		}

		.wide {
			width: 500px;
		}
	`)
	n := html.Div(ui.Class("changes", "animated"))
	d.Body().Append(n)
	tr := css.NewTransitions()
	width := func() float32 {
		tr.Compute(d.HTML(), d.Sheets())

		return dom.Data(n).Shown.Size.Width.Px
	}
	assert.InDelta(t, 200, width(), 0.01)

	n.RemoveClass("animated")
	assert.InDelta(t, 100, width(), 0.01)
	for range 3 {
		tr.Step(1) // a frame in which nothing changes asks for no style
	}
	n.AddClass("wide")
	assert.InDelta(t, 100, width(), 0.01)
	tr.Step(1)
	assert.InDelta(t, 140, width(), 0.01)
}
