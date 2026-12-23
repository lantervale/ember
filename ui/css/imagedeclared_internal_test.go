package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// A picture given from Go is written as a declaration's text where it can
// be said, none and url() among them; a tree it cannot say writes "".
func TestAPictureWrittenInGoHasItsDeclarationText(t *testing.T) {
	t.Parallel()
	a, b := style.Picture("a.png"), style.Picture(`b "c".png`)
	gradient := specifiedImage{Kind: imgGradient, Gradient: &specifiedGradient{}}

	for want, d := range map[string]style.Declaration{
		`url("a.png")`:                           style.BackgroundImage(a),
		`url("a.png"), none, url("b \"c\".png")`: style.MaskImage(style.Layers(a, style.NoImage, b)),
		`none`:                                   style.BorderImageSource(style.NoImage),
		`url("b \"c\".png")`:                     style.ListStyleImage(b),
		``:                                       style.BackgroundImage(gradient),
		`none`:                                   style.MaskImage(style.Layers()),
		`url("a\a b\d c\c d.svg")`:               style.BackgroundImage(style.Picture("a\nb\rc\fd.svg")),
	} {
		sheet, warns := SheetOf("go", style.Rule(selector.Class("item"), d))
		require.Empty(t, warns)
		require.Len(t, sheet.Rules, 1)
		decls := sheet.Rules[0].Declarations()
		require.Len(t, decls, 1)

		assert.Equal(t, want, typedValueText(&decls[0]), d.Name())
	}
}
