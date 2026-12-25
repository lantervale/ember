package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/css"
)

func TestAFontFaceIsRankedByItsLayerAcrossSheets(t *testing.T) {
	site, warns := css.Parse("site.css", `@layer base, theme;
@font-face { font-family: a; src: url(a.ttf); }
@layer theme { @font-face { font-family: b; src: url(b.ttf); } }
@layer base { @layer inner { @font-face { font-family: c; src: url(c.ttf); } } }`, css.Browser())
	require.Empty(t, warns)
	more, warns := css.Parse("more.css", `@layer base { @font-face { font-family: d; src: url(d.ttf); } }`, css.Browser())
	require.Empty(t, warns)

	ranks := cascade.FontFaceRanks([]*css.Sheet{site, more})
	require.Len(t, ranks, 2)
	require.Len(t, ranks[0], 3)
	require.Len(t, ranks[1], 1)
	assert.Zero(t, ranks[0][0], "no layer: over every layer")
	theme, base, inner := ranks[0][1], ranks[1][0], ranks[0][2]
	assert.Positive(t, theme)
	assert.Less(t, theme, base, "theme, named last, wins over base")
	assert.Less(t, base, inner, "base's own rules win over its inner layer's")
}
