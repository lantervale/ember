package css //nolint:testpackage // tests the unexported serialisation of a specified value

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/style"
)

func TestASpecifiedValueIsWrittenAsChromeWritesIt(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"margin-inline", "0", "0px"},
		{"line-height", "0", "0"},
		{"border-image-width", "0", "0"},
		{"border-image-width", "0 1 2px", "0 1 2px"},
		{"mask-border-width", "0", "0"},
		{"color", "LinkText", "linktext"},
		{"color", "#ffe", "rgb(255, 255, 238)"},
		{"color", "rgba(0,0,0,.5)", "rgba(0, 0, 0, 0.5)"},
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
