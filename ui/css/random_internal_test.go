package css

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

// random() is read as Chrome 158 reads it, from WPT's random-invalid:
// an optional sharing key (fixed <number>, auto, or a <dashed-ident>,
// element-scoped and one of property-scoped, property-index-scoped or a
// ua- identifier, each once, in any order), then a minimum, a maximum
// and an optional step of one type the property takes.
func TestAWrongRandomIsDropped(t *testing.T) {
	for _, src := range []string{
		"random()", "random( )", "random(,)", "random(1px, )", "random(,1px)", "random(1px)",
		"random(1px,2px,)", "random(1px,2px,1px,)", "random(1px,2px,1px foo)", "random(foo, 1px, 2px)",
		`random("foo", 1px, 2px)`, `random("--foo", 1px, 2px)`, "random(element-shared foo, 1px, 2px)",
		"random(element-shared 1px, 2px)", "random(1px, 2px, 1px, element-shared)", "random(--foo --bar, 1px, 2px)",
		"random(fixed 0.5 element-shared, 1px, 2px)", "random(fixed 0.5 auto, 1px, 2px)",
		"random(fixed 0.5 --foo, 1px, 2px)", "random(fixed 0.5px, 1px, 2px)", "random(fixed 0.5%, 1px, 2px)",
		"random(fixed -1, 1px, 2px)", "random(10deg, 20deg)", "random(element-scoped --foo --bar, 1px, 2px)",
		"random(element-scoped uawidth, 1px, 2px)", "random(foo element-scoped, 1px, 2px)",
		"random(element-scoped 1px, 2px)", "random(--foo element-scoped element-scoped, 1px, 2px)",
		"random(property-scoped --foo ua-width, 1px, 2px)", "random(property-scoped ua-width-1, 1px, 2px)",
		"random(property-scoped property-index-scoped, 1px, 2px)", "random(ua-x property-scoped, 1px, 2px)",
		"random(--foo auto, 1px, 2px)", "random(auto element-scoped, 1px, 2px)", "random(1px, 2px, by 1px)",
		"random(element-shared, 1px, 2px)", "random(fixed 2, 10px, 100px)",
	} {
		decls, _ := ParseInline("width: "+src, Browser())
		assert.Empty(t, decls, src)
	}
}

