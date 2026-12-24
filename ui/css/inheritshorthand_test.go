package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/style"
)

func TestAShorthandSetToInheritIsOneDeclaration(t *testing.T) {
	for _, shorthand := range []string{"font", "border"} {
		declared, warns := css.ParseInline(shorthand + ": inherit")

		require.Empty(t, warns)
		require.Len(t, declared, 1)
		assert.Equal(t, shorthand, declared[0].Name())
		assert.Equal(t, style.Inherit, declared[0].Keyword())
		assert.True(t, declared[0].MayInherit())
	}
}
