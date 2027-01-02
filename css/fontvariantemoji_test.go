package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestFontVariantEmojiIsInheritedAndResetByItsShorthands(t *testing.T) {
	t.Parallel()
	for style, want := range map[string]string{
		"":                              "emoji",
		"font-variant-emoji: text":      "text",
		"font-variant-emoji: unicode":   "unicode",
		"font-variant-emoji: initial":   "normal",
		"font-variant: small-caps":      "normal",
		"font-variant: text ruby":       "text",
		"font: 12px Go":                 "normal",
		"font-variant-emoji: auto":      "emoji",
		"font-variant-emoji: text text": "emoji",
	} {
		inner := html.Span(css.Style(style), ui.Text("☺"))
		doc := usual.Document(css.CSS("p { font-variant-emoji: emoji }"))
		doc.Body().Append(html.P(inner))
		doc.Layout(geom.V2(200, 200))

		got, ok := css.ComputedValue(doc, inner, "font-variant-emoji")

		require.True(t, ok)
		assert.Equal(t, want, got, style)
	}
}
