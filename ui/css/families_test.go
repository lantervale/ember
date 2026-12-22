package css //nolint:testpackage // reads the computed family list

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestAQuotedGenericKeywordStaysQuotedInTheFamilyList(t *testing.T) {
	families := familiesOf(nil, componentsOf(`"serif", serif, "Go Mono", Arial`))

	assert.Equal(t, []string{computed.QuotedFamily("serif"), "serif", "Go Mono", "Arial"}, families)
	assert.Equal(t, `"serif", serif, "Go Mono", Arial`, FontFamily(families))
}

func TestAFontFaceNamedByABareKeywordIsDropped(t *testing.T) {
	sheet, warnings := Parse("t.css", `
		@font-face { font-family: cursive; src: url(a.ttf); }
		@font-face { font-family: "cursive"; src: url(a.ttf); }
		@font-face { font-family: inherit; src: url(a.ttf); }`)

	faces := sheet.FontFaces()

	assert.Len(t, faces, 1)
	assert.Equal(t, "cursive", faces[0].Family)
	assert.NotEmpty(t, warnings)
}
