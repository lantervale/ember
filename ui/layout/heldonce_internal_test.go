package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// TestWhatIsHeldIsThatOfTheLastLayout asks after each of several layouts, and has the answer be a sum
// made then.
func TestWhatIsHeldIsThatOfTheLastLayout(t *testing.T) {
	root, rows := page()
	var r Retained
	list := rows[0].Parent()
	steps := map[string]func(){
		"nothing":             func() {},
		"a longer label":      func() { rows[7].Children()[0].SetText("a much longer label, of many words") },
		"a row more":          func() { list.Append(el(dom.Div, block, text("a new row"))) },
		"a row less":          func() { rows[5].Remove() },
		"a row that is taken": func() { list.Append(rows[2]) },
		"another padding": func() {
			restyle(rows[3].Children()[1], func(st *computed.Computed) { st.Padding = computed.All(computed.Px(9)) })
		},
	}

	for name, change := range steps {
		before := layKept(&r, root, 300).Kept.Held()
		assert.Positive(t, before.Elements, name)

		change()
		tree := layKept(&r, root, 300)

		assert.Equal(t, r.sum(), tree.Kept.Held(), name)
	}
}

// TestWhatIsHeldIsSummedOnceALayout puts something in a node by hand, which a sum would find.
func TestWhatIsHeldIsSummedOnceALayout(t *testing.T) {
	root, rows := page()
	var r Retained
	tree := layKept(&r, root, 300)
	first := tree.Kept.Held()

	r.nodes[rows[0]].liveBelow = append(r.nodes[rows[0]].liveBelow, r.nodes[rows[0]].box)
	assert.NotEqual(t, first, r.sum())
	assert.Equal(t, first, tree.Kept.Held(), "no layout since: nothing is summed")

	tree = layKept(&r, root, 300)
	assert.Equal(t, r.sum(), tree.Kept.Held())
}