// A random() is written with the key Chrome gives it where it is
// declared: element-scoped and the property and its place in the value
// by default, the property for property-scoped, and the property and its
// place for property-index-scoped; its arguments are simplified.
func TestARandomIsWrittenWithItsKey(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"width", "random(0px, 100px)", "random(element-scoped ua-width-1, 0px, 100px)"},
		{"height", "random(auto, 0px, 100px, 3px)", "random(element-scoped ua-height-1, 0px, 100px, 3px)"},
		{"width", "random(--foo, 0px, 100px)", "random(--foo, 0px, 100px)"},
		{"width", "random(element-scoped, 0px, 100px)", "random(element-scoped, 0px, 100px)"},
		{"font-size", "random(property-scoped, 0px, 100px)", "random(ua-font-size, 0px, 100px)"},
		{"width", "random(--foo property-index-scoped, 0px, 100px)", "random(--foo ua-width-1, 0px, 100px)"},
		{"height", "random(property-scoped element-scoped, 0px, 100px)",
			"random(element-scoped ua-height, 0px, 100px)"},
		{"width", "random(property-scoped --foo, 1px, 2px)", "random(--foo ua-width, 1px, 2px)"},
		{"width", "random(ua-x --foo, 1px, 2px)", "random(--foo ua-x, 1px, 2px)"},
		{"width", "random(--foo ua-height-1 element-scoped, 10px, 20%)",
			"random(--foo element-scoped ua-height-1, 10px, 20%)"},
		{"width", "random(fixed 1, 1px, 2px)", "random(fixed 1, 1px, 2px)"},
		{"width", "random(10 * 100px, 200em / 2)", "random(element-scoped ua-width-1, 1000px, 100em)"},
		{"rotate", "random(25deg, 1turn)", "random(element-scoped ua-rotate-1, 25deg, 360deg)"},
		{"transition-delay", "random(--foo, 25ms, 50s, 5s)", "random(--foo, 0.025s, 50s, 5s)"},
		{"scale", "random(1,2) random(3,4)",
			"random(element-scoped ua-scale-1, 1, 2) random(element-scoped ua-scale-2, 3, 4)"},
		{"width", "calc(random(1px,2px) + random(1px,3px))",
			"calc(random(element-scoped ua-width-1, 1px, 2px) + random(element-scoped ua-width-2, 1px, 3px))"},
		{"width", "random(fixed random(0,1), 1px, 3px)",
			"random(fixed random(element-scoped ua-width-1, 0, 1), 1px, 3px)"},
		{"color", "rgb(random(1,2) 0 0)", "rgb(random(element-scoped ua-color-1, 1, 2) 0 0)"},
		{"margin", "random(0px, 100px) random(0px, 100px)",
			"random(element-scoped ua-margin-1, 0px, 100px) random(element-scoped ua-margin-2, 0px, 100px)"},
		{"--x", "random(1,2)", "random(1,2)"},
		{"width", "random(fixed calc(2 / 4), 0%, 100%)", "random(fixed calc(0.5), 0%, 100%)"},
		{"width", "random(--foo, 1em + 2px, 3px)", "random(--foo, (1em + 2px), 3px)"},
		{"width", "random(--foo, min(1em, 2px), 3px)", "random(--foo, min(1em, 2px), 3px)"},
		{"translate", "random(fixed random(-2, -1), 10%, 100%)",
			"random(fixed random(element-scoped ua-translate-1, -2, -1), 10%, 100%)"},
		{"aspect-ratio", "random(3, 1) / random(9, 6)",
			"random(element-scoped ua-aspect-ratio-1, 3, 1) / random(element-scoped ua-aspect-ratio-2, 9, 6)"},
		// a channel keyword taken; Chrome writes (150 + b), WPT as given, as here
		{"color", "rgb(from blue r g random(--foo, b, 150 + b))", "rgb(from blue r g random(--foo, b, 150 + b))"},
	} {
		decls, warns := ParseInline(c.name+": "+c.src, Browser())
		if assert.Len(t, decls, 1, c.src) && assert.Empty(t, warns, c.src) {
			assert.Equal(t, c.want, SpecifiedOf(decls[0]), "%s: %s", c.name, c.src)
		}
	}
}

// randomScale is the scale a div computes to under value.
func randomScale(t *testing.T, value string) string {
	t.Helper()
	tr, _, d, _ := animationPage(t, `div { scale: `+value+` }`)
	got, ok := Inspect(tr.Element(d)).ComputedValue("scale")
	require.True(t, ok, value)
	return got
}

// A random() whose maximum is below its minimum is its minimum, one with
// an infinite range NaN (0 for scale), one with an infinite step its
// minimum, and a step of zero or less is no step, as Chrome computes.
func TestARandomOutOfOrderOrInfiniteComputesAsChrome(t *testing.T) {
	for src, want := range map[string]string{
		"random(100, 10)":                      "100",
		"random(-10, -100)":                    "-10",
		"random(10, infinity)":                 "0",
		"random(10, 100, infinity)":            "10",
		"calc(10 + random(10, 100, infinity))": "20",
		"random(NaN, 100)":                     "0",
		"random(fixed 0.5, 1, 3, 1)":           "2",
	} {
		assert.Equal(t, want, randomScale(t, src), src)
	}
	for _, src := range []string{"random(10, 100, -5)", "random(10, 100, -infinity)"} {
		got := randomScale(t, src)
		assert.NotContains(t, []string{"10", "100", "0"}, got, "%s gives %s: the step is ignored", src, got)
	}
	big, err := strconv.ParseFloat(randomScale(t, "random(infinity, 100)"), 64)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, big, 1e6, "an infinite minimum")
}

