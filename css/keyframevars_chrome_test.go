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

// keyframeVarFrames are the keyframes the cases of keyframeVarCases name: those that set
// a custom property, those that read one, and those that do both.
const keyframeVarFrames = `
@property --r { syntax: "<length>"; inherits: false; initial-value: 1px; }
@property --q { syntax: "<length>"; inherits: true; initial-value: 1px; }

@keyframes v30 { from, to { --v: 30px; } }
@keyframes v20 { from, to { --v: 20px; } }
@keyframes v-moves { from { --v: 0px; } to { --v: 40px; } }
@keyframes v-to { to { --v: 70px; } }
@keyframes v-itself { from, to { --v: calc(var(--v) + 1px); } }
@keyframes w-from-v { from, to { --w: var(--v); } }
@keyframes a-from-b { from, to { --a: var(--b); } }
@keyframes b-from-a { from, to { --b: var(--a); } }
@keyframes b30 { from, to { --b: 30px; } }
@keyframes r-moves { from { --r: 0px; } to { --r: 40px; } }
@keyframes r-itself { from, to { --r: calc(var(--r) + 1px); } }
@keyframes r-from-v { from, to { --r: var(--v); } }
@keyframes r100 { from, to { --r: 100px; } }
@keyframes q-moves { from { --q: 0px; } to { --q: 40px; } }

@keyframes reads-v { from, to { width: var(--v, 3px); } }
@keyframes reads-w { from, to { width: var(--w); } }
@keyframes reads-a { from, to { width: var(--a, 5px); } }
@keyframes reads-r { from, to { width: var(--r); } }
@keyframes reads-q { from, to { width: var(--q); } }
@keyframes from-v { from { width: var(--v); } to { width: 100px; } }
@keyframes to-v { from { width: 0px; } to { width: var(--v); } }
@keyframes to-100 { to { width: 100px; } }

@keyframes v-and-width { from { --v: 0px; width: var(--v); } to { --v: 40px; width: var(--v); } }
@keyframes v50-and-width { from, to { --v: 50px; width: var(--v); } }
@keyframes r-and-width { from { --r: 0px; width: var(--r); } to { --r: 40px; width: var(--r); } }

.a { --v: 10px; }
`

// keyframeVarCase is an element of its own declarations, running the animations named,
// each 10 seconds long.
type keyframeVarCase struct {
	name, declared string
	animations     []string
}

// keyframeVarCases are the ways a keyframe or a declaration meets a custom property
// that an animation moves.
func keyframeVarCases() []keyframeVarCase {
	return []keyframeVarCase{
		{"set, then read", "", []string{"v30", "reads-v"}},
		{"read, then set", "", []string{"reads-v", "v30"}},
		{"set twice", "", []string{"v30", "v20", "reads-v"}},
		{"set twice, the other way", "", []string{"v20", "v30", "reads-v"}},
		{"set twice, read between", "", []string{"v30", "reads-v", "v20"}},
		{"important on the element", "--v: 10px !important;", []string{"v30", "reads-v"}},
		{"an important width", "width: 7px !important;", []string{"v30", "reads-v"}},
		{"a cycle", "--a: 11px; --b: 12px;", []string{"a-from-b", "b-from-a", "reads-a"}},
		{"a cycle read by the element", "--a: 11px; --b: 12px; width: var(--a, 5px);", []string{"a-from-b", "b-from-a"}},
		{"a chain", "--a: 11px; --b: 12px;", []string{"a-from-b", "b30", "reads-a"}},
		{"a chain, the other way", "--a: 11px; --b: 12px;", []string{"b30", "a-from-b", "reads-a"}},
		{"a chain read by the element", "width: var(--w);", []string{"v30", "w-from-v"}},
		{"moving", "", []string{"v-moves", "reads-v"}},
		{"registered, moving", "", []string{"r-moves", "reads-r"}},
		{"registered and inheriting, moving", "", []string{"q-moves", "reads-q"}},
		{"one keyframe for both", "", []string{"v-and-width"}},
		{"one keyframe for both, registered", "", []string{"r-and-width"}},
		{"one keyframe for both, then another", "", []string{"r-and-width", "r100"}},
		{"one keyframe for both, under another", "", []string{"v50-and-width", "v30"}},
		{"one keyframe for both, over another", "", []string{"v30", "v50-and-width"}},
		{"reading itself", "width: var(--v, 3px);", []string{"v-itself"}},
		{"reading itself, registered", "--r: 3px; width: var(--r);", []string{"r-itself"}},
		{"reading itself over another", "", []string{"v30", "v-itself", "reads-v"}},
		{"the element's own reads it", "--w: var(--v); width: var(--w);", []string{"v30"}},
		{"a keyframe reads the element's own", "--w: var(--v);", []string{"reads-w", "v30"}},
		{"registered, from it", "width: var(--r);", []string{"r-from-v", "v30"}},
		{"to a width", "", []string{"v-moves", "from-v"}},
		{"from a width", "", []string{"v30", "to-v"}},
		{"no first keyframe", "width: var(--v);", []string{"v30", "to-100"}},
		{"no first keyframe, over another", "width: var(--v);", []string{"v30", "v-to"}},
		{"waiting", "", []string{"v30 100s", "reads-v"}},
	}
}

// keyframeVarSheet is a rule for each of cases, on the class case-N.
func keyframeVarSheet(cases []keyframeVarCase) string {
	var sheet strings.Builder
	sheet.WriteString(keyframeVarFrames)
	for i, c := range cases {
		running := make([]string, 0, len(c.animations))
		for _, name := range c.animations {
			running = append(running, "10s linear "+name)
		}
		fmt.Fprintf(&sheet, ".case-%d { %s animation: %s; }\n", i, c.declared, strings.Join(running, ", "))
	}

	return sheet.String()
}

// Keyframes and declarations read the custom properties an element's animations set as
// they stand at each moment, whatever the animations' order, as in Chrome.
func TestKeyframesReadAnimatedCustomPropertiesAsInChrome(t *testing.T) {
	cases := keyframeVarCases()
	sheet := keyframeVarSheet(cases) + `
.parent { --v: 10px; width: 50px; animation: v-moves 10s linear; }
.plain { width: var(--v); }
.reading { animation: reads-v 10s linear; }
.own { --v: 5px; animation: reads-v 10s linear; }
`
	page := func() *ui.Document {
		d := usual.Document()
		css.AddSheet(d, sheet)
		for i := range cases {
			d.Body().Append(html.Div(ui.Class("a", fmt.Sprintf("case-%d", i))))
		}
		d.Body().Append(html.Div(
			ui.Class("parent"),
			html.Div(ui.Class("plain")),
			html.Div(ui.Class("reading"), html.Div(ui.Class("reading"))),
			html.Div(ui.Class("own")),
		))

		return d
	}
	props := map[string]func(*computed.Computed) string{"width": everything["width"]}

	for _, at := range []float32{2.5, 7.5} {
		t.Run(fmt.Sprint(at), func(t *testing.T) {
			d := page()
			tr := css.NewTransitions()
			tr.Compute(d.HTML(), d.Sheets())
			script := fmt.Sprintf(
				`document.getAnimations().forEach(a => { a.pause(); a.currentTime = %v; });`,
				at*1000,
			)
			then := func() {
				tr.Step(at)
				tr.Compute(d.HTML(), d.Sheets())
			}
			matchChromeShown(t, d, props, 2, script, then,
				func(n *dom.Node) *computed.Computed { return dom.Data(n).Shown })
		})
	}
}
