package css

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

// movable is a page of two lists, the first holding a card with a label inside.
type movable struct {
	root, from, to, card, label *dom.Node
	tr                          *cascade.Transitions
	sheets                      []*Sheet
}

func newMovable(t *testing.T, src string) movable {
	t.Helper()
	m := movable{label: el(dom.Span, "label"), sheets: []*Sheet{sheet(t, src)}, tr: NewTransitions()}
	m.card = with(el(dom.Div, "card"), with(el(dom.P, "text"), m.label))
	m.from = with(el(dom.Div, "from"), m.card, el(dom.Div, "last"))
	m.to = el(dom.Div, "to", "dark")
	m.root = page(m.from, m.to)
	m.compute()

	return m
}

func (m movable) compute() { m.tr.Compute(m.root, m.sheets) }

const darkLabel = ".dark span { background-color: #f00 }"

func TestAnElementMovedUnderAnotherRestylesWhatItHolds(t *testing.T) {
	red := hex("#f00")
	for _, c := range []struct {
		name string
		move func(m movable)
	}{
		{"at once", func(m movable) { m.to.Append(m.card) }},
		{"out, then in", func(m movable) {
			m.from.Remove(m.card)
			m.compute()
			m.to.Append(m.card)
		}},
		{"written over, then in", func(m movable) {
			m.from.SetText("")
			m.to.Append(m.card)
		}},
		{"in a new element", func(m movable) { m.to.Append(with(el(dom.Div, ""), m.card)) }},
		{"back where it was, which changed meanwhile", func(m movable) {
			m.from.Remove(m.card)
			m.from.AddClass("dark")
			m.compute()
			m.from.Append(el(dom.Div, ""))
			m.from.Append(m.card)
		}},
		{"inside what moves", func(m movable) {
			text := m.card.Children()[0]
			m.card.Remove(text)
			m.compute()
			m.to.Append(m.card)
			m.compute()
			m.card.Append(text)
		}},
	} {
		m := newMovable(t, darkLabel)
		c.move(m)
		m.compute()
		if got := styleOf(m.label).Background; got != red {
			t.Errorf("%s: the label is %v, want %v", c.name, got, red)
		}

		out := m.label.Parent().Parent()
		m.root.Append(out)
		m.compute()
		if got := styleOf(m.label).Background; got == red {
			t.Errorf("%s: the label is still red out of the list", c.name)
		}
	}
}

func TestAnElementPutBackUnderItsParentRestylesNothingItHolds(t *testing.T) {
	m := newMovable(t, darkLabel)
	was := m.tr.Restyled()
	m.from.Append(m.card)
	m.compute()

	const children = 2
	if got := m.tr.Restyled() - was; got != children {
		t.Errorf("%d elements restyled, want the %d children alone", got, children)
	}
}