// Each random() is keyed as its sharing says: by default to the
// element, the property and its place; property-scoped to the property
// alone, so shared by every element; a <dashed-ident> to its name alone;
// element-scoped to the element, whatever the property.
func TestARandomIsSharedAsItsKeySays(t *testing.T) {
	s := sheet(t, `div {
  z-index: random(0, 300000); order: random(0, 300000);
  flex-grow: random(property-scoped, 0, 300000);
  flex-shrink: random(--g, 0, 300000); tab-size: random(--g, 0, 300000);
  orphans: random(element-scoped, 1, 300000); widows: random(element-scoped, 1, 300000);
  scale: random(property-index-scoped, 1, 300000) random(property-index-scoped, 1, 300000);
}`)
	a, b := el(dom.Div, ""), el(dom.Div, "")
	tr := cascade.NewTransitions()
	tr.Compute(page(a, b), []*Sheet{s})
	of := func(n *dom.Node, prop string) string {
		v, ok := Inspect(tr.Element(n)).ComputedValue(prop)
		require.True(t, ok, prop)
		return v
	}

	assert.NotEqual(t, of(a, "z-index"), of(b, "z-index"), "by default, one element's differs from another's")
	assert.NotEqual(t, of(a, "z-index"), of(a, "order"), "by default, one property's from another's")
	assert.Equal(t, of(a, "flex-grow"), of(b, "flex-grow"), "property-scoped: shared by the elements")
	assert.NotEqual(t, of(a, "flex-grow"), of(a, "flex-shrink"))
	assert.Equal(t, of(a, "flex-shrink"), of(b, "tab-size"), "a name alone: shared everywhere")
	assert.Equal(t, of(a, "orphans"), of(a, "widows"), "element-scoped: shared by the element's properties")
	assert.NotEqual(t, of(a, "orphans"), of(b, "orphans"), "element-scoped: not by another element")
	assert.Equal(t, of(a, "scale"), of(b, "scale"), "property-index-scoped: shared by the elements")
	x, y, _ := strings.Cut(of(a, "scale"), " ")
	assert.NotEqual(t, x, y, "property-index-scoped: one place's differs from the next's")
}

// A random() worked out on the element stands as its value wherever the
// property takes a value there, math or not, as in Chrome: from WPT's
// random-computed, its maximum below its minimum so the value is known.
func TestARandomComputesInsideAnyValue(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"aspect-ratio", "random(3, 1) / random(9, 6)", "3 / 9"},
		{"font-variation-settings", `"wght" random(300, 100)`, `"wght" 300`},
		{"font-feature-settings", `"liga" random(3, 1)`, `"liga" 3`},
		{"rotate", "random(1, 0) random(1, 0) 1 90deg", "1 1 1 90deg"},
		{"rotate", "x random(90deg, 30deg)", "x 90deg"},
		{"font-style", "oblique random(90deg, 10deg)", "oblique 90deg"},
		{"color", "rgb(random(30, 10) random(60, 10) random(90, 10))", "#1e3c5a"}, // rgb(30, 60, 90)
		{"font-size", "random(30%, 10%)", "4.8px"},
		{"z-index", "random(fixed 0.5, 0, 3)", "2"},
	} {
		tr, _, d, _ := animationPage(t, `div { `+c.name+`: `+c.src+` }`)
		got, ok := Inspect(tr.Element(d)).ComputedValue(c.name)
		require.True(t, ok, c.src)
		assert.Equal(t, c.want, got, "%s: %s", c.name, c.src)
	}
}

