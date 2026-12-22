package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestResolveAddsPxAndPercent(t *testing.T) {
	v, ok := computed.Length{Kind: computed.Fixed, Px: -20, Percent: 100}.Resolve(300)
	assert.True(t, ok)
	assert.Equal(t, float32(280), v)
	_, ok = computed.Length{}.Resolve(300)
	assert.False(t, ok, "auto")
}

func TestInitialIsCSSs(t *testing.T) {
	c := computed.Initial()
	assert.Equal(t, computed.Inline, c.Display)
	assert.Equal(t, computed.BorderBox, c.BoxSizing)
	assert.Equal(t, computed.Auto, c.Size.Width.Kind)
	assert.Equal(t, computed.None, c.MaxSize.Width.Kind)
	assert.Equal(t, float32(1), c.Shrink)
	assert.True(t, c.LineHeight.Normal)
	assert.Equal(t, float32(1), c.Opacity)
	assert.True(t, c.ZAuto)
	assert.Equal(t, computed.Static, c.Position)
}

func TestMixIsASumOfTheTwoScaled(t *testing.T) {
	m := computed.Px(100).Mix(computed.Percent(50), 0.35)
	c := m.Calc.Value()
	for ref, want := range map[float32]float32{0: 65, 200: 65 + 35} {
		assert.InDelta(t, want, c.At(ref), 1e-4, "against %v", ref)
	}
	assert.True(t, m.IsPercent)
}

func TestPlusSumsTwoLengths(t *testing.T) {
	l := computed.Px(5).Plus(computed.Percent(10))
	assert.Equal(t, [2]float32{5, 10}, [2]float32{l.Px, l.Percent})
	m := computed.Px(100).Mix(computed.Percent(50), 0.5).Plus(computed.Px(10))
	c := m.Calc.Value()
	assert.InDelta(t, float32(50+25+10), c.At(100), 1e-4, "a calc() and a length")
}
