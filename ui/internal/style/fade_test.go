package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestTheSharesOfACrossFadeFillTheRemainderAndScaleDown(t *testing.T) {
	given := func(v float32) style.Fade { return style.Fade{Share: v, Shared: true} }
	free := style.Fade{}
	for _, c := range []struct {
		name  string
		fades []style.Fade
		want  []float32
	}{
		{"two given", []style.Fade{given(0.5), given(0.5)}, []float32{0.5, 0.5}},
		{"one free takes the rest", []style.Fade{free, given(0.3)}, []float32{0.7, 0.3}},
		{"over the whole, scaled down", []style.Fade{given(1), given(1)}, []float32{0.5, 0.5}},
		{"under the whole, the rest clear", []style.Fade{given(0.2), given(0.2)}, []float32{0.2, 0.2}},
		{"all free, even", []style.Fade{free, free, free}, []float32{1.0 / 3, 1.0 / 3, 1.0 / 3}},
	} {
		assert.InDeltaSlice(t, c.want, style.Shares(c.fades), 1e-6, c.name)
	}
}
