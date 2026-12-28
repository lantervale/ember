package css //nolint:testpackage // tests the unexported serialisation of a specified value

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/style"
)

func TestASpecifiedValueIsWrittenAsChromeWritesIt(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"margin-inline", "0", "0px"},
		{"line-height", "0", "0"},
		{"text-indent", "0", "0px"},
		{"text-indent", "each-line 0", "0px each-line"},
		{"border-image-width", "0", "0"},
		{"border-image-width", "0 1 2px", "0 1 2px"},
		{"mask-border-width", "0", "0"},
		{"z-index", "2147483647", "2147483647"},
		{"opacity", "1234567", "1.23457e+06"},
		{"border", "0", "0px"},
		{"border-left", "solid 0", "solid 0px"},
		{"border", "0 var(--x)", "0 var(--x)"},
		{"outline", "0", "0px"},
		{"background-position", "0 0, 10px 0", "0px 0px, 10px 0px"},
		{"box-shadow", "none", "none"},
		{"box-shadow", "0 0 24px rgba(0, 0, 0, 0.5)", "rgba(0, 0, 0, 0.5) 0px 0px 24px"},
		{"box-shadow", "inset 0 1px red, 0 0 0 1px #000", "red 0px 1px inset, rgb(0, 0, 0) 0px 0px 0px 1px"},
		{"box-shadow", "0 0 calc(1px + 2px) red", "red 0px 0px calc(3px)"},
		{"box-shadow", "0 0 var(--x) red", "0 0 var(--x) red"},
		{"text-shadow", "1em 0", "1em 0px"},
		{"text-shadow", "1px 1px currentcolor", "currentcolor 1px 1px"},
		{"filter", "blur(1px) drop-shadow(0 0 2px red)", "blur(1px) drop-shadow(red 0px 0px 2px)"},
		{"color", "LinkText", "linktext"},
		{"color", "#ffe", "rgb(255, 255, 238)"},
		{"color", "rgba(0,0,0,.5)", "rgba(0, 0, 0, 0.5)"},
		{"color", "rgba(255, 255, 255, 0.025)", "rgba(255, 255, 255, 0.024)"},
		{"color", "rgba(0, 0, 0, 0.005)", "rgba(0, 0, 0, 0.004)"},
		{"color", "rgba(0, 0, 0, 0.125)", "rgba(0, 0, 0, 0.125)"},
		{"color", "rgba(0, 0, 0, 0.999)", "rgb(0, 0, 0)"},
		{"color", "hsla(0, 100%, 50%, 0.025)", "rgba(255, 0, 0, 0.024)"},
		{"color", "#ffffff80", "rgba(255, 255, 255, 0.5)"},
		{"color", "rgb(from currentcolor r g b / 1)", "rgb(from currentcolor r g b / 1)"},
		{"color", "hsl(from currentcolor h s l / 1)", "hsl(from currentcolor h s l / 1)"},
		{"color", "hwb(from currentcolor h w b / 1)", "hwb(from currentcolor h w b / 1)"},
		{"color", "hsl(120 none 50)", "hsl(120 none 50%)"},
		{"color", "hsla(none none none / none)", "hsl(none none none / none)"},
		{"color", "hsl(120 100% 50% / none)", "hsl(120 100% 50% / none)"},
		{"color", "hwb(120 30 none / 0.5)", "hwb(120 30% none / 0.5)"},
		{"color", "rgb(128 none none)", "color(srgb 0.501961 none none)"},
		{"color", "rgba(20% none none / none)", "color(srgb 0.2 none none / none)"},
		{"color", "rgb(none none none / .5)", "color(srgb none none none / 0.5)"},
		{"color", "hsl(120 100% 50%)", "rgb(0, 255, 0)"},
		{"color", "rgb(calc(50% + (sign(1em - 10px) * 10%)), 0%, 0%, 50%)",
			"rgb(calc(50% + (10% * sign(1em - 10px))) 0 0 / 0.5)"},
		{"color", "rgba(calc(50 + (sign(1em - 10px) * 10)), 400, -400, 0.5)",
			"rgb(calc(50 + (10 * sign(1em - 10px))) 255 0 / 0.5)"},
		{"color", "rgb(0 0 0 / calc(0.75 + (sign(1em - 10px) * 0.1)))",
			"rgb(0 0 0 / calc(0.75 + (0.1 * sign(1em - 10px))))"},
		{"color", "hsla(calc(50deg + (sign(1em - 10px) * 10deg)) -100% 300% / 0.5)",
			"hsl(calc(50deg + (10deg * sign(1em - 10px))) 0 300 / 0.5)"},
		{"color", "hsl(0, 0%, 0%, calc(50% + (sign(1em - 10px) * 10%)))",
			"hsl(0 0 0 / calc(50% + (10% * sign(1em - 10px))))"},
		{"color", "hwb(calc(110 + (sign(1em - 10px) * 10)) 30 50 / 0.5)",
			"hwb(calc(110 + (10 * sign(1em - 10px))) 30 50 / 0.5)"},
		{"font-size", "0.81250EM", "0.8125em"},
		{"font-family", `"Go Mono" ,monospace`, `"Go Mono", monospace`},
		{"font-family", `"Go", Go  Mono, serif`, `Go, "Go Mono", serif`},
		{"transition", "color  1s,opacity 2s", "color 1s, opacity 2s"},
		{"content", `'a"b'`, `"a\"b"`},
		{"content", `counter(\})`, `counter(\})`},
		{"content", `counters(\}, ".") / "alt text"`, `counters(\}, ".") / "alt text"`},
		{"width", `random(--\{ element-scoped, 0px, 100px, 3px)`, `random(--\{ element-scoped, 0px, 100px, 3px)`},
		{"animation-name", `\31 a`, `\31 a`},
		{"list-style-type", "CounterStyleName", "CounterStyleName"},
		{"list-style-type", "counter-Style-Name", "counter-Style-Name"},
		{"list-style-type", "Lower-Roman", "lower-roman"},
		{"list-style-type", "NONE", "none"},
	} {
		assert.Equal(t, c.want, specified(c.name, componentsOf(c.src)), "%s: %s", c.name, c.src)
	}
}

