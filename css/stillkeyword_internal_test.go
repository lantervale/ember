package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

func TestEveryWayTextRunsIsStoredAndInherited(t *testing.T) {
	t.Parallel()
	type ways struct {
		direction computed.Direction
		mode      computed.WritingMode
		bidi      computed.UnicodeBidi
	}
	waysOf := func(c *computed.Computed) ways {
		return ways{direction: c.Dir, mode: c.Mode, bidi: c.Bidi}
	}

	for property, words := range map[string]map[string]ways{
		"direction": {
			"ltr": {direction: computed.LTR},
			"rtl": {direction: computed.RTL},
		},
		"writing-mode": {
			"horizontal-tb": {mode: computed.HorizontalTB},
			"vertical-rl":   {mode: computed.VerticalRL},
			"vertical-lr":   {mode: computed.VerticalLR},
			"sideways-rl":   {mode: computed.SidewaysRL},
			"sideways-lr":   {mode: computed.SidewaysLR},
			"lr":            {mode: computed.HorizontalTB},
			"lr-tb":         {mode: computed.HorizontalTB},
			"rl":            {mode: computed.HorizontalTB},
			"rl-tb":         {mode: computed.HorizontalTB},
			"tb":            {mode: computed.VerticalRL},
			"tb-rl":         {mode: computed.VerticalRL},
		},
		"unicode-bidi": {
			"normal":           {bidi: computed.BidiNormal},
			"embed":            {bidi: computed.BidiEmbed},
			"isolate":          {bidi: computed.BidiIsolate},
			"bidi-override":    {bidi: computed.BidiOverride},
			"isolate-override": {bidi: computed.BidiIsolateOverride},
			"plaintext":        {bidi: computed.BidiPlaintext},
		},
	} {
		assert.NotNil(t, languageProps[property].read, "%s is read once, at parse", property)
		for text, want := range words {
			style := resolvedOn(t, cascade.Element{}, property+": "+text)

			assert.Equal(t, want, waysOf(style), "%s: %s", property, text)
			assert.Equal(t, want, waysOf(inheriting(t, style, property)), "%s: %s, inherited", property, text)
		}
	}
}
