package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// itemUnder is the width of an element of class item, in a parent 300px wide,
// under sheet.
func itemUnder(t *testing.T, sheet *css.Sheet) computed.Length {
	t.Helper()
	parent := dom.NewElement(dom.Div)
	parent.SetID("parent")
	item := dom.NewElement(dom.Div)
	item.AddClass("item")
	parent.Append(item)

	agent, warns := css.Parse("agent.css", "#parent { width: 300px }")
	require.Empty(t, warns)
	cascade.Compute(parent, []*css.Sheet{agent, sheet})

	return dom.Data(item).Style.Size.Width
}

func TestARuleWrittenInGoStylesAsItsTextDoes(t *testing.T) {
	t.Parallel()
	item := selector.Class("item")

	for text, rule := range map[string]style.Ruleset{
		".item { width: 120px }":           style.Rule(item, style.Width(style.Px(120))),
		".item { width: 2em }":             style.Rule(item, style.Width(style.Em(2))),
		".item { width: 2rem }":            style.Rule(item, style.Width(style.Rem(2))),
		".item { width: 50% }":             style.Rule(item, style.Width(style.Percent(50))),
		".item { width: auto }":            style.Rule(item, style.Width(style.Auto)),
		".item { width: min-content }":     style.Rule(item, style.Width(style.MinContent)),
		".item { width: max-content }":     style.Rule(item, style.Width(style.MaxContent)),
		".item { width: fit-content }":     style.Rule(item, style.Width(style.FitContent)),
		".item { width: stretch }":         style.Rule(item, style.Width(style.Stretch)),
		".item { width: inherit }":         style.Rule(item, style.Width(style.Inherit)),
		".item { width: initial }":         style.Rule(item, style.Width(style.Initial)),
		".item { width: unset }":           style.Rule(item, style.Width(style.Unset)),
		".none, .item { width: 7px }":      style.Rule(selector.Class("none"), style.Width(style.Px(7))).Also(item),
		".item { width: 1px; width: 2px }": style.Rule(item, style.Width(style.Px(1)), style.Width(style.Px(2))),
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			written, warns := css.Parse("item.css", text)
			require.Empty(t, warns)

			typed, warns := cascade.SheetOf("item", rule)
			require.Empty(t, warns)

			assert.Equal(t, itemUnder(t, written), itemUnder(t, typed))
		})
	}
}

// lateWidth is a width settled to value on every element, or invalid there.
func lateWidth(value style.Value[style.Size], valid bool) style.Declaration {
	return style.Width(&style.Late[style.Size]{
		For: func(style.Element) (style.Value[style.Size], bool) { return value, valid },
	})
}

func TestALateWidthWrittenInGoIsSettledOnTheElement(t *testing.T) {
	t.Parallel()
	item := selector.Class("item")

	for name, c := range map[string]struct {
		late style.Declaration
		as   style.Declaration
	}{
		"a size":    {lateWidth(style.Value[style.Size]{Specified: style.Em(2)}, true), style.Width(style.Em(2))},
		"a keyword": {lateWidth(style.Value[style.Size]{Keyword: style.Inherit}, true), style.Width(style.Inherit)},
		"invalid":   {lateWidth(style.Value[style.Size]{}, false), style.Width(style.Unset)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			late, warns := cascade.SheetOf("late", style.Rule(item, c.late))
			require.Empty(t, warns)
			plain, warns := cascade.SheetOf("plain", style.Rule(item, c.as))
			require.Empty(t, warns)

			assert.Equal(t, itemUnder(t, plain), itemUnder(t, late))
		})
	}
}

func TestARevertedWidthWrittenInGoIsTheUserAgents(t *testing.T) {
	t.Parallel()
	dialog := selector.Tag("dialog")
	wide := style.Rule(dialog, style.Width(style.Px(8)))
	reverted := style.Rule(dialog, style.Width(style.Revert))

	set, warns := cascade.SheetOf("author", wide)
	require.Empty(t, warns)
	undone, warns := cascade.SheetOf("author", wide, reverted)
	require.Empty(t, warns)

	assert.Equal(t, computed.Fixed, dialogUnder(set).Kind)
	assert.Equal(t, computed.FitContent, dialogUnder(undone).Kind, "what the default sheet gives a dialog")
}

