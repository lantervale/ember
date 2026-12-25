package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

// A custom function whose parameter's default calls it, straight or through
// another function, is in a cycle: the call is invalid, whatever the result
// says, and does not call itself without end (ember#1049). A call given as an
// argument is worked out before the function is entered, so it is none. From
// WPT's css-mixins/functions/dashed-function-cycles.html.
func TestAFunctionCalledByItsOwnDefaultIsInACycle(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		sheet string
		want  string
	}{
		{
			name: "its own default",
			sheet: `
@function --f(--x, --y: --f(13px)) {
	result: 10px;
}
#target {
	--tmp: --f(42px);
	--actual: var(--tmp, invalid);
}`,
			want: "invalid",
		},
		{
			name: "the default of a function its default calls",
			sheet: `
@function --f(--x: --g()) {
	result: 10px;
}
@function --g(--x: --f()) {
	result: 20px;
}
#target {
	--tmp: --f();
	--actual: var(--tmp, invalid);
}`,
			want: "invalid",
		},
		{
			name: "the result of a function its default calls",
			sheet: `
@function --f(--x: --g()) {
	result: 10px;
}
@function --g() {
	result: --f();
}
#target {
	--tmp: --f();
	--actual: var(--tmp, invalid);
}`,
			want: "invalid",
		},
		{
			name: "a default left unused, its argument given",
			sheet: `
@function --f(--x, --y: --f(13px)) {
	result: var(--y);
}
#target {
	--actual: --f(1px, 2px);
}`,
			want: "2px",
		},
		{
			name: "a call of the function given as its argument",
			sheet: `
@function --f(--x, --y: 5px) {
	result: var(--x) var(--y);
}
#target {
	--actual: --f(--f(1px));
}`,
			want: "1px 5px 5px",
		},
		{
			name: "a default that calls another function twice",
			sheet: `
@function --f(--x: --g(1px), --y: --g(2px)) {
	result: var(--x) var(--y);
}
@function --g(--x) {
	result: var(--x);
}
#target {
	--actual: --f();
}`,
			want: "1px 2px",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			target := with(el(dom.Div, "target"), dom.NewText("one"))
			root := page(target)
			sheets := []*Sheet{sheet(t, c.sheet)}

			cascade.NewTransitions().Compute(root, sheets)

			assert.Equal(t, c.want, customTextOf(styleOf(target), "--actual"))
		})
	}
}
