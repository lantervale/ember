package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestTheSharesOfACrossFadeFillTheRemainderAndScaleDown(t *testing.T) {
	given := func(v float32) computed.Fade { return computed.Fade{Share: v, Shared: true} }
	free := computed.Fade{}
	for _, c := range []struct {
		name  string
		fades []computed.Fade
		want  []float32
	}{
		{"two given", []computed.Fade{given(0.5), given(0.5)}, []float32{0.5, 0.5}},
		{"one free takes the rest", []computed.Fade{free, given(0.3)}, []float32{0.7, 0.3}},
		{"over the whole, scaled down", []computed.Fade{given(1), given(1)}, []float32{0.5, 0.5}},
		{"under the whole, the rest clear", []computed.Fade{given(0.2), given(0.2)}, []float32{0.2, 0.2}},
		{"all free, even", []computed.Fade{free, free, free}, []float32{1.0 / 3, 1.0 / 3, 1.0 / 3}},
	} {
		assert.InDeltaSlice(t, c.want, computed.Shares(c.fades), 1e-6, c.name)
	}
}
