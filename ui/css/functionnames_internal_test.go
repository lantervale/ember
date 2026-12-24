package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// A name in a custom function is the function's own where it has one, in a
// condition as in a var(), and a property of the element reads the element's
// names, though a function was the first to ask for it.
func TestANameIsReadWhereItIsWritten(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		functions string
		declared  string
		want      float32
	}{
		"a condition reads the function's local": {
			"@function --f() { --x: 3px; result: if(style(--x: 3px): 1px; else: 2px) }",
			"--x: var(--x); width: --f()",
			1,
		},
		"a condition reads the function's parameter": {
			"@function --f(--x) { result: if(style(--x): 1px; else: 2px) }",
			"--x: var(--x); width: --f(3px)",
			1,
		},
		"a condition reads the element's where the function has none": {
			"@function --f() { result: if(style(--x: 3px): 1px; else: 2px) }",
			"--x: 3px; width: --f()",
			1,
		},
		"a range reads the function's local": {
			"@function --f() { --x: 3px; result: if(style(--x < 5px): 1px; else: 2px) }",
			"--x: 9px; width: --f()",
			1,
		},
		"the element's property is not read through the function that asks": {
			"@function --f() { --y: 8px; result: var(--x) }",
			"--a: --f(); --x: var(--y); --y: 5px; width: var(--a)",
			5,
		},
		"nor through its parameter": {
			"@function --f(--y) { result: var(--x) }",
			"--a: --f(8px); --x: var(--y); --y: 5px; width: var(--a)",
			5,
		},
		"a cycle of the element is not the function's": {
			"@function --f() { --x: 3px; result: if(style(--x): 1px; else: 2px) }",
			"--a: --f(); --x: var(--x); width: var(--a)",
			1,
		},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sheet, warnings := Parse("names.css", test.functions+" #d { "+test.declared+" }", Browser())
			require.Empty(t, warnings)
			d := el(dom.Div, "d")

			cascade.Compute(page(d), []*Sheet{sheet})

			assert.Equal(t, computed.Px(test.want), styleOf(d).Size.Width)
		})
	}
}
