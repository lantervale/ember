package cut

import (
	"go/parser"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAMethodCalledTokenIsNotTheType(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"Token{}":                true,
		"component.Token":        true,
		"decoder.Token()":        false,
		"decoder.Token(Token{})": true,
	}

	for source, want := range cases {
		expression, err := parser.ParseExpr(source)
		require.NoError(t, err)

		assert.Equal(t, want, names(expression, []string{"Token"}), source)
	}
}
