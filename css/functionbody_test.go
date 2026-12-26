package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

// What a function's body declares is checked as a value of any type, never important:
// Chrome 158's answers, where A is what the declaration before says.
func TestAMalformedDeclarationInAFunctionIsDropped(t *testing.T) {
	t.Parallel()

	tests := []struct {
		declarations string
		want         string
	}{
		{declarations: "result: --f(,)", want: "A"},
		{declarations: "result: --f({})", want: "A"},
		{declarations: "result: --f(a,)", want: "A"},
		{declarations: "result: B !important", want: "A"},
		{declarations: "result: !", want: "A"},
		{declarations: "result: ]", want: "A"},
		{declarations: "--v: --f(!); result: var(--v)", want: "A"},
		{declarations: "result: --(1)", want: "--(1)"},
		{declarations: "result: {}", want: "{}"},
		{declarations: "result:", want: ""},
		{declarations: "result: --f(B)", want: "B"},
	}

	for _, test := range tests {
		t.Run(test.declarations, func(t *testing.T) {
			t.Parallel()

			sheet, _ := css.Parse("t.css", `
				@function --f(--q: K) { result: var(--q); }
				@function --r() { --v: A; result: A; `+test.declarations+` }
				p { --a: --r(); }
			`)

			assert.Equal(t, test.want, computedUnder(sheet, "--a"))
		})
	}
}
