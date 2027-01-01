package css

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/selectors"
)

// restyledBy is how many elements tr works out of root for change.
func restyledBy(tr *cascade.Transitions, root *dom.Node, sheets []*Sheet, change func()) int {
	was := tr.Restyled()
	change()
	tr.Compute(root, sheets)

	return tr.Restyled() - was
}

func TestAHasWhoseAnswerStaysRestylesNothing(t *testing.T) {
	const rows = 300
	// own is the element changed, or the child added
	const own = 1
	for _, c := range []struct {
		name, src string
		change    func(menu *dom.Node)
		want      int
	}{
		{
			"no before and after a child is added",
			".menu:has(.nope) .label { color: #f00 }",
			func(menu *dom.Node) { menu.Children()[7].Children()[0].Append(el(dom.B, "")) },
			own,
		},
		{
			"yes before and after a class moves",
			".menu:has(.item) .label { color: #f00 }",
			func(menu *dom.Node) { menu.Children()[7].Children()[0].RemoveClass("item") },
			own,
		},
		{
			"asked of nothing, as no element is its subject",
			".menu:has(.on) .nothing { color: #f00 }",
			func(menu *dom.Node) { menu.Children()[7].Children()[0].AddClass("on") },
			own,
		},
		{
			"beside one whose subjects are not on the page",
			".menu:has(.nope) .label { color: #f00 } .absent:has(.nope) .item { color: #00f }",
			func(menu *dom.Node) { menu.Children()[7].Children()[0].AddClass("on") },
			own,
		},
		{
			"turned",
			".menu:has(.on) .label { background-color: #f00 }",
			func(menu *dom.Node) { menu.Children()[7].Children()[0].AddClass("on") },
			own + 1 + rows,
		},
	} {
		root, menu := wide(rows)
		tr := NewTransitions()
		sheets := []*Sheet{sheet(t, c.src)}
		tr.Compute(root, sheets)

		got := restyledBy(tr, root, sheets, func() { c.change(menu) })
		if got != c.want {
			t.Errorf("%s: %d elements restyled, want %d", c.name, got, c.want)
		}
	}
}

// A random page under random :has() rules, changed one step at a time, is styled after
// each as a page of that shape styled for the first time is: whatever answers a restyle
// remembers, no turn of one is missed.
func TestARandomPageUnderHasRestylesAsAFreshPageHas(t *testing.T) {
	t.Parallel()

	restylesAsFresh(t, randomHasSelector)
}

// restylesAsFresh changes random pages one step at a time under rules of random selectors
// and compares each, once restyled, with a page of its shape styled for the first time.
func restylesAsFresh(t *testing.T, selector func(r *rand.Rand) string) {
	t.Helper()
	const (
		rounds = 400
		steps  = 12
	)
	turned, still := 0, 0
	for seed := range uint64(rounds) {
		srcs := twoSheetsOf(rand.New(rand.NewPCG(seed, 3)), selector)
		sheets := parsedSheets(t, srcs)
		root := randomPage(rand.New(rand.NewPCG(seed, 5)))
		tr := NewTransitions()
		tr.Compute(root, sheets)
		log := []string{}
		away := []*dom.Node{}
		r := rand.New(rand.NewPCG(seed, 9))
		for range steps {
			for range 1 + r.IntN(3) {
				var said string
				said, away = randomChange(r, root, away)
				log = append(log, said)
			}
			if r.IntN(6) == 0 {
				srcs[1] = twoSheetsOf(r, selector)[1]
				sheets = []*Sheet{sheets[0], parsedSheets(t, srcs)[1]}
				log = append(log, "another second sheet")
			}

			restyled := restyledBy(tr, root, sheets, func() {})
			fresh := likeOf(root)
			NewTransitions().Compute(fresh, parsedSheets(t, srcs))
			if unlike := unlikeIn(root, fresh); unlike != "" {
				t.Fatalf("seed %d: %s is styled otherwise than on a fresh page\n%s\n%s",
					seed, unlike, strings.Join(srcs, "\n"), strings.Join(log, "\n"))
			}
			if restyled > len(elements(root))/2 {
				turned++
			} else {
				still++
			}
		}
	}
	if turned < rounds || still < rounds {
		t.Errorf("%d steps restyled most of the page and %d little of it: one of the two is tried too little", turned, still)
	}
}

func parsedSheets(t *testing.T, srcs []string) []*Sheet {
	t.Helper()
	out := make([]*Sheet, 0, len(srcs))
	for _, src := range srcs {
		s, warns := Parse("t.css", src, Browser())
		if len(warns) > 0 {
			t.Fatalf("%s: %s", src, warnings(warns))
		}
		out = append(out, s)
	}

	return out
}

// likeOf is a new tree of the shape of n, its elements of the same ids, classes and states, and
// the root of a page where n is one.
func likeOf(n *dom.Node) *dom.Node {
	if n.IsText() {
		return dom.NewText(n.Text())
	}
	like := el(dom.TagOf(n), n.ID(), dom.ClassNames(n)...)
	dom.SetState(like, dom.Hover, dom.StateOf(n).Has(dom.Hover))
	for _, kid := range n.Children() {
		like.Append(likeOf(kid))
	}
	if dom.IsPageRoot(n) {
		topOf(like)
	}

	return like
}

