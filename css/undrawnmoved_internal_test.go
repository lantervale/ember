package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
)

// TestWhatMovesIntoAScriptStartsAsNewOnceOut moves an animated element into a script, which
// another script may hold, and out again.
func TestWhatMovesIntoAScriptStartsAsNewOnceOut(t *testing.T) {
	const html = "http://www.w3.org/1999/xhtml"
	for name, nested := range map[string]bool{"in a script": false, "in one that moves into another": true} {
		t.Run(name, func(t *testing.T) {
			word := dom.NewText("word")
			item := with(el(dom.P, "", "item"), word)
			script, outer := dom.NewElementNS(html, "script"), dom.NewElementNS(html, "template")
			root := with(el(dom.Div, ""), item, script, outer)
			sheets := []*Sheet{sheet(t, `
				.item { margin-top: 0; animation: drift 1s infinite linear; color: red; }
				script, template { color: blue; }
				:is(script, template) .item { color: inherit; }
				@keyframes drift { to { margin-top: 100px } }
			`)}
			tr := NewTransitions()
			tr.Compute(root, sheets)
			tr.Step(0.5)
			tr.Compute(root, sheets)
			require.InDelta(t, 50, styleOf(item).Margin.Top.Px, 0.1)

			script.Append(item)
			if nested {
				outer.Append(script)
			}
			tr.Compute(root, sheets)

			for _, n := range []*dom.Node{outer, script, item, word} {
				assert.Empty(t, leftover(n, true))
			}
			assert.False(t, tr.Active(), "nothing moves in a script")
			assert.Equal(t, styleOf(root).Color.B+1, tr.Element(item).Style().Color.B, "blue, by the script")

			root.Append(item)
			tr.Compute(root, sheets)
			assert.Zero(t, styleOf(item).Margin.Top.Px, "its animation starts again")
			assert.Empty(t, leftover(script, true))
		})
	}
}
