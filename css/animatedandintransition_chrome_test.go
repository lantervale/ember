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
		@keyframes painted { from { color: red; opacity: 0.2; } to { color: blue; opacity: 0.4; } }
		@keyframes to-painted { to { color: blue; opacity: 0.4; } }

		.changes {
			--c: rgb(1, 1, 1);
			--l: 10px;
			--free: one;
			color: rgb(0, 0, 0);
			width: 100px;
			opacity: 1;
			transition: opacity 10s linear, color 10s linear, width 10s linear, --c 10s linear, --l 10s linear,
				--free 10s linear allow-discrete;
		}

		.changes.on {
			--c: rgb(100, 100, 100);
			--l: 50px;
			--free: two;
			color: rgb(200, 0, 0);
			width: 500px;
			opacity: 0.5;
		}
	`
	names := []string{
		"colour",
		"to-colour",
		"length",
		"free",
		"width",
		"to-width",
		"painted",
		"to-painted",
		"colour, length, free, width, painted",
	}
	for _, at := range []float32{2.5, 7.5} {
		t.Run(fmt.Sprint(at), func(t *testing.T) {
			sheet := page
			d := usual.Document()
			for i, name := range names {
				for _, seconds := range []int{10, 5} {
					var running []string
					for one := range strings.SplitSeq(name, ", ") {
						running = append(running, fmt.Sprintf("%s %ds linear", one, seconds))
					}
					early := fmt.Sprintf("early-%d-%d", i, seconds)
					late := fmt.Sprintf("late-%d-%d", i, seconds)
					sheet += fmt.Sprintf(".%s, .%s.on { animation: %s; }\n", early, late, strings.Join(running, ", "))
					d.Body().Append(
						html.Div(ui.Class("changes", early)),
						html.Div(ui.Class("changes", late)),
					)
				}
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
			props["opacity"] = everything["opacity"]
			shown := func(n *dom.Node) *computed.Computed { return dom.Data(n).Shown }

			matchChromeShown(t, d, props, 2, script, then, shown)
		})
	}
}
