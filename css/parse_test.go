package css //nolint:testpackage // holds the unexported warnings helper the other tests use

import (
	"strings"
	"testing"
	"testing/fstest"
)

func warnings(ws []Warning) string {
	var s []string
	for _, w := range ws {
		s = append(s, w.Error())
	}
	return strings.Join(s, "\n")
}

func TestParseRules(t *testing.T) {
	sheet, warns := Parse("tool.css", `
.props { display: grid; grid-template-columns: max-content 1fr; gap: 6px 12px; }
.props > *, #main { min-width: 0 !important; COLOR: var(--Ink) ! IMPORTANT }
:root { --Ink: #f7efdd; --empty:; }
`)
	if len(warns) > 0 {
		t.Fatalf("warnings:\n%s", warnings(warns))
	}
	if len(sheet.Rules) != 3 {
		t.Fatalf("got %d rules", len(sheet.Rules))
	}
	r := sheet.Rules[0]
	if r.Pos() != (Pos{Line: 2, Col: 1}) || len(r.Selectors()) != 1 || selectorWritten(r.Selectors()[0]) != ".props" {
		t.Errorf("rule 0: %v %v", r.Pos(), r.Selectors())
	}
	var decls []string
	for _, d := range r.Declarations() {
		decls = append(decls, declarationText(&d))
	}
	if got := strings.Join(decls, "; "); got != "display: grid; grid-template-columns: max-content 1fr; gap: 6px 12px" {
		t.Errorf("decls: %s", got)
	}
	r = sheet.Rules[1]
	if len(r.Selectors()) != 2 || selectorWritten(r.Selectors()[0]) != ".props > *" ||
		selectorWritten(r.Selectors()[1]) != "#main" {
		t.Errorf("selectors: %v", r.Selectors())
	}
	if d := r.Declarations()[0]; !d.Important() || declarationText(&d) != "min-width: 0 !important" {
		t.Errorf("important: %v", d)
	}
	if d := r.Declarations()[1]; d.Name() != "color" || !d.Important() || join(sourceOf(&d).value()) != "var(--Ink)" {
		t.Errorf("color: %v", d)
	}
	if d := sheet.Rules[2].Declarations()[0]; d.Name() != "--Ink" || join(sourceOf(&d).value()) != "#f7efdd" {
		t.Errorf("custom: %v", d)
	}
}

