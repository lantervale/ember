package css

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/dom"
)

func TestANameReadAboveRestylesOnlyWhereTheOtherNamesAre(t *testing.T) {
	const rows = 300
	for _, c := range []struct {
		name, src string
		change    func(root, menu *dom.Node)
		want      int
	}{
		{
			"the other name is nowhere",
			".absent .on :not(.x) { color: #f00 }",
			func(_, menu *dom.Node) { menu.AddClass("on") },
			1,
		},
		{
			"one of two selectors has all it needs",
			".absent .on .item { color: #f00 } .menu.on .label { color: #f00 }",
			func(_, menu *dom.Node) { menu.AddClass("on") },
			1 + rows,
		},
		{
			"the other name is the one just lost",
			".menu .on .label { color: #f00 } .menu.on .label { color: #f00 }",
			func(_, menu *dom.Node) { menu.AddClass("on"); menu.RemoveClass("menu") },
			1 + rows,
		},
		{
			"a selector that needs none beside it",
			".absent .on .label { color: #f00 } .on .label { color: #f00 }",
			func(_, menu *dom.Node) { menu.AddClass("on") },
			1 + rows,
		},
	} {
		root, menu := wide(rows)
		tr := NewTransitions()
		sheets := []*Sheet{sheet(t, c.src)}
		tr.Compute(root, sheets)

		got := restyledBy(tr, root, sheets, func() { c.change(root, menu) })
		if got != c.want {
			t.Errorf("%s: %d elements restyled, want %d", c.name, got, c.want)
		}
	}
}

// Two names of one selector lost at once, on one element or on two, still unstyle what it
// styled: neither may be asked for as if only the other had gone.
func TestTwoNamesLostAtOnceUnstyleWhatTheyStyled(t *testing.T) {
	red := hex("#f00")
	for name, lose := range map[string]func(root, menu *dom.Node){
		"on one element": func(_, menu *dom.Node) { menu.RemoveClass("a"); menu.RemoveClass("b") },
		"on two":         func(root, menu *dom.Node) { root.RemoveClass("a"); menu.RemoveClass("b") },
		"a class and an id": func(root, menu *dom.Node) {
			root.RemoveClass("a")
			menu.RemoveAttr("id")
		},
	} {
		root, menu := wide(3)
		root.AddClass("a")
		menu.AddClass("a")
		menu.AddClass("b")
		menu.SetAttr("id", "m")
		src := map[string]string{
			"on one element":    ".a.b .label { color: #f00 }",
			"on two":            "div.a .b .label, :root.a .b .label { color: #f00 }",
			"a class and an id": ":root.a #m .label { color: #f00 }",
		}[name]
		sheets := []*Sheet{sheet(t, src)}
		tr := NewTransitions()
		tr.Compute(root, sheets)
		label := menu.Children()[1].Children()[1]
		if styleOf(label).Color != red {
			t.Fatalf("%s: the label is not red to start with", name)
		}

		lose(root, menu)
		tr.Compute(root, sheets)

		if styleOf(label).Color == red {
			t.Errorf("%s: the label is still red", name)
		}
	}
}

// A random page under selectors that name several ancestors, changed one step at a time,
// is styled as a page of that shape styled for the first time.
func TestARandomPageUnderNamedAncestorsRestylesAsAFreshPage(t *testing.T) {
	t.Parallel()

	restylesAsFresh(t, randomAncestorsSelector)
}

func randomAncestorsSelector(r *rand.Rand) string {
	class := func() string { return "." + randomClass(r) }
	compound := func() string {
		return []string{
			class(),
			class(),
			class() + class(),
			"div",
			":is(" + class() + ", " + class() + " p)",
			":not(" + class() + ")",
			class() + ":hover",
			class() + ":has(" + class() + ")",
		}[r.IntN(8)]
	}

	var src strings.Builder
	for range 1 + r.IntN(3) {
		src.WriteString(compound())
		src.WriteString([]string{" ", " ", " ", " > ", " + ", " ~ "}[r.IntN(6)])
	}
	src.WriteString([]string{class(), "p", "span", ":not(" + class() + ")", ":is(" + class() + ", b)"}[r.IntN(5)])

	return src.String()
}
