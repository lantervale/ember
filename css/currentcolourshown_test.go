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

// TestCurrentcolorIsTheColourShownFromTheFirstStyle has a registered colour animate from
// currentcolor under a color that is animated too, on the element or above it. The first style
// has it already, whichever of the two animations is worked out first.
func TestCurrentcolorIsTheColourShownFromTheFirstStyle(t *testing.T) {
	const page = `
		@property --c {
			syntax: "<color>";
			inherits: false;
			initial-value: black;
		}

		@keyframes red {
			to {
				color: rgb(200, 0, 0);
			}
		}

		@keyframes own {
			from {
				--c: currentcolor;
			}

			to {
				--c: rgb(0, 0, 200);
			}
		}

		.above {
			color: black;
			animation: red 10s linear -5s paused;
		}

		.moving {
			animation: own 10s linear -5s paused;
		}
	`
	for range 30 {
		d := usual.Document()
		css.AddSheet(d, page)
		inner := html.Div(ui.Class("moving"))
		d.Body().Append(html.Div(ui.Class("above"), html.Div(inner)))

		tr := css.NewTransitions()
		tr.Compute(d.HTML(), d.Sheets())

		moved, _ := dom.Data(inner).Style.Customs.Get("--c")
		assert.Equal(t, "rgb(50, 0, 100)", moved.Value)
	}
}
