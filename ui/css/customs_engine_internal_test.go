package css

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// typedCustoms is a customs worker of the tests' own: a custom property's value
// is what its declaration's Source holds, a typed value, so nothing is parsed
// and no language stands in.
type typedCustoms struct{}

func (typedCustoms) declared(
	_ answers,
	decls []*Declaration,
	_ fontDeclarations,
	inherited computed.Customs,
) (computed.Customs, fontReads) {
	edit := inherited.Edit(len(decls))
	for _, d := range decls {
		edit.Set(d.Name(), computed.Custom{Value: d.Source()})
	}

	return edit.Customs(), fontReads{}
}

// withTypedCustoms has the customs worked out by typedCustoms for the test.
func withTypedCustoms(t *testing.T) {
	t.Helper()
	was := customsWorkerPlug
	customsWorkerPlug = typedCustoms{}
	t.Cleanup(func() { customsWorkerPlug = was })
}

// custom is a custom property's declaration whose value is the typed value.
func custom(name string, value any) rules.Declaration {
	return rules.NewDeclaration(rules.Parts{Name: name, Source: value})
}

// lateCustomSize is a size read from the element's custom property name as it
// stands, invalid where it is unset or no size.
func lateCustomSize(name string) *style.Late[style.Size] {
	return &style.Late[style.Size]{
		For: func(el style.Element) (style.Value[style.Size], bool) {
			on, asks := el.(answers)
			if !asks {
				return style.Value[style.Size]{}, false
			}
			held, set := on.settledCustom(name)
			if !set {
				return style.Value[style.Size]{}, false
			}
			size, isSize := held.Value.(style.Size)

			return style.Value[style.Size]{Specified: size}, isSize
		},
	}
}

// lateCustomColor is a colour read from the element's custom property name.
func lateCustomColor(name string) *style.Late[style.AnyColor] {
	return &style.Late[style.AnyColor]{
		For: func(el style.Element) (style.Value[style.AnyColor], bool) {
			on, asks := el.(answers)
			if !asks {
				return style.Value[style.AnyColor]{}, false
			}
			held, set := on.settledCustom(name)
			if !set {
				return style.Value[style.AnyColor]{}, false
			}
			colour, isColour := held.Value.(style.AnyColor)

			return style.Value[style.AnyColor]{Specified: colour}, isColour
		},
	}
}

// The shared custom property maps give every element the custom properties
// computing its own does, and the values read from them: items alike under one
// list, one of them reading the element itself, the list's tone changed.
func TestSharedCustomPropertyMapsComputeTheSameValues(t *testing.T) {
	withTypedCustoms(t)
	twoWays(t, &varsCacheOff, "the custom property maps shared and not",
		func(*testing.T) (*dom.Node, []*rules.Sheet, func(*Transitions)) {
			items := make([]*dom.Node, 0, 4)
			for range 4 {
				items = append(items, with(el(dom.Li, "", "item"), dom.NewText("x")))
			}
			items[2].AddClass("read")
			list := with(el(dom.Ul, "list"), items...)
			root := page(list)
			sheet, _ := SheetOf("customs",
				style.Rule(selector.ID("list"),
					custom("--base", style.Px(4)),
					custom("--tone", style.Hex("#f00"))),
				style.Rule(selector.Class("item"),
					custom("--step", style.Px(8)),
					style.Padding(lateCustomSize("--step")),
					style.Width(lateCustomSize("--base")),
					style.Border(style.Px(1), style.BorderSolid, lateCustomColor("--tone"))),
				style.Rule(selector.Class("read"),
					custom("--base", style.Px(12))),
				style.Rule(selector.ID("list").Class("on").Descendant(selector.Class("item")),
					custom("--tone", style.Hex("#0f0"))),
			)
			sheets := []*rules.Sheet{sheet}

			return root, sheets, func(tr *Transitions) {
				list.AddClass("on")
				tr.Compute(root, sheets)
			}
		})
}

// The typed customs and the late values reading them are alive: an item reads
// the list's base width and step padding, the reading item its own base, and
// the tone follows the list's class.
func TestTypedCustomsAreReadByTheLateValues(t *testing.T) {
	withTypedCustoms(t)
	item := with(el(dom.Li, "", "item"), dom.NewText("x"))
	reading := with(el(dom.Li, "", "item", "read"), dom.NewText("y"))
	list := with(el(dom.Ul, "list"), item, reading)
	root := page(list)
	sheet, _ := SheetOf("customs",
		style.Rule(selector.ID("list"), custom("--base", style.Px(4)), custom("--tone", style.Hex("#f00"))),
		style.Rule(selector.Class("item"),
			custom("--step", style.Px(8)),
			style.Padding(lateCustomSize("--step")),
			style.Width(lateCustomSize("--base")),
			style.Border(style.Px(1), style.BorderSolid, lateCustomColor("--tone"))),
		style.Rule(selector.Class("read"), custom("--base", style.Px(12))),
		style.Rule(selector.ID("list").Class("on").Descendant(selector.Class("item")), custom("--tone", style.Hex("#0f0"))),
	)
	sheets := []*rules.Sheet{sheet}
	tr := NewTransitions()
	tr.Compute(root, sheets)

	if w := styleOf(item).Size.Width; w != computed.Px(4) {
		t.Errorf("the item's width is %v, want the list's base of 4px", w)
	}
	if w := styleOf(reading).Size.Width; w != computed.Px(12) {
		t.Errorf("the reading item's width is %v, want its own base of 12px", w)
	}
	if p := styleOf(item).Padding.Top; p != computed.Px(8) {
		t.Errorf("the item's padding is %v, want the step of 8px", p)
	}
	srgbNear(t, "the item's border, the list's tone", styleOf(item).BorderColor.Top, [4]float32{1, 0, 0, 1})

	list.AddClass("on")
	tr.Compute(root, sheets)

	srgbNear(t, "the item's border after the change, the new tone", styleOf(item).BorderColor.Top, [4]float32{0, 1, 0, 1})
}