// A registered custom property works out its random() on the element,
// keyed to its name; a prefixed alias keys random() to the plain name.
func TestARandomInARegisteredPropertyAndAnAlias(t *testing.T) {
	tr, _, d, _ := animationPage(t, `@property --n { syntax: "<number>"; inherits: false; initial-value: 0; }
@property --m { syntax: "<number>"; inherits: false; initial-value: 0; }
div { --n: random(300, 100); --m: random(0, 300000); z-index: random(0, 300000) }`)
	n, _ := Inspect(tr.Element(d)).ComputedValue("--n")
	assert.Equal(t, "300", n)

	decls, _ := ParseInline("-webkit-animation-delay: random(10s, 30s)", Browser())
	require.Len(t, decls, 1)
	assert.Equal(t, "random(element-scoped ua-animation-delay-1, 10s, 30s)", SpecifiedOf(decls[0]))
	decls, _ = ParseInline("inset-inline-start: random(1px, 2px)", Browser())
	require.Len(t, decls, 1)
	assert.Equal(t, "random(element-scoped ua-inset-inline-start-1, 1px, 2px)", SpecifiedOf(decls[0]))
}

// A typed @function result works out its random() keyed to the function,
// so one function's is the same in every property, another's not; an
// untyped result leaves it to the property, as in Chrome (WPT's
// random-in-custom-function).
func TestARandomInATypedFunctionResultIsTheFunctions(t *testing.T) {
	tr, _, d, _ := animationPage(t, `
@property --a { syntax: "<number>"; inherits: false; initial-value: 0; }
@property --b { syntax: "<number>"; inherits: false; initial-value: 0; }
@property --c { syntax: "<number>"; inherits: false; initial-value: 0; }
@function --f() returns <number> { result: random(property-index-scoped, 1, 1e9); }
@function --g() returns <number> { result: random(property-index-scoped, 1, 1e9); }
div { --a: --f(); --b: --f(); --c: --g(); }`)
	a, _ := Inspect(tr.Element(d)).ComputedValue("--a")
	b, _ := Inspect(tr.Element(d)).ComputedValue("--b")
	c, _ := Inspect(tr.Element(d)).ComputedValue("--c")
	assert.Equal(t, a, b, "one function in two properties")
	assert.NotEqual(t, a, c, "two functions")
}

// A random() of percentages a property keeps as percentages computes
// to random(fixed n, ...) as in Chrome; a registered <percentage> takes
// the percentage; one of lengths in em is worked out in px.
func TestARandomOfPercentagesComputesAsChrome(t *testing.T) {
	for _, c := range []struct{ name, src, prefix, suffix string }{
		{"translate", "random(10%, 100%)", "random(fixed 0.", ", 10%, 100%)"},
		{"text-indent", "random(10%, 30%)", "random(fixed 0.", ", 10%, 30%)"},
		{"border-top-left-radius", "random(10%, 30%)", "random(fixed 0.", ", 10%, 30%)"},
		{"translate", "random(fixed random(-2, -1), 10%, 100%)", "random(fixed 0, 10%, 100%)", ""},
		{"translate", "calc(2 * random(10%, 30%))", "calc(2 * random(fixed 0.", ", 10%, 30%))"},
	} {
		tr, _, d, _ := animationPage(t, `div { `+c.name+`: `+c.src+` }`)
		got, _ := Inspect(tr.Element(d)).ComputedValue(c.name)
		assert.True(t, strings.HasPrefix(got, c.prefix) && strings.HasSuffix(got, c.suffix), "%s: %s gives %s",
			c.name, c.src, got)
	}
	tr, _, d, _ := animationPage(t, `@property --p { syntax: "<percentage>"; inherits: false; initial-value: 3%; }
div { --p: random(30%, 10%); width: random(2em, 1em) }`)
	got, _ := Inspect(tr.Element(d)).ComputedValue("--p")
	assert.Equal(t, "30%", got)
	got, _ = Inspect(tr.Element(d)).ComputedValue("width")
	assert.Equal(t, "32px", got)
}

