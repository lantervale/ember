//go:build chrome

package css_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAPropertyBothAnimatedAndInTransitionIsAsInChrome has a class change an element whose
// properties have an animation, a transition or both, the animation there from the start or
// brought by the class: what it shows, and its other transitions, are Chrome's.
func TestAPropertyBothAnimatedAndInTransitionIsAsInChrome(t *testing.T) {
	const page = `
		@property --c { syntax: "<color>"; inherits: false; initial-value: black; }
		@property --l { syntax: "<length>"; inherits: true; initial-value: 0px; }
		@keyframes colour { from { --c: red; } to { --c: blue; } }
		@keyframes to-colour { to { --c: blue; } }
		@keyframes length { from { --l: 1px; } to { --l: 9px; } }
		@keyframes free { from { --free: a; } to { --free: b; } }
		@keyframes width { from { width: 1px; } to { width: 9px; } }
		@keyframes to-width { to { width: 9px; } }

		.changes {
			--c: rgb(1, 1, 1);
			--l: 10px;
			--free: one;
			color: rgb(0, 0, 0);
			width: 100px;
			transition: color 10s linear, width 10s linear, --c 10s linear, --l 10s linear,
				--free 10s linear allow-discrete;
		}

		.changes.on {
			--c: rgb(100, 100, 100);
			--l: 50px;
			--free: two;
			color: rgb(200, 0, 0);
			width: 500px;
		}
	`
	names := []string{"colour", "to-colour", "length", "free", "width", "to-width", "colour, length, free, width"}
	for _, at := range []float32{2.5, 7.5} {
		t.Run(fmt.Sprint(at), func(t *testing.T) {
			sheet := page
			d := usual.Document()
			for i, name := range names {
				running := ""
				for part, one := range strings.Split(name, ", ") {
					if part > 0 {
						running += ", "
					}
					running += one + " 10s linear"
				}
				sheet += fmt.Sprintf(".early-%d, .late-%d.on { animation: %s; }\n", i, i, running)
				d.Body().Append(
					html.Div(ui.Class("changes", fmt.Sprint("early-", i))),
					html.Div(ui.Class("changes", fmt.Sprint("late-", i))),
				)
			}
			d.Body().Append(html.Div(ui.Class("changes")))
			css.AddSheet(d, sheet)
			tr := css.NewTransitions()
			tr.Compute(d.HTML(), d.Sheets())
			script := fmt.Sprintf(`
				els.forEach(e => getComputedStyle(e).color);
				document.querySelectorAll(".changes").forEach(e => e.classList.add("on"));
				els.forEach(e => getComputedStyle(e).color);
				document.getAnimations().forEach(a => { a.pause(); a.currentTime = %v; });
			`, at*1000)
			then := func() {
				dom.Walk(d.HTML(), func(n *dom.Node) bool {
					if n.HasClass("changes") {
						n.AddClass("on")
					}

					return true
				})
				tr.Compute(d.HTML(), d.Sheets())
				for range 5 {
					tr.Step(at / 5)
					tr.Compute(d.HTML(), d.Sheets())
				}
			}
			props := varsCompared([]string{"--c", "--l", "--free"})
			props["color"] = everything["color"]
			props["width"] = everything["width"]
			shown := func(n *dom.Node) *computed.Computed { return dom.Data(n).Shown }

			matchChromeShown(t, d, props, 2, script, then, shown)
		})
	}
}
