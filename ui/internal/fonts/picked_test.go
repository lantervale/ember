package fonts //nolint:testpackage // tests unexported internals

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gobold"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestAFontIsPickedOnceUntilTheFacesChange(t *testing.T) {
	s := Builtin()
	f := computed.Font{Family: []string{"Nothing", "serif"}, Weight: 400}

	first := s.Face(f)
	again := s.Face(f)

	assert.Same(t, first, again)
	assert.Len(t, s.picked, 1, "the pick is kept by the font's key")

	require.NoError(t, s.Add("Nothing", 400, false, gobold.TTF))

	assert.Empty(t, s.picked, "a face added drops the picks")
	assert.Equal(t, "Nothing", s.Face(f).Family, "the font is picked again among the new faces")
}
