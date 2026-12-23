package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/style"
)

// customs is an element that is only a table of custom properties, each kept
// as the language keeps a value.
type customs map[string]string

func (c customs) Custom(name string) (any, bool) {
	text, set := c[name]
	if !set {
		return nil, false
	}

	return parsedVar(text), true
}

func (customs) Environment(string) (any, bool) { return nil, false }

func (customs) Attribute(string) (string, bool) { return "", false }

func (customs) SiblingPlace() (int, int) { return 1, 1 }

// lateWidth is the late value of a width declaration.
func lateWidth(t *testing.T, text string) *style.Late[specifiedLength] {
	t.Helper()
	d := declaration(t, text)
	late, isWidth := d.Late().(*style.Late[specifiedLength])
	require.True(t, isWidth, "%s holds a late width", text)

	return late
}

// lengthOf is the specified length text reads as.
func lengthOf(t *testing.T, text string) specifiedLength {
	t.Helper()
	length, ok := readLength(value2(text))
	require.True(t, ok)

	return length
}

func TestALateWidthAnswersForATableOfCustomProperties(t *testing.T) {
	t.Parallel()
	late := lateWidth(t, "width: var(--w)")

	settled, ok := late.For(customs{"--w": "2em"})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "2em"), settled.Specified)
	assert.Equal(t, style.NoKeyword, settled.Keyword)
	assert.Nil(t, settled.Late, "never late again")

	calc, ok := late.For(customs{"--w": "calc(1px + 2%)"})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "calc(1px + 2%)"), calc.Specified)
}

func TestAVariableHoldingAKeywordOfTheCascadeSettlesAsIt(t *testing.T) {
	t.Parallel()
	late := lateWidth(t, "width: var(--w)")

	keywords := map[string]style.Keyword{
		"inherit":      style.Inherit,
		"initial":      style.Initial,
		"unset":        style.Unset,
		"revert":       style.Unset,
		"revert-layer": style.Unset,
	}
	for text, keyword := range keywords {
		settled, ok := late.For(customs{"--w": text})
		require.True(t, ok, text)
		assert.Equal(t, keyword, settled.Keyword, text)
	}
}

func TestAVariableHoldingNothingTakesTheFallbackOrIsInvalid(t *testing.T) {
	t.Parallel()

	_, ok := lateWidth(t, "width: var(--w)").For(customs{})
	assert.False(t, ok, "no fallback: invalid on this element")

	settled, ok := lateWidth(t, "width: var(--w, 3px)").For(customs{})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "3px"), settled.Specified)

	nested, ok := lateWidth(t, "width: var(--w, var(--v, 4px))").For(customs{})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "4px"), nested.Specified)

	set, ok := lateWidth(t, "width: var(--w, 3px)").For(customs{"--w": "5px"})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "5px"), set.Specified, "the fallback stands only for a property not set")
}

func TestAValueThatDoesNotReadAsAWidthIsInvalid(t *testing.T) {
	t.Parallel()
	late := lateWidth(t, "width: var(--w)")

	for _, text := range []string{"red", "1px 2px", "auto auto", "var(--w)"} {
		_, ok := late.For(customs{"--w": text})
		assert.False(t, ok, text)
	}
}

func TestAVariableInsideCalcSettlesThroughIt(t *testing.T) {
	t.Parallel()
	late := lateWidth(t, "width: calc(var(--w) * 2)")

	settled, ok := late.For(customs{"--w": "3px"})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "calc(3px * 2)"), settled.Specified)
}

// A described longhand whose value holds the late functions alone is late
// at parse; a logical side, a custom function or if() keep the token path.
func TestWhichDeclarationsReadThroughVariablesAreLateAtParse(t *testing.T) {
	t.Parallel()

	late := map[string]bool{
		"width: var(--w)":                              true,
		"width: calc(1px + var(--w))":                  true,
		"width: var(--w, var(--v))":                    true,
		"width: calc(attr(data-w type(<length>)) * 2)": false,
		"width: calc(sibling-index() * 10px)":          true,
		"width: calc(env(safe-area-inset-left) + 1px)": true,
		"width: env(titlebar-area-width, var(--w))":    true,
		"width: var(--w) random(--k, 1px, 2px)":        true,
		"width: --double(var(--w))":                    false,
		"width: if(style(--x): 1px; else: var(--w))":   false,
		"inline-size: var(--w)":                        false,
		"padding-left: var(--p)":                       true,
		"padding-inline-start: var(--p)":               false,
		"width: 2em":                                   false,
	}
	for text, isLate := range late {
		d := declaration(t, text)
		if !isLate {
			assert.Nil(t, d.Late(), text)
			continue
		}
		assert.NotNil(t, d.Late(), text)
		_, read := d.Specified()
		assert.False(t, read, "%s: a late value is not what was read at parse", text)
	}
}

// widthsUnder are the widths of the divs with the given ids under sheet.
func widthsUnder(t *testing.T, sheet string, ids ...string) map[string]computed.Length {
	t.Helper()
	sh, warns := Parse("late.css", sheet, Browser())
	require.Empty(t, warns)
	divs := make([]*dom.Node, len(ids))
	for i, id := range ids {
		divs[i] = el(dom.Div, id)
	}
	Compute(page(divs...), []*Sheet{sh})

	widths := map[string]computed.Length{}
	for i, id := range ids {
		widths[id] = styleOf(divs[i]).Size.Width
	}

	return widths
}

func TestPlacingALateWidthComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()

	widths := widthsUnder(t, `
		div { font-size: 10px }
		#a { --w: 2em; width: var(--w) }
		#b { --w: red; width: var(--w) }
		#c { --x: var(--y); --y: var(--x); width: var(--x) }
		#d { width: var(--w, 50%) }
		#e { width: var(--w, initial) }
		#f { --w: 2em; width: calc(var(--w) + 1px) }
	`, "a", "b", "c", "d", "e", "f")

	assert.Equal(t, float32(20), widths["a"].Px, "2em of a 10px font")
	assert.Equal(t, computed.Auto, widths["b"].Kind, "a colour is no width: unset, so auto")
	assert.Equal(t, computed.Auto, widths["c"].Kind, "a cycle leaves the width unset")
	assert.Equal(t, float32(50), widths["d"].Percent, "the fallback")
	assert.Equal(t, computed.Auto, widths["e"].Kind, "initial through the fallback")
	assert.Equal(t, float32(21), widths["f"].Px)
}

func TestInheritThroughAVariableTakesTheParentsWidth(t *testing.T) {
	t.Parallel()
	sh, warns := Parse("late.css", "#p { width: 30px } #k { width: var(--w, inherit) }", Browser())
	require.Empty(t, warns)
	kid := el(dom.Div, "k")
	parent := with(el(dom.Div, "p"), kid)
	Compute(page(parent), []*Sheet{sh})

	assert.Equal(t, float32(30), styleOf(kid).Size.Width.Px)
}

// countingWidth has the late width of the sheet's one width declaration
// count the elements it is settled on.
func countingWidth(t *testing.T, sh *Sheet) *int {
	t.Helper()
	settled := 0
	for r := range sh.Rules {
		for i := range sh.Rules[r].Declarations() {
			d := &sh.Rules[r].Declarations()[i]
			late, isWidth := d.Late().(*style.Late[specifiedLength])
			if !isWidth {
				continue
			}
			settle := late.For
			late.For = func(el style.Element) (style.Value[specifiedLength], bool) {
				settled++
				return settle(el)
			}
		}
	}

	return &settled
}

func TestElementsWithTheSameCustomPropertiesSettleALateWidthOnce(t *testing.T) {
	sh, warns := Parse("late.css", `
		:root { --w: 20px }
		.card { width: var(--w) }
		#own { --w: 10px }
	`, Browser())
	require.Empty(t, warns)
	settled := countingWidth(t, sh)
	cards := []*dom.Node{el(dom.Div, "a", "card"), el(dom.Div, "b", "card"), el(dom.Div, "c", "card")}
	own := el(dom.Div, "own", "card")
	root := page(append(cards, own)...)

	tr := NewTransitions()
	tr.Compute(root, []*Sheet{sh})

	for _, card := range cards {
		assert.Equal(t, float32(20), styleOf(card).Size.Width.Px)
	}
	assert.Equal(t, float32(10), styleOf(own).Size.Width.Px)
	assert.Equal(t, 2, *settled, "once for the three cards alike, once for the one with its own token")
}

func TestSettingACustomPropertyLaterRestylesALateWidth(t *testing.T) {
	sh, warns := Parse("late.css", `
		#d { width: var(--w, 5px) }
		.ten { --w: 10px }
		.twenty { --w: 20px }
	`, Browser())
	require.Empty(t, warns)
	d := el(dom.Div, "d")
	root := page(d)
	tr := NewTransitions()

	tr.Compute(root, []*Sheet{sh})
	assert.Equal(t, float32(5), styleOf(d).Size.Width.Px, "not set: the fallback")

	d.AddClass("ten")
	tr.Compute(root, []*Sheet{sh})
	assert.Equal(t, float32(10), styleOf(d).Size.Width.Px, "set after the first style")

	d.SetAttr("class", "twenty")
	tr.Compute(root, []*Sheet{sh})
	assert.Equal(t, float32(20), styleOf(d).Size.Width.Px, "changed")
}

// A variable may hold what the element answers where the value is used:
// the sibling functions, settled late since the element answers its place,
// and random(), whose key the maths keep and whose number the element gives
// where the width is resolved.
func TestAVariableHoldingElementMathsSettlesLate(t *testing.T) {
	sh, warns := Parse("late.css", `
		.i { --w: calc(sibling-index() * 10px); width: var(--w) }
		.r { --r: random(1px, 100px); width: var(--r) }
	`, Browser())
	require.Empty(t, warns)
	settled := countingWidth(t, sh)
	items := []*dom.Node{el(dom.Div, "a", "i"), el(dom.Div, "b", "i"), el(dom.Div, "c", "i")}
	random := el(dom.Div, "r", "r")
	root := page(append(items, random)...)

	tr := NewTransitions()
	tr.Compute(root, []*Sheet{sh})

	for i, item := range items {
		assert.Equal(t, float32(10*(i+1)), styleOf(item).Size.Width.Px, "sibling %d", i+1)
	}
	assert.Equal(t, computed.Fixed, styleOf(random).Size.Width.Kind, "a random width is a length")
	assert.NotZero(t, styleOf(random).Size.Width.Px)
	assert.LessOrEqual(t, *settled, 4, "asked once an element at most")
	shared := 0
	for _, e := range tr.vars.subs.entries {
		if e.isSettled {
			shared++
		}
	}
	assert.LessOrEqual(t, shared, 1,
		"the siblings' place is kept for no one; the random's key may be, its number is drawn on each element")
}
