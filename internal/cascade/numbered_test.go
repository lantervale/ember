package cascade_test

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// numberingSheet numbers in each way a sheet can, by the classes and the places of elements.
const numberingSheet = `
	.gone { display: none; }
	.box { display: contents; }
	.item { display: list-item; list-style: decimal; }
	.bare { list-style: none; }
	.roman { list-style-type: upper-roman; }
	.star { list-style-type: "* "; }
	.reset { counter-reset: part 3; }
	.step { counter-increment: part; }
	.set { counter-set: part 9 list-item 4; }
	.apart { contain: style; }
	.before::before { counter-increment: part 2; content: counter(part) " " counters(part, "."); }
	.after::after { content: "(" counter(list-item, lower-alpha) ")"; }
	.quote::before { content: open-quote; }
	.quote::after { content: close-quote; }
	.opens::before { content: no-open-quote; }
	.flat { display: block; }
	.plain::before { content: "plain"; }
	.marked::marker { content: "[" counter(part) "]"; }
	.wide { width: 90px; padding: 3px; }
	.nth > :nth-child(3) { counter-increment: part 5; }
	.nth > :last-child { display: list-item; }
	div:empty { counter-reset: part 7; }
	.has:has(> .step) { counter-increment: part 11; }
	.on + * { list-style: lower-roman; }
`

//nolint:gochecknoglobals // a table of the maker
var numberingClasses = []string{
	"gone", "gone", "box", "item", "bare", "roman", "star", "reset", "step", "step", "set", "apart", "before", "before",
	"after", "quote", "opens", "marked", "wide", "wide", "nth", "has", "on",
}

// numberedPage is a random page that numbers, changed step by step.
type numberedPage struct {
	r    *rand.Rand
	root *dom.Node
	all  []*dom.Node
}

func newNumberedPage(seed uint64) *numberedPage {
	p := &numberedPage{r: rand.New(rand.NewPCG(seed, 2001)), root: dom.NewElement(dom.HTML)}
	for range 4 {
		p.root.Append(p.grown(3))
	}

	return p
}

func (p *numberedPage) one(of []string) string { return of[p.r.IntN(len(of))] }

func (p *numberedPage) grown(depth int) *dom.Node {
	tag, _ := dom.TagNamed(p.one([]string{"ol", "ul", "li", "li", "li", "div", "div", "span", "details", "summary"}))
	n := dom.NewElement(tag)
	p.all = append(p.all, n)
	for range p.r.IntN(3) {
		n.AddClass(p.one(numberingClasses))
	}
	if p.r.IntN(3) > 0 {
		n.Append(dom.NewText("word"))
	}
	for range p.r.IntN(depth + 1) {
		n.Append(p.grown(depth - 1))
	}

	return n
}

// step does one or more things to the page, as a frame's scripts do.
func (p *numberedPage) step() {
	for range 1 + p.r.IntN(3) {
		n := p.all[p.r.IntN(len(p.all))]
		switch p.r.IntN(7) {
		case 0, 1:
			p.turn(n)
		case 2:
			p.attribute(n)
		case 3:
			n.Append(p.grown(p.r.IntN(3)))
		case 4:
			n.Remove()
		case 5, 6:
			p.move(n)
		}
	}
}

func (p *numberedPage) turn(n *dom.Node) {
	class := p.one(numberingClasses)
	if n.HasClass(class) {
		n.RemoveClass(class)
	} else {
		n.AddClass(class)
	}
}

func (p *numberedPage) attribute(n *dom.Node) {
	name := p.one([]string{"start", "value", "reversed", "open"})
	if _, has := n.Attr(name); has {
		n.RemoveAttr(name)
	} else {
		n.SetAttr(name, fmt.Sprint(p.r.IntN(20)))
	}
}

// move puts n, with all it holds, in or beside another element.
func (p *numberedPage) move(n *dom.Node) {
	to := p.all[p.r.IntN(len(p.all))]
	for above := to; above != nil; above = above.Parent() {
		if above == n {
			return
		}
	}

	if parent := to.Parent(); parent != nil && p.r.IntN(2) == 0 {
		parent.InsertBefore(n, to)
	} else {
		to.Append(n)
	}
}

