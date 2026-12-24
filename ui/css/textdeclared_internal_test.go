package css

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestATextLonghandWithNoSourceIsWrittenFromItsValue(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]string{
		"font-style: normal":                      "normal",
		"font-style: ITALIC":                      "italic",
		"font-style: oblique":                     "oblique",
		"font-style: oblique 20deg":               "oblique 20deg",
		"font-synthesis-weight: none":             "none",
		"font-synthesis-style: oblique-only":      "oblique-only",
		"font-synthesis-small-caps: auto":         "auto",
		"font-synthesis-position: none":           "none",
		"-webkit-font-smoothing: auto":            "auto",
		"-webkit-font-smoothing: antialiased":     "antialiased",
		"-webkit-text-fill-color: currentcolor":   "currentcolor",
		"-webkit-text-fill-color: red":            "rgb(255, 0, 0)",
		"line-clamp: none":                        "none",
		"line-clamp: 3 no-ellipsis":               "3 no-ellipsis",
		"line-clamp: auto":                        "auto",
		"overflow-wrap: break-word":               "break-word",
		"overflow-wrap: anywhere":                 "anywhere",
		"text-box-edge: auto":                     "auto",
		"text-box-edge: cap alphabetic":           "cap alphabetic",
		"text-indent: each-line 2em hanging":      "2em hanging each-line",
		"text-indent: calc(1em + 10%)":            "calc(10% + 1em)",
		"vertical-align: middle":                  "middle",
		"vertical-align: -webkit-baseline-middle": "-webkit-baseline-middle",
		"vertical-align: 10%":                     "10%",
	} {
		name, _, _ := strings.Cut(text, ":")
		p := bothHalves[name]
		specified, ok := p.read(namesValue(t, text))
		require.True(t, ok, text)

		assert.Equal(t, want, p.write(specified), text)
	}
}
