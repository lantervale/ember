package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// TestAnAnimationFollowsTheElementsOwnValue changes what an element has of its own of a
// property that its animation moves to it, the keyframe at the end left out. The values are
// those of Chrome 158.
func TestAnAnimationFollowsTheElementsOwnValue(t *testing.T) {
	const page = `
		@property --size {
			syntax: "<length>";
			inherits: false;
			initial-value: 1px;
		}

		@keyframes to-own {
			from {
				PROPERTY: FROM;
			}
		}

		.moving {
			animation: to-own ANIMATION;
		}

		.own {
			PROPERTY: OWN;
		}
	`
	const ended, halfway = "0.01s both", "10s linear -3s paused"

	for _, c := range []struct {
		property, from, own, animation string
		before, after                  string
	}{
		{"font-size", "3px", "30px", ended, "16px", "30px"},
		{"font-size", "3px", "30px", halfway, "6.9px", "11.1px"},
		{"font-weight", "100", "900", ended, "400", "900"},
		{"font-weight", "100", "900", halfway, "190", "340"},
		{"line-height", "3px", "30px", ended, "normal", "30px"},
		{"--size", "3px", "30px", ended, "1px", "30px"},
		{"--size", "3px", "30px", halfway, "2.4px", "11.1px"},
		{"width", "3px", "30px", halfway, "3px", "11.1px"},
	} {
		t.Run(c.property+" "+c.animation, func(t *testing.T) {
			sheet := strings.NewReplacer(
				"PROPERTY", c.property,
				"FROM", c.from,
				"OWN", c.own,
				"ANIMATION", c.animation,
			)
			d := usual.Document(css.CSS(sheet.Replace(page)))
			n := html.Div(ui.Class("moving"))
			d.Body().Append(n)
			win := platform.NewWindow(platform.Size(300, 300))
			win.Add(d)
			app := ember.New().AddEntities(win)

			app.RunFrames(5)
			before, _ := css.ComputedValue(d, n, c.property)
			n.AddClass("own")
			app.RunFrames(2)
			after, _ := css.ComputedValue(d, n, c.property)

			assert.Equal(t, c.before, before)
			assert.Equal(t, c.after, after)
		})
	}
}
