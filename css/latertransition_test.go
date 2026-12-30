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
