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

// What only paints and moves on an element is shown by those that inherit it, plainly, in
// a keyframe or through several of them, as in Chrome.
func TestInheritedFadesShowAsInChrome(t *testing.T) {
	const sheet = `
@keyframes moves {
	from { opacity: 0; background-color: rgb(0, 0, 0); border-top-color: rgb(0, 0, 0); }
	to { opacity: 1; background-color: rgb(200, 100, 0); border-top-color: rgb(0, 200, 0); }
}
@keyframes all-of-it {
	from, to { opacity: inherit; background-color: inherit; border-top-color: inherit; }
}
@keyframes half-of-it {
	from { opacity: 0; background-color: rgb(0, 0, 0); border-top-color: rgb(0, 0, 0); }
	to { opacity: inherit; background-color: inherit; border-top-color: inherit; }
}
@keyframes opacity-alone { from { opacity: 0.2; } to { opacity: 0.6; } }

.moving { animation: moves 1s linear; }
.plain { opacity: inherit; background-color: inherit; border-top-color: inherit; }
.opacity { opacity: inherit; }
.all { animation: all-of-it 1s linear; }
.half { animation: half-of-it 1s linear; }
.own { animation: opacity-alone 1s linear; }
.turning { opacity: 0; background-color: rgb(0, 0, 0); transition: opacity 1s linear, background-color 1s linear; }
.turning.on { opacity: 1; background-color: rgb(200, 100, 0); }
`
	below := func() []ui.Arg {
		box := func(class string, inside ...ui.Arg) ui.Arg {
			return html.Div(append([]ui.Arg{ui.Class(strings.Fields(class)...)}, inside...)...)
		}

		return []ui.Arg{
			box("plain", box("plain", box("half"))),
			box("opacity", box("plain")),
			box("all", box("plain", box("all"))),
			box("half", box("half", box("half"))),
			box("plain own", box("plain")),
			box("none", box("plain")),
		}
	}
	props := map[string]func(*computed.Computed) string{
		"opacity":          everything["opacity"],
		"background-color": everything["background-color"],
		"border-top-color": everything["border-top-color"],
	}
	for _, at := range []float32{0.25, 0.75} {
		t.Run(fmt.Sprint(at), func(t *testing.T) {
			d := usual.Document()
			css.AddSheet(d, sheet)
			d.Body().Append(
				html.Div(append(below(), ui.Class("moving"))...),
				html.Div(append(below(), ui.Class("turning"))...),
				html.Div(append(below(), ui.Class("moving", "own"))...),
			)
			tr := css.NewTransitions()
			tr.Compute(d.HTML(), d.Sheets())
			script := fmt.Sprintf(`els.forEach(e => getComputedStyle(e).opacity);
document.querySelectorAll(".turning").forEach(e => e.classList.add("on"));
els.forEach(e => getComputedStyle(e).opacity);
document.getAnimations().forEach(a => { a.pause(); a.currentTime = %v; });`, at*1000)
			then := func() {
				dom.Walk(d.HTML(), func(n *dom.Node) bool {
					if n.HasClass("turning") {
						n.AddClass("on")
					}

					return true
				})
				tr.Compute(d.HTML(), d.Sheets())
				tr.Step(at)
				tr.Compute(d.HTML(), d.Sheets())
			}
			matchChromeShown(t, d, props, 2, script, then,
				func(n *dom.Node) *computed.Computed { return dom.Data(n).Shown })
		})
	}
}
