package fonts //nolint:testpackage // reads the faces a family picks

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestAQuotedGenericKeywordNamesAFamilyNotTheGeneric(t *testing.T) {
	ttf, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "shape", "testdata", "go-han.ttf"))
	require.NoError(t, err)
	s := Builtin()
	require.NoError(t, s.Add("serif", 400, false, ttf))

	quoted := s.Face(computed.Font{Family: []string{computed.QuotedFamily("serif")}, Size: 20, Weight: 400})
	generic := s.Face(computed.Font{Family: []string{"serif"}, Size: 20, Weight: 400})

	assert.Equal(t, "serif", quoted.Family)
	assert.Equal(t, "Go", generic.Family)
}

func TestABareGenericKeywordNeverFindsAFamilyOfItsName(t *testing.T) {
	ttf, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "shape", "testdata", "go-han.ttf"))
	require.NoError(t, err)
	s := Builtin()
	require.NoError(t, s.Add("cursive", 400, false, ttf))

	bare := s.Face(computed.Font{Family: []string{"cursive"}, Size: 20, Weight: 400})
	quoted := s.Face(computed.Font{Family: []string{computed.QuotedFamily("cursive")}, Size: 20, Weight: 400})

	assert.Equal(t, "Go", bare.Family)
	assert.Equal(t, "cursive", quoted.Family)
}
