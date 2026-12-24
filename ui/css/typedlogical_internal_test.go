package css

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// A logical property is read at parse as the physical one it stands for, or
// settled late, and lands on the side its element's flow gives it, as reading
// its tokens there does.
func TestALogicalPropertyReadAtParseComputesAsItsTokensDo(t *testing.T) {
	t.Parallel()

	flows := []string{
		"",
		"direction: rtl",
		"writing-mode: vertical-rl",
		"writing-mode: sideways-lr; direction: rtl",
	}
	values := []string{
		"7px", "2em", "10%", "auto", "red", "solid", "hidden", "contain", "bevel", "thick", "calc(1px + 1em)",
		"var(--l)", "var(--none)", "inherit", "initial",
	}

	for _, name := range slices.Sorted(maps.Keys(logical)) {
		for _, value := range values {
			for _, flow := range flows {
				declared := "--l: 3px; border-style: solid; " + flow + "; " + name + ": " + value

				typed := logicalStyle(t, declared, false)
				tokens := logicalStyle(t, declared, true)

				assert.Equal(t, tokens, typed, "%s: %s under %q", name, value, flow)
			}
		}
	}
}

// logicalStyle is the computed style of an element that declares text, its
// logical declarations left with their tokens alone when tokens is set.
func logicalStyle(t *testing.T, declared string, tokens bool) *computed.Computed {
	t.Helper()
	sheet, _ := Parse("logical.css", "#outer { font-size: 20px } #inner { "+declared+" }", Browser())
	declarations := sheet.Rules[1].Declarations()
	for i := range declarations {
		d := &declarations[i]
		logical := d.WrittenName() != d.Name()
		if !logical || d.Keyword() != rules.NoKeyword {
			continue
		}

		_, read := d.Specified()
		_, shorthand := shorthands[d.Name()]
		require.True(t, read || shorthand || d.Late() != nil, "%s has no typed value", declarationText(d))
		if tokens {
			*d = tokensAlone(d)
		}
	}

	inner := el(dom.Div, "inner")
	outer := el(dom.Div, "outer")
	outer.Append(inner)
	Compute(page(outer), []*Sheet{sheet})

	return styleOf(inner)
}

func tokensAlone(d *Declaration) Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:       d.Name(),
		Logical:    d.WrittenName(),
		Flow:       d.Flow(),
		Origin:     d.Origin(),
		MayInherit: d.MayInherit(),
		Source:     d.Source(),
	})
}
