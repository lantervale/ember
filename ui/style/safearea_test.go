package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// phone is an element of a page on a phone.
type phone struct{ rules.Element }

func (phone) Environment(name string) (any, bool) {
	points, known := map[string]float32{
		"safe-area-inset-top":    59,
		"safe-area-inset-right":  1,
		"safe-area-inset-bottom": 34,
		"safe-area-inset-left":   2,
		"keyboard-inset-height":  336,
	}[name]

	return points, known
}

func TestAnInsetIsWhatThePhoneCovers(t *testing.T) {
	t.Parallel()

	for points, inset := range map[float64]*style.Late[style.Size]{
		59:  style.SafeTop(),
		1:   style.SafeRight(),
		34:  style.SafeBottom(),
		2:   style.SafeLeft(),
		336: style.KeyboardHeight(),
	} {
		covered, valid := inset.For(phone{})

		require.True(t, valid)
		assert.Equal(t, style.Px(points), covered.Specified)
	}
}
