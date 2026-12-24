package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestATemplateWithNoSourceIsWrittenFromItsValue(t *testing.T) {
	t.Parallel()
	p := languageProps["grid-template-columns"]

	for text, want := range map[string]string{
		"none":                               "none",
		"1fr AUTO 20px":                      "1fr auto 20px",
		"[a b] 1fr [c] minmax(0, 2fr) [d]":   "[a b] 1fr [c] minmax(0px, 2fr) [d]",
		"repeat(3, 1fr)":                     "repeat(3, 1fr)",
		"repeat(auto-fill, [x] 10em 5% [y])": "repeat(auto-fill, [x] 10em 5% [y])",
		"5px repeat(auto-fit, 5em)":          "5px repeat(auto-fit, 5em)",
		"subgrid":                            "subgrid",
		"subgrid [a] [b c]":                  "subgrid [a] [b c]",
		"subgrid repeat(2, [a] [b]) [c]":     "subgrid repeat(2, [a] [b]) [c]",
		"subgrid repeat(auto-fill, [a] [b])": "subgrid repeat(auto-fill, [a] [b])",
	} {
		specified, ok := p.read(namesValue(t, "grid-template-columns: "+text))
		require.True(t, ok, text)

		assert.Equal(t, want, p.write(specified), text)
	}
}
