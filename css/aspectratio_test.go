package css //nolint:testpackage // reads computed values off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestAspectRatioTakesAutoARatioOrBoth(t *testing.T) {
	for _, v := range []string{"auto", "2", "16 / 9", "1 / 0", "auto 1 / 2", "1 / 2 auto", "auto 0.5"} {
		assert.NoError(t, validate("aspect-ratio", componentsOf(v)), v)
	}
	for _, v := range []string{"auto auto", "-1", "1 / -2", "1 / 2 / 3", "auto 1 / 2 auto"} {
		assert.Error(t, validate("aspect-ratio", componentsOf(v)), v)
	}
}

func TestAspectRatioComputesToARatio(t *testing.T) {
	for _, c := range []struct {
		value, want string
		ratio       computed.Ratio
	}{
		{"auto", "auto", computed.Ratio{}},
		{"0.5", "0.5 / 1", computed.Ratio{W: 0.5, H: 1}},
		{"1 / 2", "1 / 2", computed.Ratio{W: 1, H: 2}},
		{"1 / 2 auto", "auto 1 / 2", computed.Ratio{W: 1, H: 2, Auto: true}},
		{"1 / 0", "1 / 0", computed.Ratio{W: 1, H: 0}},
	} {
		tr, _, d, _ := animationPage(t, "div { aspect-ratio: "+c.value+" }")

		got, _ := Inspect(tr.Element(d)).ComputedValue("aspect-ratio")

		assert.Equal(t, c.want, got, c.value)
		assert.Equal(t, c.ratio, styleOf(d).AspectRatio, c.value)
	}
}

func TestAspectRatioInterpolatesByItsLogarithm(t *testing.T) {
	for _, c := range []struct{ from, to, want string }{
		{"0.5", "2", "1 / 1"},
		{"1 / 2", "2 / 1", "1 / 1"},
		{"auto 1 / 2", "auto 2 / 1", "auto 1 / 1"},
		{"auto 1 / 1", "2 / 1", "2 / 1"},
		{"1 / 0", "1 / 1", "1 / 1"},
	} {
		tr, _, d, _ := animationPage(t, `@keyframes k { from { aspect-ratio: `+c.from+
			` } to { aspect-ratio: `+c.to+` } }
div { animation: k 2s linear -1s paused }`)

		got, _ := Inspect(tr.Element(d)).ComputedValue("aspect-ratio")

		assert.Equal(t, c.want, got, "%s to %s", c.from, c.to)
	}
}
