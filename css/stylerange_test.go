package css //nolint:testpackage // reads computed styles off dom

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

func TestAStyleQueryComparesValues(t *testing.T) {
	cases := []struct {
		query string
		holds bool
	}{
		{"5 > 3", true}, {"0 = 0", true}, {"0 = 0px", true}, {"0 = 0%", false}, {"0 = 0deg", false},
		{"0 < 3px", true}, {"5 > 3 !invalid", false}, {"5 !invalid > 3", false}, {"5.5 > 3.3", true},
		{"1em > 1px", true}, {"7px > 3px", true}, {"3px > 3px", false}, {"3turn > 3deg", true},
		{"3turn <= 3deg", false}, {"3% >= 3%", true}, {"3s > 3ms", true}, {"5 >= calc(3 + 1)", true},
		{"--x <= 3", true}, {"--x >= --y", true}, {"--len > 3px", true}, {"--x > 3px", false},
		{"--pct > 3%", true}, {"--ang < 1turn", true}, {"--t <= 1000ms", true}, {"var(--t) <= 1000ms", true},
		{"--x + 1 >= --y", false}, {"calc(--x + 1) >= --y", false}, {"calc(var(--x) + 1) >= --y", true},
		{"1 < --x < 5", true}, {"1 < --x > 5", false},
		{"--x = initial", false},
		{"not (--none)", true}, {"not (--x: 3)", false}, {"(--x: 3) and (--len: 11px)", true},
		{"(--x: 3) and (--y: 4)", false}, {"(--x: 4) or (--y)", true}, {"(--x) and (--y) and (--none)", false},
		{"(--x: 3) and ((not (--y: 3)) or (--pct > 3%))", true}, {"(--x > 2) and (not (--none))", true},
		{"(--x) and (--y) or (--t)", false}, {"not --none", false}, {"((--x: 3))", true},
		{"--none > 1", false}, {"color: green", false}, {"--x!", false},
	}
	var decls string
	for i, c := range cases {
		decls += fmt.Sprintf("--q%02d: if(style(%s): yes; else: no);\n", i, c.query)
	}
	s := sheet(t, "div { font-size: 16px; --x: 3; --y: 3; --len: 11px; --pct: 5%; --ang: 1deg; --t: 1s;\n"+decls+"}")
	d := el(dom.Div, "")
	Compute(page(d), []*Sheet{s})
	for i, c := range cases {
		want := "no"
		if c.holds {
			want = "yes"
		}
		assert.Equal(t, want, customTextOf(styleOf(d), fmt.Sprintf("--q%02d", i)), "style(%s)", c.query)
	}
}

func TestAStyleQueryCountsTheSiblings(t *testing.T) {
	sheets := []*Sheet{sheet(t, `p {
  --len: calc(10px * sibling-index());
  --second: if(style(sibling-index() = 2): yes; else: no);
  --even: if(style(mod(sibling-index(), 2) = 0): yes; else: no);
  --own: if(style(--len = calc(10px * sibling-index())): yes; else: no);
  --three: if(style(sibling-count() = 3): yes; else: no);
}`)}
	kids := []*dom.Node{el(dom.P, ""), el(dom.P, ""), el(dom.P, "")}
	Compute(page(with(el(dom.Div, ""), kids...)), sheets)

	for i, want := range []map[string]string{
		{"--second": "no", "--even": "no", "--own": "yes", "--three": "yes"},
		{"--second": "yes", "--even": "yes", "--own": "yes", "--three": "yes"},
		{"--second": "no", "--even": "no", "--own": "yes", "--three": "yes"},
	} {
		for name, answer := range want {
			assert.Equal(t, answer, customTextOf(styleOf(kids[i]), name), "%s of child %d", name, i+1)
		}
	}
}

func TestAContainerStyleQueryComparesValues(t *testing.T) {
	var kids []*dom.Node
	for i := range 6 {
		kids = append(kids, el(dom.P, "", "r"+string(rune('a'+i))))
	}
	card := el(dom.Div, "card")
	card.SetAttr("style", "container-name: card; font-size: 16px; --x: 3; --y: 4; --len: 11px")
	root := page(with(card, kids...))
	sheets := []*Sheet{sheet(t, `
p { width: 1px; }
@container style(--x >= 3) { .ra { width: 11px; } }
@container style(--len > 3px) { .rb { width: 12px; } }
@container style(3 <= --x) { .rc { width: 13px; } }
@container style(--x > 3px) { .rd { width: 14px; } }
@container style(1em > 1px) { .re { width: 15px; } }
@container style(calc(var(--x) + 1) >= --y) { .rf { width: 16px; } }
`)}
	tr := NewTransitions()
	tr.Compute(root, sheets)
	requery(tr, root, sheets, boxes{})
	want := []float32{11, 12, 13, 1, 15, 16}
	for i, k := range kids {
		assert.Equal(t, want[i], styleOf(k).Size.Width.Px, dom.ClassNames(k)[0])
	}
}
