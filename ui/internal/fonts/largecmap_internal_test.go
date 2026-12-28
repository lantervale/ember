package fonts

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/fontfile/fontfiletest"
)

// A page's own font may have such a cmap too.
func TestAWebFontOfALargeCmapIsRead(t *testing.T) {
	parsed, err := Parse(fontfiletest.LargeCmap(40000))

	require.NoError(t, err)
	assert.True(t, parsed.LargeCmap())
}

// macOS's Songti TC has 22,168 groups, and the text of Taiwan and Hong Kong was drawn in the face
// of the mainland, the next in the table.
func TestTraditionalChineseInSerifIsDrawnInItsOwnFace(t *testing.T) {
	installed := ScanSystem().Wait()
	family := installed.family("Songti TC")
	if family == nil {
		t.Skip("this machine has no Songti TC")
	}

	s := Builtin()
	s.SetInstalled(installed)
	s.SetSystemFallback(true)
	s.Await()
	context := fallbackContext{locale: localeZhHant, class: classSerif}
	for _, r := range "漢書龍，𠀋" {
		face, settled := s.choose(r, context)

		require.True(t, settled)
		require.NotNil(t, face, "%c", r)
		if r != '𠀋' {
			assert.Equal(t, "Songti TC", face.Family, "%c", r)
		}
		assert.True(t, s.hasGlyph(face, r), "%c", r)
	}
}