func TestASideShorthandIsDeclaredAsItsSides(t *testing.T) {
	sheet, _ := Parse("t", "p { margin: 0 1px 2px; padding-block: 3px; border: 1px solid; }")
	var got []Declared
	for i := range sheet.Rules[0].Declarations() {
		got = declare(got, &sheet.Rules[0].Declarations()[i])
	}
	assert.Equal(t, []Declared{
		{Name: "margin-top", Value: "0px"}, {Name: "margin-right", Value: "1px"},
		{Name: "margin-bottom", Value: "2px"}, {Name: "margin-left", Value: "1px"},
		{Name: "padding-block-start", Value: "3px"}, {Name: "padding-block-end", Value: "3px"},
		{Name: "border", Value: "1px solid"},
	}, got)
}

func TestALaterDeclarationTakesTheFirstOnesPlace(t *testing.T) {
	sheet, _ := Parse("t", "p { color: red; font-size: 50%; color: blue !important; }")
	var got []Declared
	for i := range sheet.Rules[0].Declarations() {
		got = declare(got, &sheet.Rules[0].Declarations()[i])
	}
	assert.Equal(t, []Declared{{Name: "color", Value: "blue", Important: true},
		{Name: "font-size", Value: "50%", Percent: true}}, got)
}

func TestASubstitutionFunctionKeepsItsEscapes(t *testing.T) {
	for _, src := range []string{
		`width: random(--\{ element-scoped, 0px, 100px, 3px)`,
		`width: random(element-scoped ua-\{, 0px, 100px, 3px)`,
		`--a: \}`,
	} {
		decls, _ := ParseInline(src, Browser())
		_, value, _ := strings.Cut(src, ": ")

		assert.Equal(t, value, SpecifiedOf(decls[0]), src)
	}
}

