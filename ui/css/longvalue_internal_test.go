package css

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

// doubled is a chain of custom properties, --v0 the text first and each
// other as link writes the one before.
func doubled(first string, links int, link func(before string) string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "--v0: %s;\n", first)
	for i := range links {
		fmt.Fprintf(&b, "--v%d: %s;\n", i+1, link(fmt.Sprintf("var(--v%d)", i)))
	}

	return b.String()
}

// A value var() makes longer than Chrome allows is invalid at computed-value
// time, so a chain of properties that each hold the one before twice takes no
// more memory than that (ember#1049). From WPT's
// css-variables/variable-exponential-blowup.html.
func TestAValueSubstitutedPastTheLimitIsInvalid(t *testing.T) {
	t.Parallel()

	const text = `"Something really really really long"`
	cases := []struct {
		name string
		link func(before string) string
	}{
		{"side by side", func(before string) string { return before + " " + before }},
		{"in a function each", func(before string) string { return "f(" + before + ") f(" + before + ")" }},
		{"from a fallback", func(before string) string { return "var(--none, " + before + ") " + before }},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			target := with(el(dom.Div, "target"), dom.NewText("one"))
			root := page(target)
			chain := doubled(text, 31, c.link)
			sheets := []*Sheet{sheet(t, "#target {\n"+chain+"--end: var(--v31, fallback);\n}")}

			cascade.NewTransitions().Compute(root, sheets)

			longest := 0
			for i := range 32 {
				value := customTextOf(styleOf(target), fmt.Sprintf("--v%d", i))
				longest = max(longest, len(value))
			}
			assert.Greater(t, longest, maxValueText/3, "the values under the limit stay")
			assert.LessOrEqual(t, longest, maxValueText)
			assert.Equal(t, "fallback", customTextOf(styleOf(target), "--end"))
		})
	}
}
