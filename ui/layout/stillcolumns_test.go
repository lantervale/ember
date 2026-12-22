package layout //nolint:testpackage // compares a kept layout tree with a fresh one

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// columnsPage is a parent that may show its content in columns: a box first, a box of
// its own size holding another, a paragraph, a box that breaks nowhere, and one placed
// against the second.
func columnsPage(mode computed.WritingMode) (*dom.Node, map[string]*dom.Node) {
	parts := map[string]*dom.Node{}
	parts["first"] = blockOf(20, nil)
	parts["inner"] = blockOf(30, nil)
	parts["placed"] = el(dom.Div, absolute)
	parts["sized"] = blockOf(80, func(st *computed.Computed) {
		st.Size.Width = computed.Px(120)
		st.Position = computed.Relative
		st.Mode = mode
	}, parts["inner"], parts["placed"])
	parts["text"] = el(dom.P, block, text("HH HH HHHH HH HHHHHH HH HHH HH HHHH HH HHHHHH HH HHH"))
	parts["whole"] = blockOf(40, func(st *computed.Computed) {
		st.Overflow.Width, st.Overflow.Height = computed.Hidden, computed.Hidden
	}, blockOf(10, nil))
	parts["parent"] = el(dom.Div, block, parts["first"], parts["sized"], parts["text"], parts["whole"])
	root := el(dom.Div, block, blockOf(10, nil), parts["parent"])

	return root, parts
}

func columnsOf(count int) func(*computed.Computed) {
	return func(st *computed.Computed) { st.ColumnCount = count }
}

func heightOf(h float32) func(*computed.Computed) {
	return func(st *computed.Computed) { st.Size.Height = computed.Px(h) }
}

func TestAKeptLayoutMatchesAFreshOneAsColumnsComeAndGo(t *testing.T) {
	type change struct {
		part string
		edit func(*computed.Computed)
	}
	for name, changes := range map[string][]change{
		"columns come and go":      {{"parent", columnsOf(2)}, {"parent", columnsOf(0)}, {"parent", columnsOf(2)}},
		"more and fewer columns":   {{"parent", columnsOf(2)}, {"parent", columnsOf(3)}, {"parent", columnsOf(1)}},
		"a box above them grows":   {{"parent", columnsOf(2)}, {"first", heightOf(47)}, {"first", heightOf(20)}},
		"a box above them shrinks": {{"parent", columnsOf(2)}, {"first", heightOf(3)}, {"parent", columnsOf(0)}},
		"a box inside one changes": {{"parent", columnsOf(2)}, {"inner", heightOf(55)}, {"parent", columnsOf(0)}},
		"nothing in them changes":  {{"parent", columnsOf(2)}, {"placed", heightOf(4)}, {"placed", heightOf(6)}},
		"columns within columns": {
			{"parent", columnsOf(2)},
			{"sized", columnsOf(2)},
			{"parent", columnsOf(0)},
			{"sized", columnsOf(0)},
		},
	} {
		for _, mode := range []computed.WritingMode{computed.HorizontalTB, computed.VerticalRL} {
			for _, widths := range [][]float32{{640}, {640, 500, 640}, {300, 420}} {
				t.Run(fmt.Sprintf("%s, mode %v, widths %v", name, mode, widths), func(t *testing.T) {
					root, parts := columnsPage(mode)
					var r Retained
					layKept(&r, root, widths[0])
					for i, c := range changes {
						restyle(parts[c.part], c.edit)
						width := widths[i%len(widths)]

						kept := layKept(&r, root, width)
						fresh := lay(root, width)

						assert.Equal(t, boxes(fresh), boxes(kept), "change %d, at %v", i+1, width)
					}
				})
			}
		}
	}
}

func TestColumnsStandStillAsWhatIsAroundThemChanges(t *testing.T) {
	root, parts := columnsPage(computed.HorizontalTB)
	after := blockOf(10, nil)
	root.Append(after)
	restyle(parts["parent"], columnsOf(2))
	var r Retained
	layKept(&r, root, 640)

	restyle(after, heightOf(25))
	kept := layKept(&r, root, 640)
	fresh := lay(root, 640)

	assert.Equal(t, boxes(fresh), boxes(kept))
	assert.True(t, r.nodes[parts["parent"]].still, "its columns are not placed again")
}
