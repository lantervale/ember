//go:build chrome

package css_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestCurrentcolorFollowsAColourAboveAndATransitionAsInChrome has a registered colour that is
// currentcolor at one end move under a color that is animated on the parent, or that
// transitions, by an animation of its own or a transition.
func TestCurrentcolorFollowsAColourAboveAndATransitionAsInChrome(t *testing.T) {
	const page = `
		@property --c { syntax: "<color>"; inherits: false; initial-value: black; }
		@keyframes red { to { color: rgb(200, 0, 0); } }
		@keyframes from-own { from { --c: currentcolor; } to { --c: rgb(0, 0, 200); } }
		@keyframes own { from, to { --c: currentcolor; } }
		.parent { color: rgb(0, 90, 40); animation: red 10s linear; }
		.from-own { animation: from-own 10s linear; }
		.own { animation: own 10s linear; }
		.changes { --c: rgb(1, 1, 1); color: rgb(0, 90, 40); transition: color 10s linear, --c 10s linear; }
		.changes.on { --c: currentcolor; color: rgb(200, 0, 0); }
		.fades { color: rgb(0, 90, 40); transition: color 10s linear; }
		.fades.on { color: rgb(200, 0, 0); }
	`
	for _, at := range []float32{2.5, 7.5} {
		t.Run(fmt.Sprint(at), func(t *testing.T) {
			d := usual.Document()
			css.AddSheet(d, page)
			d.Body().Append(
				html.Div(
					ui.Class("parent"),
					html.Div(ui.Class("from-own")),
					html.Div(ui.Class("own"), html.Div(ui.Class("from-own"))),
				),
				html.Div(ui.Class("changes")),
				html.Div(ui.Class("fades", "from-own")),
			)
			tr := css.NewTransitions()
			tr.Compute(d.HTML(), d.Sheets())
			script := fmt.Sprintf(`
				els.forEach(e => getComputedStyle(e).color);
				document.querySelectorAll(".changes, .fades").forEach(e => e.classList.add("on"));
				els.forEach(e => getComputedStyle(e).color);
				document.getAnimations().forEach(a => { a.pause(); a.currentTime = %v; });
			`, at*1000)
			then := func() {
				dom.Walk(d.HTML(), func(n *dom.Node) bool {
					if n.HasClass("changes") || n.HasClass("fades") {
						n.AddClass("on")
					}

					return true
				})
				tr.Compute(d.HTML(), d.Sheets())
				tr.Step(at)
				tr.Compute(d.HTML(), d.Sheets())
			}
			props := varsCompared([]string{"--c"})
			props["color"] = everything["color"]
			shown := func(n *dom.Node) *computed.Computed { return dom.Data(n).Shown }

			matchChromeShown(t, d, props, 2, script, then, shown)
		})
	}
}
