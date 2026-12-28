package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The preludes of WPT's css-mixins/functions/at-function-parsing.html, and some more.
func TestAFunctionWithAMalformedPreludeIsNoRule(t *testing.T) {
	t.Parallel()

	for _, prelude := range []string{
		"--foo ()", "--foo (--x)", "foo()", "--foo",
		"--foo(--x: 10px !important)", "--foo(--x: var(--y, 10px)",
		"--foo(--x <length>: 10deg)", "--foo(--x <angle>: 10px)", "--foo(--x <color>: 10px)",
		"--foo(--x type(<color>+): red 5)", "--foo(--x type(auto | none): thing)",
		"--foo(--x <transform-list>#)", "--foo(--x <transform-list>+)",
		"--foo(--x *)", "--foo(--x !)", "--foo(--x 50px)", "--foo(--x <length> | auto)", "--foo(--x none | auto)",
		"--foo(--x <dino>)", "--foo(!)", "--foo(--x: !)", "--foo(--x type(!))", "--foo(,)", "--foo(,,,)",
		"--foo(--x, ;)", "--foo(;)", "--foo(])", "--foo(, --x])", "--foo(--x: ])", "--foo(--x: ,)",
		"--foo(--)", "--foo(--: 1px)", "--foo(--x <length>:)",
		"--foo(--x <length>: inherit)", "--foo(--x type(*): inherit)",
		"--foo(--x) !", "--foo(--x) ! <length>", "--foo(--x) returns <length>!", "--foo(--x) length",
		"--foo(--x) returns", "--foo(--x) returns *", "--foo(--x) returns <transform-list>#",
		"--foo(--x) returns <transform-list>+", "--foo(--x) returns auto | none", "--foo(--x): <length>",
		"--foo(--x): length", "--foo(--x) returneth <length>",
	} {
		t.Run(prelude, func(t *testing.T) {
			t.Parallel()

			rules, _ := ParseRules("t.css", "@function "+prelude+" {}", Browser())

			require.Len(t, rules, 1)
			assert.True(t, Refused(rules[0]))
			assert.Empty(t, definitionsOf(rules[0]).functions)
		})
	}
}

func TestAFunctionWithAPreludeInOrderIsARule(t *testing.T) {
	t.Parallel()

	for _, prelude := range []string{
		"--foo()", "--foo( )", "--foo( --x )", "--foo(--x auto)", "--foo(--x <angle>)", "--foo(--x <url>)",
		"--foo(--x <transform-list>)", "--foo(--x type(<length> | auto))", "--foo(--x type(*))",
		"--foo(--x <length>, --y, --z)", "--foo(--x : 10px)", "--foo(--x type(*): 10px)", "--foo(--x <length>: 10px, --y)",
		"--foo(--x <length>: 2em)", "--foo(--x <length>: calc(1px + 2vw))", "--foo(--x <color>: currentcolor)",
		"--foo(--x type(<length> | auto) : auto)", "--foo(--x:1px, --y, --z:2px)",
		"--foo(--x: var(--y, 10px))", "--foo(--x <length>: var(--y))", "--foo(--x <color>: rgb(1, 2, 3))",
		"--foo(--x: {1px, 2px})", "--foo(--x: --bar(1px, 2px))", "--foo(--x: inherit)", "--foo(--x:)", "--foo(--x type(*):)",
		"--foo(--x: --bar(,))", "--foo(--x <length>: --bar(,))", "--foo(--x: {})", "--foo(--x <number>: sibling-index())",
		"--foo(--x <length>#)", "--foo(--x <length>+)", "--foo(--x <transform-function>#)",
		"--foo(--x) returns type(*)", "--foo(--x) returns <length>+", "--foo(--x) returns type(foo | bar)",
		`--foo(--x I\ dent) returns type(I\ dent)`,
	} {
		t.Run(prelude, func(t *testing.T) {
			t.Parallel()

			rules, warnings := ParseRules("t.css", "@function "+prelude+" {}", Browser())

			require.Len(t, rules, 1)
			assert.Empty(t, warnings)
			assert.False(t, Refused(rules[0]))
			assert.Len(t, definitionsOf(rules[0]).functions, 1)
		})
	}
}

func TestAWordOfATypeKeepsItsEscapes(t *testing.T) {
	t.Parallel()

	read, err := parseSyntax(`I\ dent | <length>`)
	require.NoError(t, err)

	assert.Equal(t, "I dent", read.parts[0].keyword)
	assert.Equal(t, `I\ dent | <length>`, read.String())
}

// The calls of WPT's dashed-function-parsing.html and
// dashed-function-named-arg.tentative.html.
func TestAValueWithAMalformedCallIsDropped(t *testing.T) {
	t.Parallel()

	for _, call := range []string{
		"--f(!)", "--f( ! )", "--f(;)", "--f(])", "--f(url(\\\n))",
		"--f(red !important)", "--f({red !important})", "--f({red} !important)",
		"--f(a,)", "--f(,)", "--f( , )", "--f(a,,b)", "--f(a, ,b)",
		"--f(123 {})", "--f(1{})", "--f({}1)", "--f({} 1)", "--f(1, 2{})", "--f(1, {}2)",
		"--f({})", "--f(1, {})", "--f(1, { })",
		"--f(--name:)", "--f( --name : )", "--f(10px, --name: 1px)",
		"--()", "calc(1px + --())", "calc(1px + --f(,))", "--f(--g(,))", "var(--x, --f(,))",
	} {
		t.Run(call, func(t *testing.T) {
			t.Parallel()

			declarations, warnings := ParseInline("top: " + call)

			assert.Empty(t, declarations)
			assert.Len(t, warnings, 1)
		})
	}
}

func TestAValueWithACallInOrderIsKept(t *testing.T) {
	t.Parallel()

	for _, call := range []string{
		"--f()", "--f( )", "--f(auto ,100px ,#fff)", `--f("thing")`, "--f(var(--x, auto))", "--f(--g(), --h(--i()))",
		"--f({1}, 2)", "--f({ 1 }, 2)", "--f({1, 2, 3},{4})", "--f({,},{4})", "--f({{}},{4})", "--f({[]},{4})",
		"--f(--name)", "--f(--)", "--f(50px --name:)", "--f({--name:})", "--f(10px, { --name : })",
		"--f((!))", "--f([a; b])", "--f(--())",
	} {
		t.Run(call, func(t *testing.T) {
			t.Parallel()

			declarations, warnings := ParseInline("top: " + call)

			assert.Len(t, declarations, 1)
			assert.Empty(t, warnings)
		})
	}
}
