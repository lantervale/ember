package css //nolint:testpackage // reads the restyle count

import "testing"

func TestAShorthandSetToInheritRestylesOnlyWhatItsLonghandsHandDown(t *testing.T) {
	const rows = 100
	sheets := []*Sheet{sheet(t, `
button, .row { font: inherit }
.item { border: inherit }
.open { background-color: #f00 }
.wide { border: 3px solid #000 }
`)}
	root, menu := wide(rows)
	tr := NewTransitions()
	tr.Compute(root, sheets)

	was := tr.Restyled()
	menu.SetAttr("class", "menu open")
	tr.Compute(root, sheets)
	if got := tr.Restyled() - was; got != 1 {
		t.Errorf("a background under font: inherit restyled %d elements, want the menu alone", got)
	}

	row := menu.Children()[0]
	item := row.Children()[0]
	row.SetAttr("class", "row wide")
	tr.Compute(root, sheets)
	if got := styleOf(item).BorderWidth.Top; got != 3 {
		t.Errorf("border: inherit under a 3px border reads %v", got)
	}
}