// dialogUnder is the width of a dialog under sheet.
func dialogUnder(sheet *css.Sheet) computed.Length {
	root := dom.NewElement(dom.Div)
	dialog := dom.NewElement(dom.Dialog)
	root.Append(dialog)
	cascade.Compute(root, []*css.Sheet{sheet})

	return dom.Data(dialog).Style.Size.Width
}

func TestAPropertyThePseudoElementDoesNotTakeIsDroppedWithTheParsersWarning(t *testing.T) {
	t.Parallel()
	placeholder := selector.Any().Placeholder()
	rule := style.Rule(placeholder, style.Width(style.Px(1)))
	_, wanted := css.Parse("item", "::placeholder { width: 1px }")
	require.Len(t, wanted, 1)

	sheet, warns := cascade.SheetOf("item", rule)

	require.Len(t, warns, 1)
	assert.Equal(t, wanted[0].Msg, warns[0].Msg)
	assert.Empty(t, sheet.Rules[0].Declarations())
	assert.Len(t, rule.Declarations(), 1, "the rule given is left as it was")
}

func TestAPropertyOneOfTheSelectorsTakesIsKept(t *testing.T) {
	t.Parallel()
	rule := style.Rule(selector.Any().Placeholder(), style.Width(style.Px(9))).Also(selector.Class("item"))

	sheet, warns := cascade.SheetOf("item", rule)

	assert.Empty(t, warns)
	assert.Equal(t, float32(9), itemUnder(t, sheet).Px)
}

// selectUnder is the width of a select of class wide under the text author and
// given.
func selectUnder(t *testing.T, author string, given ...style.Ruleset) float32 {
	t.Helper()
	root := dom.NewElement(dom.Div)
	control := dom.NewElement(dom.Select)
	control.AddClass("wide")
	root.Append(control)

	typed, warns := cascade.SheetOf("look", given...)
	require.Empty(t, warns)
	own, warns := css.Parse("author.css", author, css.Browser())
	require.Empty(t, warns)
	cascade.Compute(root, []*css.Sheet{typed, own})

	return dom.Data(control).Style.Size.Width.Px
}

func TestARuleHoldsWhileTheControlHasItsLook(t *testing.T) {
	t.Parallel()
	rule := style.Rule(selector.Tag("select"), style.Width(style.Px(5)))
	native := rule.While(style.NativeLook)
	base := rule.While(style.BaseSelectLook)

	assert.Equal(t, float32(5), selectUnder(t, "", native))
	assert.Equal(t, float32(0), selectUnder(t, "select { appearance: none }", native))
	assert.Equal(t, float32(0), selectUnder(t, "", base))
	assert.Equal(t, float32(5), selectUnder(t, "select { appearance: base-select }", base))
	assert.Equal(t, float32(5), selectUnder(t, "select { appearance: none }", rule), "a rule without While always holds")
}

// A look weighs a class, as :-ember-native and :-ember-base-select do in a text.
func TestARuleOfALookWeighsAClassMore(t *testing.T) {
	t.Parallel()
	control := selector.Tag("select")
	plain := style.Rule(control, style.Width(style.Px(20)))
	ofClass := style.Rule(control.Class("wide"), style.Width(style.Px(30)))
	native := style.Rule(control, style.Width(style.Px(10))).While(style.NativeLook)
	base := style.Rule(control, style.Width(style.Px(10))).While(style.BaseSelectLook)

	assert.Equal(t, float32(10), selectUnder(t, "", native, plain))
	assert.Equal(t, float32(10), selectUnder(t, "select { appearance: base-select }", base, plain))
	assert.Equal(t, float32(30), selectUnder(t, "", native, ofClass), "as much as a class, so the later wins")
	assert.Equal(t, float32(10), selectUnder(t, "", ofClass, native))
}
