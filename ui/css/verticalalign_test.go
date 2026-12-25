package css //nolint:testpackage // uses the unexported test helpers (sheet, page) and reads computed styles off dom

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestVerticalAlignIsAKeywordALengthOrAPercentage(t *testing.T) {
	type want struct {
		at    computed.VerticalAlign
		shift computed.Length
	}
	wants := map[string]want{
		"baseline": {at: computed.AlignBaselineText}, "sub": {at: computed.AlignSub}, "super": {at: computed.AlignSuper},
		"text-top": {at: computed.AlignTextTop}, "text-bottom": {at: computed.AlignTextBottom},
		"middle": {at: computed.AlignMiddle}, "top": {at: computed.AlignTop}, "bottom": {at: computed.AlignBottom},
		"7px":    {at: computed.AlignLength, shift: computed.Length{Kind: computed.Fixed, Px: 7}},
		"-0.5em": {at: computed.AlignLength, shift: computed.Length{Kind: computed.Fixed, Px: -10}},
		"50%":    {at: computed.AlignLength, shift: computed.Length{Kind: computed.Fixed, Percent: 50, IsPercent: true}},
		"calc(25% + 2px)": {
			at: computed.AlignLength, shift: computed.Length{Kind: computed.Fixed, Px: 2, Percent: 25, IsPercent: true},
		},
		"0":       {at: computed.AlignLength, shift: computed.Length{Kind: computed.Fixed}},
		"inherit": {at: computed.AlignMiddle},
	}
	for value, w := range wants {
		kid := el(dom.Span, "kid")
		parent := with(el(dom.P, "parent"), kid)
		cascade.Compute(page(parent), []*Sheet{sheet(t, `p { font-size: 20px; vertical-align: middle; }
span { vertical-align: `+value+`; }`)})
		got := styleOf(kid)
		if got.VerticalAlign != w.at || got.VerticalShift != w.shift {
			t.Errorf("%s: %v %+v, want %v %+v", value, got.VerticalAlign, got.VerticalShift, w.at, w.shift)
		}
	}
}

func TestVerticalAlignIsNotInheritedButACellTakesItsRows(t *testing.T) {
	span := el(dom.Span, "s")
	cell, head, lone := el(dom.Td, "cell"), el(dom.Th, "head"), el(dom.Td, "lone")
	top := with(el(dom.Tr, "top"), cell)
	group := with(el(dom.Thead, "group"), with(el(dom.Tr, "in"), head))
	table := with(el(dom.Table, "t"), with(dom.NewElement(dom.Tbody), top), group, with(el(dom.Tr, "bare"), lone))
	cascade.Compute(page(with(el(dom.P, "p"), span), table), []*Sheet{sheet(t, `
p { vertical-align: top; }
#top { vertical-align: top; }
#group { vertical-align: bottom; }
`)})
	if got := styleOf(span).VerticalAlign; got != computed.AlignBaselineText {
		t.Errorf("a span under a top-aligned block: %v", got)
	}
	for n, want := range map[*dom.Node]computed.VerticalAlign{
		cell: computed.AlignTop, head: computed.AlignBottom, lone: computed.AlignMiddle,
	} {
		if got := styleOf(n).VerticalAlign; got != want {
			t.Errorf("%v: %v, want %v", n.Tag(), got, want)
		}
	}
}

func TestACellFollowsItsRowsVerticalAlignAsItChanges(t *testing.T) {
	cell := el(dom.Td, "cell")
	row := with(el(dom.Tr, "row"), cell)
	root := page(with(el(dom.Table, "t"), with(dom.NewElement(dom.Tbody), row)))
	sheets := []*Sheet{sheet(t, `.up { vertical-align: top; }`)}
	cascade.Compute(root, sheets)
	if got := styleOf(cell).VerticalAlign; got != computed.AlignMiddle {
		t.Fatalf("before: %v", got)
	}
	row.SetAttr("class", "up")
	cascade.Compute(root, sheets)
	if got := styleOf(cell).VerticalAlign; got != computed.AlignTop {
		t.Errorf("after: %v", got)
	}
}
