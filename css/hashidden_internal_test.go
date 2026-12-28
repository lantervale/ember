package css

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// A change under display: none turns a :has() outside, where nothing under it has a
// style too.
func TestAChangeInAHiddenPartTurnsAHasOutside(t *testing.T) {
	const srcs = `
		.hid { display: none }
		.menu:has(.on) .label { color: #f00 }
		.menu:has(.row > b) .item { color: #f00 }
		.menu:has(.row:hover) { color: #f00 }
		.menu:has(p:empty) > .last { color: #f00 }
		p:has(~ .hid .late) { color: #f00 }
		.menu:has(:is(.above .below)) { padding-left: 3px }`
	red := hex("#f00")

	for _, c := range []struct {
		name   string
		change func(row, inside *dom.Node)
		turned func(p *hiddenPage) bool
	}{
		{
			"a class",
			func(_, inside *dom.Node) { inside.AddClass("on") },
			func(p *hiddenPage) bool { return styleOf(p.label).Color == red },
		},
		{
			"a child",
			func(row, _ *dom.Node) { row.Append(el(dom.B, "")) },
			func(p *hiddenPage) bool { return styleOf(p.item).Color == red },
		},
		{
			"a state",
			func(row, _ *dom.Node) { dom.SetState(row, dom.Hover, true) },
			func(p *hiddenPage) bool { return styleOf(p.menu).Color == red },
		},
		{
			"a text",
			func(_, inside *dom.Node) { inside.Append(dom.NewText("full")) },
			func(p *hiddenPage) bool { return styleOf(p.last).Color != red },
		},
		{
			"a class read before the part",
			func(_, inside *dom.Node) { inside.AddClass("late") },
			func(p *hiddenPage) bool { return styleOf(p.before).Color == red },
		},
		{
			"a class read above another, all of it hidden",
			func(row, _ *dom.Node) { row.AddClass("above") },
			func(p *hiddenPage) bool { return styleOf(p.menu).Padding.Left.Px == 3 },
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := newHiddenPage()
			sheets := []*Sheet{sheet(t, srcs)}
			tr := NewTransitions()
			tr.Compute(p.root, sheets)
			if c.turned(p) {
				t.Fatal("it is turned before the change")
			}

			unstyleHidden(p.root, false)
			c.change(p.row, p.inside)
			tr.Compute(p.root, sheets)

			if !c.turned(p) {
				t.Error("it is not turned by the change")
			}
		})
	}
}

// hiddenPage is a menu holding, after others, a hidden part: .hid > .row > p.below.
type hiddenPage struct {
	root, menu, before, item, label, last *dom.Node
	row, inside                           *dom.Node
}

func newHiddenPage() *hiddenPage {
	p := &hiddenPage{
		root:   dom.NewElement(dom.Div),
		menu:   el(dom.Div, "", "menu"),
		before: el(dom.P, ""),
		item:   el(dom.Span, "", "item"),
		label:  el(dom.Span, "", "label"),
		last:   el(dom.Span, "", "last"),
		row:    el(dom.Div, "", "row"),
		inside: el(dom.P, "", "below"),
	}
	part := el(dom.Div, "", "hid")
	p.before.Append(dom.NewText("before"))
	p.row.Append(p.inside)
	part.Append(p.row)
	p.menu.Append(p.before, p.item, p.label, part, p.last)
	p.root.Append(p.menu)

	return p
}

// unstyleHidden takes from what stands under display: none its style and the notes of
// its changes, as if it had never been styled (hidden: n stands there).
func unstyleHidden(n *dom.Node, hidden bool) {
	data := dom.Data(n)
	below := hidden || !n.IsText() && data.Style.Display == computed.DisplayNone
	if hidden {
		data.Style, data.Shown = nil, nil
		data.Changed, data.StyledState = nil, dom.StateOf(n)
		data.Dirty = dom.DirtyStyle
		data.SetHasAnswers(nil)
	}
	for _, kid := range n.Children() {
		unstyleHidden(kid, below)
	}
}

// The random pages of TestARandomPageUnderHasRestylesAsAFreshPageHas, some of whose
// elements are hidden with all under them unstyled before each step: what shows is styled
// as on a fresh page.
func TestARandomPageWithHiddenPartsRestylesAsAFreshPageHas(t *testing.T) {
	t.Parallel()

	const (
		rounds = 400
		steps  = 12
	)
	for seed := range uint64(rounds) {
		srcs := twoSheetsOf(rand.New(rand.NewPCG(seed, 13)), randomHasSelector)
		srcs = append(srcs, ".hid { display: none }")
		sheets := parsedSheets(t, srcs)
		root := randomPage(rand.New(rand.NewPCG(seed, 15)))
		r := rand.New(rand.NewPCG(seed, 19))
		for _, n := range elements(root)[1:] {
			if r.IntN(5) == 0 {
				n.AddClass("hid")
			}
		}
		tr := NewTransitions()
		tr.Compute(root, sheets)
		log := []string{}
		away := []*dom.Node{}
		for range steps {
			unstyleHidden(root, false)
			for range 1 + r.IntN(3) {
				var said string
				said, away = randomChange(r, root, away)
				log = append(log, said)
			}

			tr.Compute(root, sheets)
			fresh := likeOf(root)
			NewTransitions().Compute(fresh, parsedSheets(t, srcs))
			unstyleHidden(root, false)
			unstyleHidden(fresh, false)
			if unlike := unlikeIn(root, fresh); unlike != "" {
				t.Fatalf("seed %d: %s is styled otherwise than on a fresh page\n%s\n%s",
					seed, unlike, strings.Join(srcs, "\n"), strings.Join(log, "\n"))
			}
		}
	}
}
