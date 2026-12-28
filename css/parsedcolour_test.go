package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui/style"
)

func TestAColourReadInGoIsTheOneOfItsText(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"tomato", "RebeccaPurple", "transparent", "currentcolor", "#fc7", "#ffce7680"} {
		written, warns := css.ParseInline("color: " + text)
		require.Empty(t, warns)
		want, _ := written[0].Specified()

		got, err := style.ParseColor(text)

		require.NoError(t, err)
		assert.Equal(t, want, any(got), text)
	}
}
