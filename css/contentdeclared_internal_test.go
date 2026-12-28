package css

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAContentWithNoSourceIsWrittenFromItsValue(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]string{
		"content: normal": "normal",
		"content: none":   "none",
		`content: "a \"b\"" Open-Quote attr(TITLE)`: `"a \"b\"" open-quote attr(title)`,
		"content: counter(a) counter(b, square)":    "counter(a) counter(b, square)",
		`content: counters(a, ".", decimal)`:        `counters(a, ".", decimal)`,
		"content: url(a.png)":                       `url("a.png")`,
		"counter-reset: none":                       "none",
		"counter-reset: a b 3":                      "a 0 b 3",
		"counter-increment: a":                      "a 1",
		"counter-set: a calc(1 + sign(1em))":        "a calc(1 + sign(1em))",
		"list-style-type: none":                     "none",
		"list-style-type: SQUARE":                   "square",
		"list-style-type: lower-roman":              "lower-roman",
		`list-style-type: "- "`:                     `"- "`,
	} {
		name, _, _ := strings.Cut(text, ":")
		p := languageProps[name]
		specified, ok := p.read(namesValue(t, text))
		require.True(t, ok, text)

		assert.Equal(t, want, p.write(specified), text)
	}
}
