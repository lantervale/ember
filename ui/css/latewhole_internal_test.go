package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

const askingSheet = `
@property --typed { syntax: "<length>"; inherits: true; initial-value: 4px }
@function --twice(--n) { result: calc(var(--n) * 2) }
@function --paint(--c: red) { result: var(--c) }
@function --wide() { result: 3px; @media (min-width: 100px) { result: 5px } }
@function --drawn() { result: random(element-scoped, 1px, 90px) }
#outer { font-size: 20px; --tone: light }
`

// A value that asks the element more than its variables and its attributes, by a
// custom function, an if() or an attr() of a type, settles to what replacing its
// functions by tokens computed.
func TestAValueThatAsksTheElementSettlesAsItsTokensDid(t *testing.T) {
	t.Parallel()

	values := []string{
		"--twice(4px)", "--twice(var(--none))", "--paint()", "--paint(blue)", "--paint(light-dark(red, blue))",
		"--wide()", "--unknown()", "--drawn()",
		"calc(--twice(1em) + 10%)",
		"if(style(--tone: light): 7px; else: 9px)",
		"if(style(--tone: dark): red; else: blue)",
		"if(style(--tone: dark): 1px)",
		"if(style(--typed > 3px): 2em; else: auto)",
		"if(media(min-width: 100px): 11px; else: 12px)",
		"if(supports(color: red): inherit; else: initial)",
		"if(style(--tone: light): random(--k, 1px, 100px); else: 0px)",
		"if(style(--tone: light): url(a.png); else: none)",
		"if(style(--tone: light): calc(sibling-index() * 10px); else: 0)",
		"attr(data-w type(<length>))", "attr(data-w type(<color>), red)", "attr(data-c type(<color>))",
		"attr(data-n type(<integer>))", "attr(data-r type(<length>))", "attr(data-none type(<length>), 6px)",
		"calc(attr(data-w type(<length>)) * 2)",
		"if(style(--tone: light): attr(data-u type(*)); else: none)",
		"1px solid --paint(green)",
		`attr(data-w) if(style(--tone: light): "x"; else: "y")`,
		`attr(data-none) if(style(--tone: light): "x"; else: "y")`,
	}
	names := []string{
		"width", "min-inline-size", "font-size", "line-height", "color", "background-color", "border-inline-start-color",
		"z-index", "opacity", "background-image", "content", "order", "text-shadow", "transform", "grid-template-columns",
		"margin", "padding-inline", "border", "background", "font", "transition", "inset-block-start",
	}

	for _, name := range names {
		for _, value := range values {
			declared := name + ": " + value

			late := askingStyle(t, declared, false)
			tokens := askingStyle(t, declared, true)

			assert.Equal(t, tokens, late, declared)
		}
	}
}

// askingStyle is the computed style of the second of two elements that declare
// text, whose late values are taken away when tokens is set.
func askingStyle(t *testing.T, declared string, tokens bool) *computed.Computed {
	t.Helper()
	sheet, _ := Parse("asking.css", askingSheet+"#inner { "+declared+" }", Browser())
	last := &sheet.Rules[len(sheet.Rules)-1]
	for i := range last.Declarations() {
		d := &last.Declarations()[i]
		require.NotNil(t, d.Late(), declared)
		if tokens {
			*d = readOnTheElement(d)
		}
	}

	inner := el(dom.Div, "inner")
	inner.SetAttr("data-w", "11px")
	inner.SetAttr("data-c", "teal")
	inner.SetAttr("data-n", "3")
	inner.SetAttr("data-r", "random(1px, 80px)")
	inner.SetAttr("data-u", "url(b.png)")
	outer := el(dom.Div, "outer")
	outer.Append(el(dom.Div, "first"), inner)

	transitions := cascade.NewTransitions()
	transitions.SetMedia(Media{Width: 400, Height: 300})
	transitions.Compute(page(outer), []*rules.Sheet{sheet})

	return styleOf(inner)
}

// Two elements with the same variables share no value that asked the element
// itself, here the size of its font.
func TestAValueThatAsksTheElementIsItsOwn(t *testing.T) {
	t.Parallel()

	sheet, warns := Parse("own.css", `p { width: if(style(--v > 1em): 1px; else: 2px) }
#outer { --v: 20px } #small { font-size: 10px } #large { font-size: 40px }`, Browser())
	require.Empty(t, warns)
	small, large := el(dom.P, "small"), el(dom.P, "large")
	outer := el(dom.Div, "outer")
	outer.Append(small, large)
	cascade.NewTransitions().Compute(page(outer), []*rules.Sheet{sheet})

	assert.InDelta(t, 1, styleOf(small).Size.Width.Px, 1e-6)
	assert.InDelta(t, 2, styleOf(large).Size.Width.Px, 1e-6)
}
