package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

// alignValue is the whole value of an alignment declaration, checked.
func alignValue(t *testing.T, declaration string) []Component {
	t.Helper()
	decls, warns := ParseInline(declaration, Browser())
	require.Empty(t, warns, declaration)
	require.Len(t, decls, 1, declaration)

	return items(sourceOf(&decls[0]).value())
}

func TestAnAlignmentIsReadWithNothingOfTheElement(t *testing.T) {
	t.Parallel()
	_, ok := readSelfAlign(nil)
	assert.False(t, ok, "a value of no component reads as nothing")

	s, ok := readSelfAlign(alignValue(t, "align-items: safe self-start"))
	assert.True(t, ok)
	assert.Equal(t, computed.AlignStart|computed.AlignSafe|computed.AlignOwnSide, s)
}

func TestEveryAlignmentLonghandIsStoredAndInherited(t *testing.T) {
	t.Parallel()
	type field func(*computed.Computed) computed.Align

	for property, c := range map[string]struct {
		stored field
		forms  map[string]computed.Align
	}{
		"align-content": {
			stored: func(c *computed.Computed) computed.Align { return c.OwnFlex().AlignContent },
			forms: map[string]computed.Align{
				"normal":        computed.AlignNormal,
				"space-between": computed.AlignSpaceBetween,
				"unsafe center": computed.AlignCenter | computed.AlignUnsafe,
				"baseline":      computed.AlignBaseline,
				"flex-end":      computed.AlignFlexEnd,
				"stretch":       computed.AlignStretch,
			},
		},
		"justify-content": {
			stored: func(c *computed.Computed) computed.Align { return c.OwnFlex().JustifyContent },
			forms: map[string]computed.Align{
				"left":         computed.AlignStart | computed.AlignLineSide,
				"safe right":   computed.AlignEnd | computed.AlignSafe | computed.AlignLineSide,
				"space-evenly": computed.AlignSpaceEvenly,
				"flex-start":   computed.AlignFlexStart,
				"unsafe end":   computed.AlignEnd | computed.AlignUnsafe,
			},
		},
		"align-items": {
			stored: func(c *computed.Computed) computed.Align { return c.OwnFlex().AlignItems },
			forms: map[string]computed.Align{
				"self-start":      computed.AlignStart | computed.AlignOwnSide,
				"unsafe self-end": computed.AlignEnd | computed.AlignUnsafe | computed.AlignOwnSide,
				"first baseline":  computed.AlignBaseline,
				"last baseline":   computed.AlignLastBaseline,
				"stretch":         computed.AlignStretch,
			},
		},
		"align-self": {
			stored: func(c *computed.Computed) computed.Align { return c.OwnFlex().AlignSelf },
			forms: map[string]computed.Align{
				"auto":               computed.AlignAuto,
				"safe anchor-center": computed.AlignAnchorCenter | computed.AlignSafe,
				"self-end":           computed.AlignEnd | computed.AlignOwnSide,
				"center":             computed.AlignCenter,
			},
		},
		"justify-items": {
			stored: func(c *computed.Computed) computed.Align { return c.OwnFlex().JustifyItems },
			forms: map[string]computed.Align{
				"left":       computed.AlignStart | computed.AlignLineSide,
				"safe right": computed.AlignEnd | computed.AlignSafe | computed.AlignLineSide,
				"normal":     computed.AlignNormal,
			},
		},
		"justify-self": {
			stored: func(c *computed.Computed) computed.Align { return c.OwnFlex().JustifySelf },
			forms: map[string]computed.Align{
				"unsafe right": computed.AlignEnd | computed.AlignUnsafe | computed.AlignLineSide,
				"self-start":   computed.AlignStart | computed.AlignOwnSide,
				"auto":         computed.AlignAuto,
			},
		},
	} {
		assert.NotNil(t, languageProps[property].read, "%s is read once, at parse", property)
		for value, want := range c.forms {
			style := resolvedOn(t, cascade.Element{}, property+": "+value)

			assert.Equal(t, want, c.stored(style), "%s: %s", property, value)
			assert.Equal(t, want, c.stored(inheriting(t, style, property)), "%s: %s, inherited", property, value)
		}
	}
}