// unlikeIn names the first element of root whose style is not the one of its like in
// fresh, "" for none.
func unlikeIn(root, fresh *dom.Node) string {
	got, want := elements(root), elements(fresh)
	for i := range want {
		if !dom.Data(got[i]).Style.Equal(dom.Data(want[i]).Style) {
			return fmt.Sprintf("%s#%s.%v", got[i].TagName(), got[i].ID(), dom.ClassNames(got[i]))
		}
	}

	return ""
}

// randomChange makes one change under root and says which: a class or a state moved, an
// element taken out, put back or moved. away are the elements out of the page.
func randomChange(r *rand.Rand, root *dom.Node, away []*dom.Node) (string, []*dom.Node) {
	all := elements(root)[1:]
	n := all[r.IntN(len(all))]
	if r.IntN(12) == 0 {
		n = root
	}
	switch kind := r.IntN(8); {
	case kind < 3:
		class := randomClass(r)
		if n.HasClass(class) {
			n.RemoveClass(class)
			return n.ID() + " loses " + class, away
		}
		n.AddClass(class)
		return n.ID() + " gets " + class, away
	case kind == 3:
		on := !dom.StateOf(n).Has(dom.Hover)
		dom.SetState(n, dom.Hover, on)
		return fmt.Sprintf("%s hovered %v", n.ID(), on), away
	case kind == 4 && len(away) > 0:
		back := away[len(away)-1]
		n.Append(back)
		return back.ID() + " back into " + n.ID(), away[:len(away)-1]
	case kind == 5 && len(away) > 0:
		out := away[len(away)-1]
		class := randomClass(r)
		out.AddClass(class)
		return out.ID() + " out of the page gets " + class, away
	case kind < 7 && n != root && n.Parent() != root && len(all) > 12:
		n.Remove()
		return n.ID() + " out", append(away, n)
	default:
		added := el(dom.Span, "", randomClass(r))
		n.Append(added)
		return "a span into " + n.ID(), away
	}
}

// twoSheetsOf are two sheets of rules of random selectors.
func twoSheetsOf(r *rand.Rand, selector func(r *rand.Rand) string) []string {
	srcs := make([]string, 0, 2)
	for range 2 {
		var src strings.Builder
		for range 1 + r.IntN(3) {
			fmt.Fprintf(&src, "%s { %s: %dpx }\n", selector(r),
				[]string{"margin-top", "padding-left", "text-indent"}[r.IntN(3)], 1+r.IntN(9))
		}
		srcs = append(srcs, src.String())
	}

	return srcs
}

func randomHasSelector(r *rand.Rand) string {
	simple := func() string {
		class := "." + randomClass(r)
		other := "." + randomClass(r)

		return []string{class, other, ":hover", "p", "span:not(" + class + ")"}[r.IntN(5)]
	}
	inner := simple()
	switch r.IntN(7) {
	case 0:
		inner = "> " + inner
	case 1:
		inner = "+ " + inner
	case 2:
		inner = "~ " + simple() + " " + inner
	case 3:
		inner = ":is(" + simple() + " " + inner + ")"
	case 4:
		inner = simple() + " > " + inner
	case 5:
		inner += ":last-child"
	}
	has := ":has(" + inner + ")"
	if r.IntN(4) == 0 {
		has = ":not(" + has + ")"
	}
	anchor := []string{"." + randomClass(r), ":root", "div", ""}[r.IntN(4)] + has
	if r.IntN(5) == 0 {
		anchor += ":has(" + simple() + ")"
	}
	switch r.IntN(6) {
	case 0:
		return anchor
	case 1:
		return anchor + " + " + simple()
	case 2:
		return anchor + " ~ " + simple() + " " + simple()
	case 3:
		return ":is(" + anchor + " " + simple() + ", .none) " + simple()
	default:
		return anchor + " " + simple()
	}
}

// A sheet dropped takes with it the answers to its :has(), which would hold it in memory.
func TestASheetDroppedTakesItsHasAnswersWithIt(t *testing.T) {
	root, menu := wide(3)
	tr := NewTransitions()
	kept := sheet(t, ".menu:has(.item) .label { color: #f00 }")
	dropped := sheet(t, ".menu:has(.label) .item { color: #00f }")
	tr.Compute(root, []*Sheet{kept, dropped})
	both := selectors.AnswersKept(menu)

	tr.Compute(root, []*Sheet{kept})

	if left := selectors.AnswersKept(menu); both != 2 || left != 1 {
		t.Errorf("the menu keeps %d answers then %d, want 2 then 1", both, left)
	}
}

func TestPagesRestyledAtOnceKeepEachItsAnswers(t *testing.T) {
	const pages = 8
	red := hex("#f00")
	var done sync.WaitGroup
	for range pages {
		done.Go(func() {
			root, menu := wide(20)
			label := menu.Children()[3].Children()[1]
			item := menu.Children()[7].Children()[0]
			sheets := []*Sheet{sheet(t, ".menu:has(.on) .label { color: #f00 }")}
			tr := NewTransitions()
			tr.Compute(root, sheets)
			for step := range 200 {
				on := step%2 == 0
				if on {
					item.AddClass("on")
				} else {
					item.RemoveClass("on")
				}
				tr.Compute(root, sheets)
				if got := styleOf(label).Color == red; got != on {
					t.Errorf("step %d: the label is red %v, want %v", step, got, on)
					return
				}
			}
		})
	}
	done.Wait()
}
