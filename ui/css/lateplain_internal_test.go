package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

// A plain longhand read through variables settles late, as width does.
func TestAPlainLonghandReadThroughVariablesIsLateAtParse(t *testing.T) {
	t.Parallel()

	late := map[string]bool{
		"cursor: var(--c)":                             true,
		"text-overflow: var(--t, ellipsis)":            true,
		"font-family: var(--f), serif":                 true,
		"grid-auto-flow: env(nope, dense)":             true,
		"column-span: attr(data-span)":                 true,
		"-webkit-box-ordinal-group: sibling-index()":   true,
		"cursor: pointer":                              false,
		"cursor: if(style(--x): grab; else: var(--c))": false,
		"text-overflow: --tail(var(--t))":              false,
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

// Settling a plain longhand late computes what the token path computed:
// the same sheet, once as parsed and once with its late values taken away
// so the element substitutes the tokens, gives one style.
func TestALatePlainValueComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ vars, decls string }{
		{"--c: grab; --t: ellipsis; --f: \"Go Mono\", serif",
			"cursor: var(--c); text-overflow: var(--t); font-family: var(--f)"},
		{"--flow: dense column; --s: all", "grid-auto-flow: var(--flow); column-span: var(--s)"},
		{"--u: none; --l: underline line-through", "user-select: var(--u); text-decoration-line: var(--l)"},
		{"--n: 3", "-webkit-box-ordinal-group: var(--n); -webkit-line-clamp: var(--n)"},
		{"--r: round space", "border-image-repeat: var(--r); list-style-position: var(--none, inside)"},
		{"--k: inherit", "cursor: var(--k); font-family: var(--k)"},
		{"--k: initial", "user-select: var(--k); text-overflow: var(--k)"},
		{"--c: 12px", "cursor: var(--c); column-span: var(--nothing)"},
		{"--i: sibling-index()", "-webkit-box-ordinal-group: var(--i); column-span: var(--i)"},
	} {
		sheet := "div { " + c.vars + " } .p { " + c.decls + " } p { cursor: grab; font-family: serif; user-select: none }"
		late := plainStyleUnder(t, sheet, false)
		tokens := plainStyleUnder(t, sheet, true)

		assert.Equal(t, tokens, late, "%s with %s", c.decls, c.vars)
	}
}

// A width that adds the element's place and its siblings' count settles
// late through one calc(): 9px on the first of two siblings, 12px on the
// second (engine-core's line for the late values).
func TestAWidthOfBothSiblingFunctionsSettlesLate(t *testing.T) {
	t.Parallel()

	widths := widthsUnder(t, `div { width: calc((sibling-index() + sibling-count()) * 3px) }`, "a", "b")

	assert.Equal(t, float32(9), widths["a"].Px, "(1 + 2) * 3px")
	assert.Equal(t, float32(12), widths["b"].Px, "(2 + 2) * 3px")
}

// plainStyleUnder is the computed style of a p of class p, the second of
// three in a div, under sheet; with tokens, each late value is taken away so
// the element substitutes the tokens itself.
func plainStyleUnder(t *testing.T, sheet string, tokens bool) *computed.Computed {
	t.Helper()
	sh, warns := Parse("plain.css", sheet, Browser())
	require.Empty(t, warns)
	if tokens {
		for r := range sh.Rules {
			for i := range sh.Rules[r].Declarations() {
				d := &sh.Rules[r].Declarations()[i]
				if d.Late() == nil {
					continue
				}
				*d = rules.NewDeclaration(rules.Parts{Name: d.Name(), Source: d.Source(), Origin: d.Origin()})
			}
		}
	}
	p := el(dom.P, "p", "p")
	div := el(dom.Div, "d")
	div.Append(el(dom.P, "a"), p, el(dom.P, "b"))
	Compute(page(div), []*Sheet{sh})

	return styleOf(p)
}
