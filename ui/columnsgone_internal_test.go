package ui

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
)

// TestATextLeavesTheColumnsThatCutIt takes the columns from round a text that keeps its
// width: its lines were in two columns, and stand one under the other.
func TestATextLeavesTheColumnsThatCutIt(t *testing.T) {
	const sheet = `
		.columns { columns: 2; column-gap: 16px; width: 116px; }
		.column { width: 50px; }
	`
	size := geom.V2(400, 300)
	page := func(class string) (*Document, *Node) {
		holder := Div(Class(class), Div(Text("one two three four five six seven eight")))
		d := usualDocument(sheetText(sheet))
		d.Body().Append(holder)
		d.Layout(size)

		return d, holder
	}
	textIn := func(holder *Node) *Node { return holder.Children()[0].Children()[0] }

	kept, holder := page("columns")
	cut := linesOf(kept, textIn(holder))
	first, last := cut[0], cut[len(cut)-1]
	require.Greater(t, last.place.X, first.place.X, "the columns cut the text")

	holder.RemoveClass("columns")
	holder.AddClass("column")
	kept.Layout(size)

	fresh, again := page("column")
	sameLines(t, linesOf(fresh, textIn(again)), linesOf(kept, textIn(holder)), "without columns")
}
