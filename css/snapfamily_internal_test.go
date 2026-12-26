package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

func TestTheScrollSnapLonghandsAreReadByTheirWordsAlone(t *testing.T) {
	t.Parallel()
	_, ok := readSnapType(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
	_, ok = readSnapAlign(nil)
	assert.False(t, ok)

	assert.NotNil(t, languageProps[computed.PropSnapType].read, "a declaration reads it once, at parse")
	assert.NotNil(t, languageProps[computed.PropSnapAlign].read)
}

func TestTheScrollSnapLonghandsAreStoredAndInheritedWhole(t *testing.T) {
	t.Parallel()
	snapOf := func(c *computed.Computed) computed.Snap {
		return computed.Snap{
			Type:      c.Snap.Type,
			Mandatory: c.Snap.Mandatory,
			AlignX:    c.Snap.AlignX,
			AlignY:    c.Snap.AlignY,
		}
	}

	for property, forms := range map[string]map[string]computed.Snap{
		computed.PropSnapType: {
			"none":           {},
			"x":              {Type: computed.SnapX},
			"y":              {Type: computed.SnapY},
			"block":          {Type: computed.SnapY},
			"inline":         {Type: computed.SnapX},
			"both":           {Type: computed.SnapX | computed.SnapY},
			"y proximity":    {Type: computed.SnapY},
			"x mandatory":    {Type: computed.SnapX, Mandatory: true},
			"both mandatory": {Type: computed.SnapX | computed.SnapY, Mandatory: true},
		},
		computed.PropSnapAlign: {
			"none":         {},
			"start":        {AlignY: computed.SnapStart, AlignX: computed.SnapStart},
			"start center": {AlignY: computed.SnapStart, AlignX: computed.SnapCenter},
			"center end":   {AlignY: computed.SnapCenter, AlignX: computed.SnapEnd},
			"none end":     {AlignX: computed.SnapEnd},
		},
	} {
		for value, want := range forms {
			style := resolvedOn(t, cascade.Element{}, property+": "+value)

			assert.Equal(t, want, snapOf(style), "%s: %s", property, value)
			assert.Equal(t, want, snapOf(inheriting(t, style, property)), "%s: %s, inherited", property, value)
		}
	}
}