// A url()'s param() modifier is written as Chrome writes it: its type as
// <type>, type() kept only round more than one, and a type CSS does not
// know refused. From WPT's url-modifier-param-typed.
func TestAURLParamIsWrittenAsChromeWritesIt(t *testing.T) {
	for src, want := range map[string]string{
		`url("icon.svg" param(--c <color>: green))`:       `url("icon.svg" param(--c <color>: green))`,
		`url("icon.svg" param(--c type(<color>): green))`: `url("icon.svg" param(--c <color>: green))`,
		`url("icon.svg" param(--c: green))`:               `url("icon.svg" param(--c: green))`,
		`url("icon.svg" param(--c type(<color> | <length>): green))`: `url("icon.svg" ` +
			`param(--c type(<color> | <length>): green))`,
	} {
		decls, warns := ParseInline("background-image: "+src, Browser())
		if assert.Len(t, decls, 1, src) && assert.Empty(t, warns, src) {
			assert.Equal(t, want, SpecifiedOf(decls[0]), src)
		}
	}
	_, warns := ParseInline(`background-image: url("icon.svg" param(--c <notatype>: green))`, Browser())
	assert.NotEmpty(t, warns, "an unknown type")
}

func TestOwnTextWritesEachDeclarationWhereItWasWritten(t *testing.T) {
	left, top := style.Left(style.Px(90)), style.Top(style.Px(40))
	lefts, tops := []*Declaration{&left}, []*Declaration{&top}

	assert.Equal(t, "left: 10px; left: 90px", OwnText(nil, "left: 10px;", lefts))
	assert.Equal(t, "left: 90px; left: 10px; top: 40px", OwnText(lefts, "left: 10px", tops))
	assert.Equal(t, "left: 90px", OwnText(nil, "", lefts))
	assert.Equal(t, "left: 10px", OwnText(nil, "left: 10px", nil))
}

func TestADeclarationWrittenInGoIsDeclaredWithItsText(t *testing.T) {
	left := style.Left(style.Px(90))
	assert.Equal(t, []Declared{{Name: "left", Value: "90px"}}, declaredSides(&left))
}

// A copy writes a shorthand where a block holds all its longhands, as Chrome's
// serialisation does, whoever declared them: the default look written in Go gives
// text-decoration as its four longhands.
func TestACompleteSetOfLonghandsIsDeclaredAsItsShorthand(t *testing.T) {
	t.Parallel()

	four := "text-decoration-line: underline; text-decoration-style: solid; " +
		"text-decoration-color: currentcolor; text-decoration-thickness: auto"
	assert.Equal(t, []Declared{{Name: "text-decoration", Value: "underline"}}, declaredOfText(t, four))

	dotted := "text-decoration-line: underline; text-decoration-style: dotted; " +
		"text-decoration-color: red; text-decoration-thickness: 2px"
	assert.Equal(t, []Declared{{Name: "text-decoration", Value: "underline 2px dotted red"}}, declaredOfText(t, dotted))

	important := "text-decoration-line: underline !important; text-decoration-style: solid !important; " +
		"text-decoration-color: currentcolor !important; text-decoration-thickness: auto !important"
	assert.Equal(t, []Declared{{Name: "text-decoration", Value: "underline", Important: true}},
		declaredOfText(t, important))
}

func TestASetMissingALonghandStaysAsItIs(t *testing.T) {
	t.Parallel()

	three := "text-decoration-line: underline; text-decoration-style: solid; text-decoration-color: currentcolor"
	assert.Equal(t, []Declared{
		{Name: "text-decoration-line", Value: "underline"},
		{Name: "text-decoration-style", Value: "solid"},
		{Name: "text-decoration-color", Value: "currentcolor"},
	}, declaredOfText(t, three))

	mixed := "text-decoration-line: underline !important; text-decoration-style: solid; " +
		"text-decoration-color: currentcolor; text-decoration-thickness: auto"
	assert.Len(t, declaredOfText(t, mixed), 4, "one longhand at another importance")
}

// A shorthand declared after the longhands sets all of them, where the first
// of them stood: the page's text-decoration: none over the look's underline
// leaves none, before what came between.
func TestAShorthandAfterItsLonghandsReplacesThem(t *testing.T) {
	t.Parallel()

	over := "text-decoration-line: underline; text-decoration-style: solid; color: red; " +
		"text-decoration-color: currentcolor; text-decoration-thickness: auto; text-decoration: none"
	assert.Equal(t, []Declared{
		{Name: "text-decoration", Value: "none"},
		{Name: "color", Value: "red"},
	}, declaredOfText(t, over))
}

