package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

func TestARadialSizeIsRefusedWhereCSSHasNoValueForIt(t *testing.T) {
	t.Parallel()
	px := func(n float64) values.Size { return values.NewSize(computed.Fixed, values.Pixels(n)) }
	pct := func(n float64) values.Size { return values.NewSize(computed.Fixed, values.Pct(n)) }

	em := func(n float64) values.Size { return values.NewSize(computed.Fixed, values.Ems(n)) }
	sum := func(sizes ...values.Size) values.Size {
		total := px(0)
		for _, size := range sizes {
			total, _ = total.Plus(size)
		}

		return total
	}

	assert.False(t, refusedRadii(nil), "an extent keyword")
	assert.False(t, refusedRadii([]values.Size{px(20)}), "a circle's radius")
	assert.False(t, refusedRadii([]values.Size{px(20), pct(30)}), "an ellipse's radii")
	assert.True(t, refusedRadii([]values.Size{pct(50)}), "a circle's radius in a percentage")
	assert.True(t, refusedRadii([]values.Size{pct(0)}), "even one of nothing")
	assert.True(t, refusedRadii([]values.Size{sum(px(10), pct(5))}), "or a sum holding one")
	assert.True(t, refusedRadii([]values.Size{px(-20)}), "below nothing")
	assert.True(t, refusedRadii([]values.Size{px(20), pct(-1)}))
	assert.False(t, refusedRadii([]values.Size{sum(px(10), px(-30))}), "a sum below nothing is held to 0")
	assert.False(t, refusedRadii([]values.Size{sum(em(1), px(-30))}))
	assert.True(t, refusedRadii([]values.Size{values.NewSize(computed.Auto, values.Dim{})}), "no length")
}

func TestAHintIsRefusedOutOfPlace(t *testing.T) {
	t.Parallel()
	colour := values.Stop{}
	hint := values.Stop{Hint: true, Placed: true}

	assert.False(t, misplacedHint([]values.Stop{colour, hint, colour}))
	assert.False(t, misplacedHint([]values.Stop{colour, hint, colour, hint, colour}))
	assert.True(t, misplacedHint([]values.Stop{hint, colour, colour}), "before the first stop")
	assert.True(t, misplacedHint([]values.Stop{colour, colour, hint}), "after the last")
	assert.True(t, misplacedHint([]values.Stop{colour, hint, hint, colour}), "two in a row")
}
