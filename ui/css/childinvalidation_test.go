package css //nolint:testpackage // reads the restyle count

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

// rowsPage is a page of a list of n rows, each a div holding two spans.
func rowsPage(n int) (*dom.Node, *dom.Node) {
	rows := el(dom.Div, "list", "list")
	for range n {
		rows.Append(with(el(dom.Div, "", "row"), el(dom.Span, "", "item"), el(dom.Span, "", "label")))
	}
	return page(rows), rows
}

func newRow(class string) *dom.Node {
	return with(el(dom.Div, "", class), el(dom.Span, "", "item"), el(dom.Span, "", "label"))
}

// insertAt puts row among rows' children before the one at i, as light
// does: appended, then those after it appended again.
func insertAt(rows, row *dom.Node, i int) {
	after := append([]*dom.Node(nil), rows.Children()[i:]...)
	rows.Append(row)
	rows.Append(after...)
}

func TestAChildAddedRestylesWhatSiblingCombinatorsCanReachAndStylesAsWhole(t *testing.T) {
	const rows = 100
	for _, c := range []struct {
		name, src string
		at, want  int
	}{
		{"appended under a sibling combinator", ".row + .row { margin-top: 1px }", rows, rows + 3},
		{"appended under one reading below", ".mark ~ .row .item { color: #f00 }", rows, rows + 3},
		{"put in the middle", ".mark ~ .row .item { color: #f00 }", 60, 60 + 3 + 3*40},
		{"put first", ".mark + .row .label { color: #f00 }", 0, 3 + 3*rows},
		{"appended where being last is read above", ".mark ~ .row { color: #f00 } .row:last-child .item { color: #00f }",
			rows, rows + 3 + 2},
		{"appended where being last is read above, of another type", "li:last-child .item { color: #00f }",
			rows, rows + 3},
		{"appended where being last is read above, of another class", ".tab:last-child .item { color: #00f }",
			rows, rows + 3},
		{"appended where a place from the first is read above", ".row:nth-child(odd) .item { color: #00f }",
			rows, rows + 3},
		{"put in the middle where a place from the first is read above", ".row:first-of-type .item { color: #00f }",
			60, 60 + 3 + 3*40},
		{"appended where a place from the last is read above", ".row:nth-last-child(2) .item { color: #00f }",
			rows, 3 + 3*rows},
		{"appended where being alone is read above, among many", ".row:only-child .item { color: #00f }",
			rows, rows + 3},
	} {
		sheets := []*Sheet{sheet(t, c.src)}
		root, list := rowsPage(rows)
		tr := cascade.NewTransitions()
		tr.Compute(root, sheets)
		was := tr.Restyled()
		insertAt(list, newRow("row mark"), c.at)
		tr.Compute(root, sheets)
		if got := tr.Restyled() - was; got != c.want {
			t.Errorf("%s: %d elements restyled, want %d", c.name, got, c.want)
		}
		whole, wholeList := rowsPage(rows)
		insertAt(wholeList, newRow("row mark"), c.at)
		cascade.NewTransitions().Compute(whole, sheets)
		sameStyles(t, root, whole)
	}
}

func TestAChildRemovedLeavingOneAloneRestylesIt(t *testing.T) {
	sheets := []*Sheet{sheet(t, ".row:only-child .item { color: #f00 }")}
	root, rows := rowsPage(2)
	tr := cascade.NewTransitions()
	tr.Compute(root, sheets)
	rows.Remove(rows.Children()[1])
	tr.Compute(root, sheets)
	whole, _ := rowsPage(1)
	cascade.NewTransitions().Compute(whole, sheets)
	sameStyles(t, root, whole)
}

func TestAChildRemovedRestylesWhatFollowsIt(t *testing.T) {
	sheets := []*Sheet{sheet(t, ".mark ~ .row .item { color: #f00 }")}
	root, rows := rowsPage(10)
	mark := newRow("row mark")
	insertAt(rows, mark, 4)
	tr := cascade.NewTransitions()
	tr.Compute(root, sheets)
	rows.Remove(mark)
	tr.Compute(root, sheets)
	whole, _ := rowsPage(10)
	cascade.NewTransitions().Compute(whole, sheets)
	sameStyles(t, root, whole)
}