// A longhand declared after a text shorthand that covers it joins the shorthand,
// as Chrome's block holds the shorthand as its longhands and folds them back: the
// look's background: none and the later background-color read background: red.
func TestALaterLonghandJoinsTheTextShorthandBeforeIt(t *testing.T) {
	t.Parallel()

	background := "background: none; color: red; background-color: red"
	assert.Equal(t, []Declared{
		{Name: "background", Value: "red"},
		{Name: "color", Value: "red"},
	}, declaredOfText(t, background))

	decoration := "text-decoration: underline; text-decoration-color: red"
	assert.Equal(t, []Declared{
		{Name: "text-decoration", Value: "underline red"},
	}, declaredOfText(t, decoration))

	important := "background: none !important; background-color: red"
	assert.Len(t, declaredOfText(t, important), 8, "the longhands stay apart at two importances")

	position := "background: none; background-position: left 6px center; background-color: red"
	assert.Equal(t, []Declared{
		{Name: "background", Value: "left 6px center red"},
	}, declaredOfText(t, position), "a shorthand within the shorthand is cut too, as Chrome 158 folds it")
}

// A position of several layers, or a keyword of the cascade, is cut into its
// halves without loss: a later half replaces one, and what cannot fold back
// stays as the longhands.
func TestAPositionOfLayersOrAKeywordIsCutWithoutLoss(t *testing.T) {
	t.Parallel()

	layers := "background-position: 1px 2px, 3px 4px; background-position-x: 5px"
	assert.Equal(t, []Declared{
		{Name: "background-position", Value: "5px 2px, 5px 4px"},
	}, declaredOfText(t, layers), "the shorter list repeats, as Chrome writes a layered shorthand")

	inherited := "background-position: inherit; background-position-x: 5px"
	assert.Equal(t, []Declared{
		{Name: "background-position-x", Value: "5px"},
		{Name: "background-position-y", Value: "inherit"},
	}, declaredOfText(t, inherited))

	within := declaredOfText(t, "background: none; background-position: 1px 2px, 3px 4px; background-color: red")
	assert.Contains(t, within, Declared{Name: "background-position", Value: "1px 2px, 3px 4px"},
		"two layers of position with one of image: no shorthand, the position kept whole")
	assert.Contains(t, within, Declared{Name: "background-color", Value: "red"})
}

// A position's words are split between its halves as Chrome writes
// background-position-x and -y.
func TestAPositionIsSplitBetweenItsHalvesAsChromeWritesThem(t *testing.T) {
	t.Parallel()

	for written, want := range map[string][2]string{
		"center":               {"center", "center"},
		"left":                 {"left", "center"},
		"top":                  {"center", "top"},
		"10px":                 {"10px", "center"},
		"top left":             {"left", "top"},
		"10px 20%":             {"10px", "20%"},
		"left 6px center":      {"left 6px", "center"},
		"center top 10px":      {"center", "top 10px"},
		"right 1px bottom 2px": {"right 1px", "bottom 2px"},
		"bottom 2px right 1px": {"right 1px", "bottom 2px"},
	} {
		x, y := positionHalves(topLevel(componentsOf(written)))

		assert.Equal(t, want, [2]string{specifiedText("", x), specifiedText("", y)}, written)
	}
}

// A page's margin or padding declared again keeps its place: the sides replace
// each other one by one, as before the fold.
func TestAMarginDeclaredAgainKeepsItsPlace(t *testing.T) {
	t.Parallel()

	again := "margin: 1em 0; color: red; margin: 2px"
	assert.Equal(t, []Declared{
		{Name: "margin-top", Value: "2px"},
		{Name: "margin-right", Value: "2px"},
		{Name: "margin-bottom", Value: "2px"},
		{Name: "margin-left", Value: "2px"},
		{Name: "color", Value: "red"},
	}, declaredOfText(t, again))
}

// A flow-relative shorthand neither takes out a physical side it does not set
// nor is what two physical sides fold into: in vertical lines it names other
// sides.
func TestAFlowRelativeShorthandLeavesThePhysicalSidesAlone(t *testing.T) {
	t.Parallel()

	block := "margin-top: 5px; margin-block: 1em"
	assert.Equal(t, []Declared{
		{Name: "margin-top", Value: "5px"},
		{Name: "margin-block-start", Value: "1em"},
		{Name: "margin-block-end", Value: "1em"},
	}, declaredOfText(t, block))

	sides := "scroll-margin-left: 1px; scroll-margin-right: 1px"
	assert.Equal(t, []Declared{
		{Name: "scroll-margin-left", Value: "1px"},
		{Name: "scroll-margin-right", Value: "1px"},
	}, declaredOfText(t, sides))
}

