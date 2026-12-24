package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAMovingPaletteIsTheMixTheLanguageWrites(t *testing.T) {
	t.Parallel()

	for _, at := range []float32{0.001, 0.25, 1.0 / 3, 0.5, 0.7, 0.999} {
		tr, root, d, sheets := animationPage(t, `
			@keyframes dusk { from { font-palette: normal } to { font-palette: --dusk } }
			div { animation: dusk 1s linear }
		`)
		tr.Step(at)
		tr.Compute(root, sheets)
		moved := styleOf(d).Font.Palette

		mix, err := readPaletteMix(componentsOf(moved)[0])
		require.NoError(t, err, moved)

		assert.Equal(t, mix.text(true), moved)
		assert.Len(t, mix.shares, 2, moved)
	}
}
