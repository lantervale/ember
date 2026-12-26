package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/style"
)

func TestAKeyframeHasItsOwnEasingAndCompositeOnlyWhereItSaysSo(t *testing.T) {
	t.Parallel()
	plain := style.Frame(0.5, style.Opacity(0.5), style.Width(style.Px(10)))
	own := plain.Eased(style.Bezier(0, 0.8, 1, 0.8)).Composed(style.ComposeAccumulate)

	assert.InDelta(t, 0.5, plain.Offset, 0)
	assert.Len(t, plain.Declarations, 2)
	_, eased := plain.Easing()
	assert.False(t, eased, "the animation's own")
	_, composed := plain.Composite()
	assert.False(t, composed)

	easing, eased := own.Easing()
	assert.True(t, eased)
	assert.Equal(t, style.Easing{Kind: style.CubicBezier, Curve: [4]float64{0, 0.8, 1, 0.8}}, easing)
	composite, composed := own.Composite()
	assert.True(t, composed)
	assert.Equal(t, style.ComposeAccumulate, composite)
	_, eased = plain.Easing()
	assert.False(t, eased, "Eased and Composed leave the first keyframe as it was")
}

func TestTheMadeEasings(t *testing.T) {
	t.Parallel()

	assert.Equal(t, style.Easing{Kind: style.Stepped, Steps: 4, Jump: style.JumpStart}, style.Steps(4, style.JumpStart))
	assert.Equal(t, style.Easing{Kind: style.Ease}, style.Easing{}, "the zero easing is ease")
}

func TestOpacityTakesANumber(t *testing.T) {
	t.Parallel()

	d := style.Opacity(0.5)

	assert.Equal(t, "opacity", d.Name())
	_, read := d.Specified()
	assert.True(t, read)
}