func TestTextDecorationIsWrittenAsChromeSerialisesTheShorthand(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		line, drawn, colour, thickness, want string
	}{
		{"underline", "solid", "currentcolor", "auto", "underline"},
		{"none", "solid", "currentcolor", "auto", "none"},
		{"line-through", "solid", "currentcolor", "auto", "line-through"},
		{"underline", "dotted", "currentcolor", "auto", "underline dotted"},
		{"underline", "solid", "red", "auto", "underline red"},
		{"underline overline", "wavy", "rgb(0, 0, 238)", "3px", "underline overline 3px wavy rgb(0, 0, 238)"},
	} {
		got := textDecorationText([]string{c.line, c.drawn, c.colour, c.thickness})
		assert.Equal(t, c.want, got)
	}
}

// declaredOfText is the block a copy writes of the declarations text, as a rule
// of the cascade gives them.
func declaredOfText(t *testing.T, text string) []Declared {
	t.Helper()

	declarations, warnings := ParseInline(text)
	require.Empty(t, warnings)
	list := make([]*Declaration, len(declarations))
	for i := range declarations {
		list[i] = &declarations[i]
	}

	return DeclaredOf(list)
}

// A longhand a shorthand written in Go resets is declared as initial: it stands
// for its initial value in the fold.
func TestAnInitialLonghandFoldsAsItsInitialValue(t *testing.T) {
	t.Parallel()

	reset := "white-space-collapse: preserve; text-wrap-mode: nowrap; white-space-trim: initial"
	assert.Equal(t, []Declared{{Name: "white-space", Value: "pre"}}, declaredOfText(t, reset))

	allInitial := "text-decoration-line: initial; text-decoration-style: initial; " +
		"text-decoration-color: initial; text-decoration-thickness: initial"
	assert.Equal(t, []Declared{{Name: "text-decoration", Value: "initial"}}, declaredOfText(t, allInitial))
}

// A shorthand folded from one percentage is one, which a copy writes as the size
// the element has.
func TestAShorthandOfOnePercentageFoldsAsAPercentage(t *testing.T) {
	t.Parallel()
	corners := func(topLeft string) string {
		others := "border-top-right-radius: 50%; border-bottom-right-radius: 50%; border-bottom-left-radius: 50%"

		return "border-top-left-radius: " + topLeft + "; " + others
	}

	alike, apart := declaredOfText(t, corners("50%")), declaredOfText(t, corners("20%"))

	assert.Equal(t, []Declared{{Name: "border-radius", Value: "50%", Percent: true}}, alike)
	assert.Equal(t, []Declared{{Name: "border-radius", Value: "20% 50% 50%"}}, apart)
}

// all takes out of a copy what it sets again, and what comes after it stays after it.
func TestAllIsDeclaredWhole(t *testing.T) {
	t.Parallel()

	for text, want := range map[string][]Declared{
		"all: UNSET": {{Name: "all", Value: "unset"}},
		"color: red; margin: 1px; direction: rtl; all: unset; color: blue": {
			{Name: "direction", Value: "rtl"}, {Name: "all", Value: "unset"}, {Name: "color", Value: "blue"},
		},
		"color: red !important; all: initial": {
			{Name: "color", Value: "red", Important: true}, {Name: "all", Value: "initial"},
		},
		"color: red !important; all: initial !important": {{Name: "all", Value: "initial", Important: true}},
		"all: initial; all: revert":                      {{Name: "all", Value: "revert"}},
	} {
		assert.Equal(t, want, declaredOfText(t, text), text)
	}
}

func TestAScriptReadsAllBackWhole(t *testing.T) {
	t.Parallel()

	sheet, warns := Parse("t", "p { all: Revert-Layer; color: red }")
	assert.Empty(t, warns)
	declarations := sheet.Rules[0].Declarations()
	assert.Equal(t, []Longhand{{Name: "all", Value: "revert-layer"}}, DeclaredLonghands(declarations[0]))
}

func TestATryRuleTakesNoAll(t *testing.T) {
	t.Parallel()

	_, warns := Parse("t", "@position-try --under { all: unset; top: 0 }")
	assert.Len(t, warns, 1)
}
