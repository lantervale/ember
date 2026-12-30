package css

import (
	"fmt"
	"math/rand/v2"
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

func newMovable(t *testing.T) movable {
	t.Helper()
	m := movable{label: el(dom.Span, "label"), sheets: []*Sheet{sheet(t, darkLabel)}, tr: NewTransitions()}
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
			m.card.Remove()
			m.compute()
			m.to.Append(m.card)
		}},
		{"written over, then in", func(m movable) {
			m.from.SetText("")
			m.to.Append(m.card)
		}},
		{"in a new element", func(m movable) { m.to.Append(with(el(dom.Div, ""), m.card)) }},
		{"back where it was, which changed meanwhile", func(m movable) {
			m.card.Remove()
			m.from.AddClass("dark")
			m.compute()
			m.from.Append(el(dom.Div, ""))
			m.from.Append(m.card)
		}},
		{"inside what moves", func(m movable) {
			text := m.card.Children()[0]
			text.Remove()
			m.compute()
			m.to.Append(m.card)
			m.compute()
			m.card.Append(text)
		}},
	} {
		m := newMovable(t)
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
	m := newMovable(t)
	was := m.tr.Restyled()
	m.from.Append(m.card)
	m.compute()

	const children = 2
	if got := m.tr.Restyled() - was; got != children {
		t.Errorf("%d elements restyled, want the %d children alone", got, children)
	}
}

func TestAnElementTakenOutLosesItsStyle(t *testing.T) {
	text := func(m movable) *dom.Node { return m.card.Children()[0] }
	for name, take := range map[string]func(m movable){
		"removed":               func(m movable) { m.card.Remove() },
		"written over":          func(m movable) { m.from.SetText("") },
		"with its list":         func(m movable) { m.from.Remove() },
		"into one in no page":   func(m movable) { el(dom.Div, "").Append(m.card) },
		"its list first":        func(m movable) { m.from.Remove(); m.card.Remove() },
		"out, in and out":       func(m movable) { m.card.Remove(); m.from.Append(m.card); m.card.Remove() },
		"to a list that leaves": func(m movable) { m.to.Append(m.card); m.to.Remove() },
	} {
		m := newMovable(t)
		take(m)
		m.compute()

		for _, n := range []*dom.Node{m.card, text(m), m.label} {
			if st := styleOf(n); st != nil {
				t.Errorf("%s: a %s keeps a style", name, n.TagName())
			}
		}
	}
}

// TestAnElementThatWentToAnotherPageIsStyledThere styles the page it left first: that is not to
// take what the other one goes by.
func TestAnElementThatWentToAnotherPageIsStyledThere(t *testing.T) {
	m := newMovable(t)
	other := newMovable(t)
	dom.Data(other.root).SetRoot(true)

	other.to.Append(m.card)
	m.compute()
	other.compute()

	if got, red := styleOf(m.label).Background, hex("#f00"); got != red {
		t.Errorf("the label is %v, want %v", got, red)
	}
}

const wanderingSheet = `
	* { color: #000 }
	.a { color: #100; font-size: 2em }
	.b > * { background-color: #020 }
	.a .b { background-color: #003 }
	.a + .c { color: #400 }
	:nth-child(2n) { margin-left: 3px }
	:has(> .c) { padding-left: 1em }
	.c { display: none }
	.b:empty { width: 2em }
	.b::before { content: "x" }
`

// TestElementsThatGoAndComeAreStyledAsNewOnes has elements of a page go out, in and elsewhere at
// random, and compares each style with that of a page built as it is then.
func TestElementsThatGoAndComeAreStyledAsNewOnes(t *testing.T) {
	const pages, steps, elements = 60, 40, 14
	for seed := range uint64(pages) {
		r := rand.New(rand.NewPCG(seed, 767))
		root := page()
		sheets := []*Sheet{sheet(t, wanderingSheet)}
		tr := NewTransitions()
		nodes := []*dom.Node{root}
		for range elements {
			n := el(dom.Div, "")
			nodes[r.IntN(len(nodes))].Append(n)
			nodes = append(nodes, n)
		}

		for step := range steps {
			n := nodes[1+r.IntN(elements)]
			to := nodes[r.IntN(len(nodes))]
			switch act := r.IntN(6); {
			case act == 0:
				n.Remove()
			case act == 1:
				toggle(n, string("abc"[r.IntN(3)]))
			case act == 2:
				tr.Compute(root, sheets)
			case isAbove(n, to):
			case act == 3 && dom.ChildCount(to) > 0 && dom.FirstChild(to) != n:
				to.InsertBefore(n, dom.FirstChild(to))
			default:
				to.Append(n)
			}

			if r.IntN(3) > 0 {
				continue
			}
			tr.Compute(root, sheets)
			fresh := copyOf(root)
			NewTransitions().Compute(fresh, sheets)
			if at := firstUnlike(root, fresh); at != "" {
				t.Fatalf("page %d, step %d: %s", seed, step, at)
			}
		}
	}
}

func toggle(n *dom.Node, class string) {
	if n.HasClass(class) {
		n.RemoveClass(class)
		return
	}
	n.AddClass(class)
}

func isAbove(n, other *dom.Node) bool {
	for ; other != nil; other = other.Parent() {
		if other == n {
			return true
		}
	}

	return false
}

func copyOf(n *dom.Node) *dom.Node {
	made := el(dom.TagOf(n), n.ID(), dom.ClassNames(n)...)
	for child := range dom.ChildrenOf(n) {
		made.Append(copyOf(child))
	}

	return made
}

// firstUnlike names the first element of n that is styled otherwise than its twin, "" for none.
func firstUnlike(n, twin *dom.Node) string {
	got, want := styleOf(n), styleOf(twin)
	if (got == nil) != (want == nil) || got != nil && !got.Equal(want) {
		return fmt.Sprintf("a %s of the classes %v", n.TagName(), dom.ClassNames(n))
	}

	twins := twin.Children()
	for at, child := range n.Children() {
		if unlike := firstUnlike(child, twins[at]); unlike != "" {
			return unlike
		}
	}

	return ""
}