func TestParseWarnings(t *testing.T) {
	cases := []struct{ src, want string }{
		{"p { zoom: 2; color: #f00 }", `t.css:1:5: zoom is not supported; use transform: scale()`},
		{"p {\n  colour: red;\n}", `t.css:2:3: unknown property "colour"`},
		{"p { -webkit-transform: none }", `t.css:1:5: vendor-prefixed property "-webkit-transform" is not supported`},
		{"p { word-wrap: break-word }", `t.css:1:5: word-wrap is the old name of overflow-wrap`},
		{"@supports (display: grid) { p { color: #f00 } }", `t.css:1:1: @supports is not supported`},
		{"@layer base { p { color: #f00 } }", `t.css:1:1: @layer is not supported`},
		{"@-moz-document url-prefix() { p { color: #f00 } }", `t.css:1:1: @-moz-document is not supported`},
		{"p { -moz-transform: none }", `t.css:1:5: vendor-prefixed property "-moz-transform" is not supported`},
		{"p { display: -webkit-flex }", `t.css:1:14: display: expected block, inline, inline-block, flex, ` +
			`inline-flex, grid, inline-grid, none, contents, list-item, flow-root, table, inline-table, table-row, ` +
			`table-cell, table-row-group, table-header-group, table-footer-group, table-column, ` +
			`table-column-group, table-caption, -webkit-box, -webkit-inline-box, ruby, ruby-text, ` +
			`found "-webkit-flex"`},
		{"p::-webkit-inner-spin-button { color: #f00 }",
			`t.css:1:4: the vendor-prefixed pseudo-element ::-webkit-inner-spin-button is not supported; rule dropped`},
		{"a:-webkit-any-link { color: #f00 }",
			`t.css:1:3: the :-webkit-any-link pseudo-class is not supported; rule dropped`},
		{"p { color red }", `t.css:1:5: expected ':' after "color"`},
		{"p { color: }", `t.css:1:5: color has no value`},
		{"p { 12px: red }", `t.css:1:5: expected a property name, found "12px"`},
		{"p[href^=x y] { color: #f00 }", `t.css:1:11: unexpected "y" in [ ]; rule dropped`},
		{"p + { color: #f00 }", `t.css:1:3: selector ends with a combinator; rule dropped`},
		{"p::nope { color: #f00 }", `t.css:1:4: unknown pseudo-element ::nope; rule dropped`},
		{"p::before:hover { color: #f00 }",
			`t.css:1:3: ::before must end its selector: nothing may follow a pseudo-element; rule dropped`},
		{"p:after span { color: #f00 }",
			`t.css:1:3: :after must end its selector: nothing may follow a pseudo-element; rule dropped`},
		{"p::first-line { padding: 0 }", `t.css:1:17: ::first-line does not take padding`},
		{"p:first-letter { width: 4px }", `t.css:1:18: ::first-letter does not take width`},
		{"input::file-selector-button { color: #f00 }",
			`t.css:1:8: ::file-selector-button is not supported: ui has no file input; rule dropped`},
		{"p::part { color: #f00 }", `t.css:1:4: ::part takes an argument in ( ); rule dropped`},
		{"p::before(x) { color: #f00 }", `t.css:1:4: ::before takes no ( ); rule dropped`},
		{"p::marker { margin: 0 }", `t.css:1:13: ::marker does not take margin`},
		{"p::before { content: counter(c, \"x\") }",
			`t.css:1:22: content: counter(): the counter style: expected a counter style's name`},
		{"p { counter-reset: reversed(c) }",
			`t.css:1:20: counter-reset: reversed() is not supported, as in Chrome; an ol counts down with its ` +
				`reversed attribute`},
		{"p { quotes: \"a\" }", `t.css:1:13: quotes: quotes takes auto, none or pairs of strings`},
		{"p::before { content: \"a\" / }", `t.css:1:22: content: content ends with /`},
		{"p:nth-of-type(x) { color: #f00 }", `t.css:1:3: :nth-of-type() takes odd, even or An+B; rule dropped`},
		{"p:fullscreen { color: #f00 }", `t.css:1:3: the :fullscreen pseudo-class is not supported; rule dropped`},
		{"p, { color: #f00 }", `t.css:1:2: empty selector; rule dropped`},
		{"p > { color: #f00 }", `t.css:1:3: selector ends with a combinator; rule dropped`},
		{"p", `t.css:1:1: rule has no { block }`},
	}
	for _, c := range cases {
		_, warns := Parse("t.css", c.src)
		if got := warnings(warns); got != c.want {
			t.Errorf("Parse(%q)\n got %s\nwant %s", c.src, got, c.want)
		}
	}
}

func TestParseKeepsGoodDeclarations(t *testing.T) {
	sheet, warns := Parse("t.css", "p { zoom: 2; color: #f00; } span { margin: 0 }")
	if len(warns) != 1 {
		t.Fatalf("warnings: %s", warnings(warns))
	}
	if len(sheet.Rules) != 2 || len(sheet.Rules[0].Declarations()) != 1 ||
		sheet.Rules[0].Declarations()[0].Name() != "color" {
		t.Errorf("rules: %+v", sheet.Rules)
	}
}

func TestParseInline(t *testing.T) {
	decls, warns := ParseInline("width: 50%; ; color: #f00 !important; zoom: 2")
	if got := warnings(warns); got != `style:1:39: zoom is not supported; use transform: scale()` {
		t.Errorf("warnings: %s", got)
	}
	if len(decls) != 2 || declarationText(&decls[0]) != "width: 50%" || !decls[1].Important() {
		t.Errorf("decls: %v", decls)
	}
}

func TestLoad(t *testing.T) {
	fsys := fstest.MapFS{"ui/tool.css": {Data: []byte("p {\n  zoom: 2;\n}")}}
	sheet, warns, err := Load(fsys, "ui/tool.css")
	if err != nil {
		t.Fatal(err)
	}
	if sheet.Name != "ui/tool.css" || warnings(warns) != "ui/tool.css:2:3: zoom is not supported; use transform: scale()" {
		t.Errorf("got %q, %s", sheet.Name, warnings(warns))
	}
	if _, _, err = Load(fsys, "missing.css"); err == nil {
		t.Error("missing file: no error")
	}
}

func TestPropertiesForChromeTravelInTheSheet(t *testing.T) {
	sheet, warns := Parse("t.css", "textarea { resize: none; appearance: textfield }")
	if len(warns) > 0 {
		t.Fatalf("warnings:\n%s", warnings(warns))
	}
	if got := SheetText(sheet); got != "textarea { resize: none; appearance: textfield; }\n" {
		t.Errorf("sheet: %q", got)
	}
}