// copied is n as a new page has it.
func copied(n *dom.Node) *dom.Node {
	if n.IsText() {
		return dom.NewText(n.Text())
	}
	made := dom.NewElement(dom.TagOf(n))
	for _, a := range dom.AttributesOf(n) {
		made.SetAttr(a.Name, a.Value)
	}
	if dom.BehaviourOf(n) != dom.BehaviourOf(made) {
		dom.SetBehaviour(made, dom.BehaviourOf(n))
	}
	for _, c := range n.Children() {
		made.Append(copied(c))
	}

	return made
}

// numbersOf is what the numbering gave each element of root that shows, and the text its
// generated boxes draw, a line each.
func numbersOf(root *dom.Node) string {
	var b strings.Builder
	dom.Walk(root, func(n *dom.Node) bool {
		data := dom.Data(n)
		if n.IsText() || data.Style == nil || data.Style.Display == computed.DisplayNone {
			return false
		}
		b.WriteString(n.TagName() + " " + strings.Join(dom.ClassNames(n), "."))
		if data.Style.ListItem && data.HasMarkerText() {
			fmt.Fprintf(&b, " item %d %q", data.Ordinal(), data.MarkerText())
		}
		for _, g := range []*dom.Node{data.Before, data.After} {
			if g != nil {
				fmt.Fprintf(&b, " %q", g.Text())
			}
		}
		b.WriteByte('\n')

		return true
	})

	return b.String()
}

func numberingSheets(t *testing.T) []*rules.Sheet {
	t.Helper()
	sheet, warned := css.Parse("page.css", numberingSheet)
	require.Empty(t, warned)

	return []*rules.Sheet{sheet}
}

// TestAPageChangedStepByStepIsNumberedAsAFreshOne holds each step of random pages, whole parts
// of them put in, taken out, moved and restyled in one frame, to the same page made at once.
func TestAPageChangedStepByStepIsNumberedAsAFreshOne(t *testing.T) {
	sheets := numberingSheets(t)
	frames, numbered := 0, 0
	for seed := range uint64(150) {
		p := newNumberedPage(seed)
		tr := cascade.NewUsualTransitions()
		tr.Compute(p.root, sheets)
		for step := range 25 {
			p.step()
			before := tr.Numberings()
			tr.Compute(p.root, sheets)
			numbered += tr.Numberings() - before
			frames++

			fresh := copied(p.root)
			cascade.NewUsualTransitions().Compute(fresh, sheets)
			require.Equal(t, numbersOf(fresh), numbersOf(p.root), "seed %d, step %d", seed, step)
		}
	}
	assert.Less(t, numbered, frames, "not at every frame")
}

// TestWhatNumbersNothingHasThePageNotNumberedAgain changes a page with lists by what has no
// part in them.
func TestWhatNumbersNothingHasThePageNotNumberedAgain(t *testing.T) {
	sheets := numberingSheets(t)
	root, list, menu := dom.NewElement(dom.HTML), dom.NewElement(dom.Ol), dom.NewElement(dom.Div)
	word := dom.NewText("word")
	menu.Append(word)
	for range 3 {
		list.Append(dom.NewElement(dom.Li))
	}
	root.Append(list, menu)
	tr := cascade.NewUsualTransitions()
	tr.Compute(root, sheets)

	suggestion := dom.NewElement(dom.Div)
	suggestion.Append(dom.NewText("suggestion"), dom.NewElement(dom.Span))
	for _, test := range []struct {
		name   string
		change func()
		again  bool
	}{
		{"a text", func() { word.SetText("words") }, false},
		{"a menu as wide", func() { menu.AddClass("wide") }, false},
		{"the list as wide", func() { list.AddClass("wide") }, false},
		{"a suggestion in", func() { menu.Append(suggestion) }, false},
		{"beside the list", func() { root.InsertBefore(dom.NewElement(dom.Span), list) }, false},
		{"an item more", func() { list.Append(dom.NewElement(dom.Li)) }, true},
		{"the list in the menu", func() { menu.Append(list) }, true},
		{"another start", func() { list.SetAttr("start", list.TagName()+"5") }, true},
	} {
		before := tr.Numberings()

		test.change()
		tr.Compute(root, sheets)

		assert.Equal(t, test.again, tr.Numberings() > before, test.name)
	}
}