// A random() a typed attr() brings in is keyed ua-early-<property>-<n>,
// and one a var() or an attr() brings in is keyed once the declaration
// is substituted, by its place there, as Chrome (WPT's random-computed).
func TestARandomBroughtInBySubstitutionIsKeyedThen(t *testing.T) {
	s := sheet(t, `@property --a { syntax: "<number>"; inherits: false; initial-value: 0; }
@property --b { syntax: "<number>"; inherits: false; initial-value: 0; }
div { scale: attr(data-a type(<number>)) random(property-index-scoped, 1, 300000);
  --a: random(ua-early-scale-1, 1, 300000); --b: random(ua-scale-2, 1, 300000); }`)
	a := el(dom.Div, "")
	a.SetAttr("data-a", "random(property-index-scoped, 1, 300000)")
	tr := cascade.NewTransitions()
	tr.Compute(page(a), []*Sheet{s})
	scale, _ := Inspect(tr.Element(a)).ComputedValue("scale")
	early, _ := Inspect(tr.Element(a)).ComputedValue("--a")
	late, _ := Inspect(tr.Element(a)).ComputedValue("--b")
	assert.Equal(t, early+" "+late, scale)
}

// Each call of a custom function is an element of its own to an
// element-scoped random() in its typed result; a local named as a typed
// parameter takes its type, its random() keyed to the function.
func TestARandomInAFunctionCallIsTheCallsOrTheFunctions(t *testing.T) {
	tr, _, d, _ := animationPage(t, `
@property --a { syntax: "<number>"; inherits: false; initial-value: 0; }
@property --b { syntax: "<number>"; inherits: false; initial-value: 0; }
@property --c { syntax: "<number>"; inherits: false; initial-value: 0; }
@property --d { syntax: "<number>"; inherits: false; initial-value: 0; }
@function --e() returns <number> { result: random(element-scoped, 1, 1e9); }
@function --l(--x <number>) { --x: random(property-index-scoped, 1, 1e9); result: var(--x); }
div { --a: --e(); --b: --e(); --c: --l(1); --d: --l(2); }`)
	of := func(p string) string { v, _ := Inspect(tr.Element(d)).ComputedValue(p); return v }
	assert.NotEqual(t, of("--a"), of("--b"), "two calls, two elements")
	assert.Equal(t, of("--c"), of("--d"), "a typed local, the function's")
}

// A random() in an if() condition is worked out keyed by the
// declaration's property and its place there, as Chrome (WPT's
// random-in-if).
func TestARandomInAnIfConditionIsWorkedOut(t *testing.T) {
	tr, _, d, _ := animationPage(t, `div {
  --u: if(style(random(1, 10) < random(11, 30)): true; else: false;);
  --s: if(style(random(property-scoped, 0, 1) = random(property-scoped, 0, 1)): same; else: other;);
}`)
	u, _ := Inspect(tr.Element(d)).ComputedValue("--u")
	s, _ := Inspect(tr.Element(d)).ComputedValue("--s")
	assert.Equal(t, "true", u)
	assert.Equal(t, "same", s)
}

// A random() of percentages in a colour is worked out.
func TestARandomOfPercentagesInAColourIsWorkedOut(t *testing.T) {
	tr, _, d, _ := animationPage(t, `div { background-color: rgb(225, 215, 0, random(30%, 10%)); }`)
	got, _ := Inspect(tr.Element(d)).ComputedValue("background-color")
	assert.Equal(t, "#e1d7004d", got) // rgba(225, 215, 0, 0.3)
}

// A random() worked out to a number stands as one where the grammar
// takes no math, and in calc() where it takes an integer.
func TestARandomNumberStandsWhereTheGrammarTakesIt(t *testing.T) {
	tr, _, d, _ := animationPage(t, `div { font-variation-settings: "wght" random(fixed 0.5, 100, 101);
  animation-iteration-count: random(fixed 0.5, 1, 2); z-index: random(fixed 0.5, 1, 2) }`)
	of := func(p string) string { v, _ := Inspect(tr.Element(d)).ComputedValue(p); return v }
	assert.Equal(t, `"wght" 100.5`, of("font-variation-settings"))
	assert.Equal(t, "1.5", of("animation-iteration-count"))
	assert.Equal(t, "2", of("z-index"))
}
