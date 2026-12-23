package css //nolint:testpackage // reads a nest's written form off the parser

import "testing"

// A style rule holding rules is written as CSSOM writes it: its
// declarations and each rule in it on a line of their own, two spaces
// in, a nested rule's selectors relative to it with their &, an invalid
// nested rule left out (css/css-nesting/parsing.html and cssom.html).
func TestARuleHoldingRulesIsWrittenAsCSSOMWritesIt(t *testing.T) {
	for src, want := range map[string]string{
		".foo { > .bar { color: green; } }":               ".foo {\n  & > .bar { color: green; }\n}",
		".foo { color: red; .bar { color: green; } }":     ".foo {\n  color: red;\n  & .bar { color: green; }\n}",
		".foo { + .bar, .foo, > .baz { color: green } }":  ".foo {\n  & + .bar, & .foo, & > .baz { color: green; }\n}",
		".foo { div& { } }":                               ".foo {\n  div& { }\n}",
		".foo { &:is(.bar, &.baz) { color: green } }":     ".foo {\n  &:is(.bar, &.baz) { color: green; }\n}",
		".foo { & .bar & .baz & .qux { color: green } }":  ".foo {\n  & .bar & .baz & .qux { color: green; }\n}",
		".foo, .bar { & + .baz, &.qux { color: green } }": ".foo, .bar {\n  & + .baz, &.qux { color: green; }\n}",
		".foo { &div { color: green } }":                  ".foo { }",
		".a { & { --x:1; } --x:2; }":                      ".a {\n  & { --x: 1; }\n  --x: 2;\n}",
		".a { color: red; @media screen { & div { font-size: 10px; } } }": ".a {\n  color: red;\n  @media screen {\n" +
			"  & div { font-size: 10px; }\n}\n}",
		".a { .b { .c { color: red } } }":    ".a {\n  & .b {\n  & .c { color: red; }\n}\n}",
		".foo { > & .bar { color: green } }": ".foo {\n  & > & .bar { color: green; }\n}",
		".foo { + .bar & { color: green } }": ".foo {\n  & + .bar & { color: green; }\n}",
		".a { color: red; & .b { color: green; } z-index: 3; & .c { color: blue; } }": ".a {\n  color: red;\n" +
			"  & .b { color: green; }\n  z-index: 3;\n  & .c { color: blue; }\n}",
		"div { @media screen { } }": "div {\n  @media screen {\n}\n}",
	} {
		parts, _ := ParseRules("t.css", src, Browser())
		if len(parts) != 1 {
			t.Errorf("%q is %d rules", src, len(parts))
			continue
		}
		if got := RuleWritten(parts[0]); got != want {
			t.Errorf("%q is written\n%s\nwant\n%s", src, got, want)
		}
	}
}

// A rule holding no rule is written as it was.
func TestARuleHoldingNoRuleIsWrittenAsItWas(t *testing.T) {
	parts, _ := ParseRules("t.css", ".a { color: red; }", Browser())
	if got := RuleWritten(parts[0]); got != ".a { color: red; }" {
		t.Errorf("written %q", got)
	}
}