// summed is a page of an open details, whose summary counts and is written after two that do.
func summed(classed func(tag dom.Tag, classes ...string) *dom.Node) ([]*dom.Node, *dom.Node) {
	details := classed(dom.Details)
	details.SetAttr("open", "")
	details.Append(
		classed(dom.Div, "step", "before"),
		classed(dom.Div, "step", "before"),
		classed(dom.Summary, "flat", "step", "before"),
	)

	return []*dom.Node{details}, details
}

// TestOneChangeHasThePageNumberedAgain makes a single change of a page at rest, of each kind
// that the numbering reads, and holds it to a fresh page.
func TestOneChangeHasThePageNumberedAgain(t *testing.T) {
	sheets := numberingSheets(t)
	classed := func(tag dom.Tag, classes ...string) *dom.Node {
		n := dom.NewElement(tag)
		for _, class := range classes {
			n.AddClass(class)
		}
		n.Append(dom.NewText("word"))

		return n
	}

	for name, test := range map[string]struct {
		page   func() (page []*dom.Node, changed *dom.Node)
		change func(n *dom.Node)
	}{
		"a list style": {
			func() ([]*dom.Node, *dom.Node) {
				item := classed(dom.Div, "item")
				return []*dom.Node{item}, item
			},
			func(n *dom.Node) { n.AddClass("roman") },
		},
		"a style that contains": {
			func() ([]*dom.Node, *dom.Node) {
				part := classed(dom.Div)
				part.Append(classed(dom.Div, "step"))
				return []*dom.Node{classed(dom.Div, "reset"), part, classed(dom.Div, "before")}, part
			},
			func(n *dom.Node) { n.AddClass("apart") },
		},
		"a generated box that shows a number no more": {
			func() ([]*dom.Node, *dom.Node) {
				n := classed(dom.Div, "opens")
				return []*dom.Node{n, classed(dom.Div, "quote")}, n
			},
			func(n *dom.Node) { n.AddClass("plain") },
		},
		"a summary put in first": {
			func() ([]*dom.Node, *dom.Node) { return summed(classed) },
			func(n *dom.Node) { n.InsertBefore(classed(dom.Summary, "flat"), n.Children()[0]) },
		},
		"one that acts as a summary moved in first": {
			func() ([]*dom.Node, *dom.Node) {
				page, details := summed(classed)
				opens := classed(dom.Div)
				dom.SetBehaviour(opens, dom.Discloser)
				return append(page, opens), details
			},
			func(n *dom.Node) { n.InsertBefore(dom.NextSibling(n), n.Children()[0]) },
		},
		"one that comes to act as a summary": {
			func() ([]*dom.Node, *dom.Node) { return summed(classed) },
			func(n *dom.Node) { dom.SetBehaviour(n.Children()[1], dom.Discloser) },
		},
		"a part that hides": {
			func() ([]*dom.Node, *dom.Node) {
				part := classed(dom.Div)
				part.Append(classed(dom.Div, "step"))
				return []*dom.Node{part, classed(dom.Div, "before")}, part
			},
			func(n *dom.Node) { n.AddClass("gone") },
		},
	} {
		root := dom.NewElement(dom.HTML)
		page, changed := test.page()
		root.Append(page...)
		tr := cascade.NewUsualTransitions()
		tr.Compute(root, sheets)
		was := numbersOf(root)

		test.change(changed)
		tr.Compute(root, sheets)

		fresh := copied(root)
		cascade.NewUsualTransitions().Compute(fresh, sheets)
		assert.Equal(t, numbersOf(fresh), numbersOf(root), name)
		assert.NotEqual(t, was, numbersOf(root), name)
	}
}
