package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
)

// Chrome 158 drops each of these, and WPT's var-parsing.html, env-parsing.html and
// test_variable_legal_values.html those it has.
func TestADeclarationWithAMalformedReferenceIsDropped(t *testing.T) {
	t.Parallel()

	for _, declaration := range []string{
		"width: var()", "width: var( )", "width: var({})", "width: var({}, 10px)", "width: var(, 10px)", "width: var(,)",
		"width: var(--x {--y})", "width: var({--x} --y)", "width: var(--x {--y}, 10px)",
		"width: var(!)", "width: var(--x !)", "width: var(--x;)", "width: var(--x])", "width: var({!})",
		"width: var(--x, !)", "width: var(--x, ;)", "width: var(--x, ])", "width: var(--x, var())",
		"width: calc(var())", "width: if(style(--x): var())", "--p: var()", "--p: {var()}", "--p: var(, 10px)",
		"width: env()", "width: env({})", "width: env(, 10px)", "width: env(a {b})", "width: env(a !)",
		"width: env(a, !)", "width: env(a, var())", "--p: env()",
		"width: attr()", "width: attr(,)", "width: attr(a {px})", "width: attr(a, !)", "width: attr(a, ])",
		"width: var(--x) ]", "width: var(--x) !", "width: var(--x) (])",
		"--p: ]", "--p: )", "--p: (])", "--p: [)]", "--p: (})", "--p: !", "--p: url(a b)", "--: 1px",
	} {
		t.Run(declaration, func(t *testing.T) {
			t.Parallel()

			sheet, warnings := css.Parse("t.css", "p { "+declaration+"; left: 0 }", css.Browser())

			assert.Len(t, warnings, 1)
			require.Len(t, sheet.Rules, 1)
			kept := sheet.Rules[0].Declarations()
			require.Len(t, kept, 1)
			assert.Equal(t, "left", kept[0].Name())
		})
	}
}

func TestADeclarationWithAReferenceInOrderIsKept(t *testing.T) {
	t.Parallel()

	for _, declaration := range []string{
		"width: var(--x)", "width: var( --x )", "width: var(--x,)", "width: var(--x, )", "width: var(--x, a, b)",
		"width: var(--x, {a} b)", "width: var(--x, {a}, b)", "width: var(--x, {})", "width: var(--x, a {b})",
		"width: var(--x, {!})", "width: var(--x, (!))", "width: var(--x, --y: 1px)", "width: var(--x) @foo",
		"width: env(a)", "width: env(a,)", "width: env(a 1 2)", "width: env(a, {b} c)", "width: env(--a)",
		"width: attr(a)", "width: attr(a,)", "width: attr(a px)", "width: attr(a %)", "width: attr(a type(*), {b} c)",
		"width: if(else: {a} b)", "--p:", "--p: (!)", "--p: @media {}", "--p: {a} b", "--p: a var(--x) {b}", "--p: <!--",
		// names only the element knows, as WPT has them; Chrome 158 drops these
		"width: var(--x ())", "width: var({--x})", "width: var({--x, --y})", "width: var(var(--x))", "width: var(name)",
		"width: env(a ())",
		// words, not functions
		"font-family: Var", "font-family: env, attr",
	} {
		t.Run(declaration, func(t *testing.T) {
			t.Parallel()

			sheet, warnings := css.Parse("t.css", "p { "+declaration+"; left: 0 }", css.Browser())

			assert.Empty(t, warnings)
			require.Len(t, sheet.Rules, 1)
			assert.Len(t, sheet.Rules[0].Declarations(), 2)
		})
	}
}

// In a style attribute, where { } opens no nested rule.
func TestAValueWithAReferenceHoldsNoBlockBesideOtherParts(t *testing.T) {
	t.Parallel()

	for _, declaration := range []string{"width: a var(--x) {b}", "width: {b} var(--x)"} {
		kept, warnings := css.ParseInline(declaration, css.Browser())

		assert.Empty(t, kept, declaration)
		assert.Len(t, warnings, 1, declaration)
	}
}
