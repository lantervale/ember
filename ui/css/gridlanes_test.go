package css //nolint:testpackage // tests the unexported grammar and writers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestTheGridLanesLonghandsTakeWhatChromeTakes(t *testing.T) {
	valid := map[string][]string{
		"grid-lanes-direction": {"normal", "row", "column", "row track-reverse", "column fill-reverse",
			"row track-reverse fill-reverse", "column fill-reverse track-reverse"},
		"grid-lanes-pack": {"normal", "dense"},
		"fit-tolerance":   {"normal", "infinite", "0", "1px", "4%", "calc(2em + 3ex)"},
	}
	for name, values := range valid {
		for _, value := range values {
			assert.NoError(t, validate(name, componentsOf(value)), "%s: %s", name, value)
		}
	}
	invalid := map[string][]string{
		"grid-lanes-direction": {"auto", "row-reverse", "column reverse", "normal track-reverse",
			"row fill-reverse fill-reverse", "track-reverse row"},
		"grid-lanes-pack": {"auto", "normal dense", "pack"},
		"fit-tolerance":   {"auto", "10", "10px 20px", "1fr", "-1px", "-10%", "normal infinite"},
	}
	for name, values := range invalid {
		for _, value := range values {
			assert.Error(t, validate(name, componentsOf(value)), "%s: %s", name, value)
		}
	}
}

func TestTheGridLanesLonghandsCompute(t *testing.T) {
	d := el(dom.Div, "d")
	root := page(d)
	cascade.Compute(root, []*Sheet{sheet(t, `#d {
  font-size: 10px; grid-lanes-direction: row track-reverse fill-reverse; grid-lanes-pack: dense;
  fit-tolerance: 2em;
}`)})
	s := styleOf(d)
	assert.Equal(t, computed.LanesDirection{Row: true, TrackReverse: true, FillReverse: true}, s.Lanes)
	assert.True(t, s.LanesDense)
	assert.Equal(t, computed.Px(20), s.FitTolerance.Length)
	assert.Equal(t, "row fill-reverse track-reverse", lanesDirectionText(s), "fill-reverse first, as Chrome writes it")

	plain := el(dom.Div, "p")
	cascade.Compute(page(plain), nil)
	assert.Equal(t, "normal", lanesDirectionText(styleOf(plain)))
	assert.Equal(t, "normal", fitToleranceText(styleOf(plain)))
}
