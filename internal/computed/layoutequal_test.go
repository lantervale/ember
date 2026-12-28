package computed_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// paintOnlyFields are the fields paint alone reads: a change of one
// leaves LayoutEqual true. Everything else of a style is layout's.
//
//nolint:gochecknoglobals // the test's reference
var paintOnlyFields = map[string]bool{
	"Computed.ColorInherited": true, "Computed.PaintInherited": true, "Computed.MixesCurrent": true,
	"Computed.CurrentColor": true,
	"Computed.Customs":      true,
	"Computed.Text.Color":   true, "Computed.Text.AccentColor": true, "Computed.Text.CaretColor": true,
	"Computed.Text.EmphasisColor": true, "Computed.Text.AccentAuto": true, "Computed.Text.CaretAuto": true,
	"Computed.Text.TextStroke": true, "Computed.Text.TextFill": true, "Computed.Text.TextFilled": true,
	"Computed.Text.TextShadows": true, "Computed.Text.Decorations": true, "Computed.Text.ColorScheme": true,
	"Computed.Text.Dark": true, "Computed.Text.Visible": true,
	"Computed.Text.PointerNone": true, "Computed.Text.AppRegion": true, "Computed.Text.Cursor": true,
	"Computed.Text.UserSelect": true, "Computed.Text.ImageRendering": true, "Computed.Text.ScrollbarColored": true,
	"Computed.Text.ScrollbarThumb": true, "Computed.Text.ScrollbarTrack": true,
}

// layoutLook are the fields of the look group layout reads; the rest of
// the group is paint's.
//
//nolint:gochecknoglobals // the test's reference
var layoutLook = map[string]bool{
	"Computed.Look.Transform": true, "Computed.Look.TransformOrigin": true, "Computed.Look.Translate": true,
	"Computed.Look.Rotate": true, "Computed.Look.Scale": true, "Computed.Look.Rare.ObjectViewBox": true,
	"Computed.Look.Appearance": true,
}

// paintOnly reports whether the field at path (Computed.Group.Field…) is
// paint's alone.
func paintOnly(path string) bool {
	parts := strings.Split(path, ".")
	if len(parts) < 2 {
		return false
	}
	depth := 3
	if len(parts) > 2 && parts[2] == "Rare" {
		depth = 4
	}
	field := strings.Join(parts[:min(len(parts), depth)], ".")
	if i := strings.IndexAny(field, "[ "); i >= 0 {
		field = field[:i]
	}
	if strings.HasPrefix(path, "Computed.Reads") {
		return true // the restyler's own, read by neither
	}
	if parts[1] == "Look" {
		return !layoutLook[field]
	}
	return paintOnlyFields[field]
}

// LayoutEqual answers false for a change of a field layout reads, and
// true for one of a field paint alone reads.
func TestLayoutEqualIsEqualOnWhatLayoutReads(t *testing.T) {
	for name, base := range map[string]*computed.Computed{"initial": computed.Initial(), "filled": filled(t)} {
		t.Run(name, func(t *testing.T) {
			a, b := clone(t, base), clone(t, base)
			require.True(t, a.LayoutEqual(b), "a copy")
			paints, layouts := 0, 0
			change(t, reflect.ValueOf(b).Elem(), "Computed", func(path string) {
				if paintOnly(path) && a.HoldsFixed() == b.HoldsFixed() {
					paints++
					assert.True(t, a.LayoutEqual(b), "%s is paint's alone, yet layout compares it", path)
				} else {
					layouts++
					assert.False(t, a.LayoutEqual(b), "%s is layout's, yet it is not compared", path)
				}
			})
			assert.Greater(t, paints, 20)
			assert.Greater(t, layouts, 100)
		})
	}
}

func TestAFilterIsLayoutsOnlyWhereItMakesTheElementHoldFixedBoxes(t *testing.T) {
	none, thin, thick := computed.Initial(), computed.Initial(), computed.Initial()
	thin.Filters = []computed.Filter{{Kind: computed.Blur, Amount: 5}}
	thick.Filters = []computed.Filter{{Kind: computed.Blur, Amount: 10}}

	assert.False(t, none.LayoutEqual(thin), "a filter set")
	assert.False(t, thin.LayoutEqual(none), "a filter taken off")
	assert.True(t, thin.LayoutEqual(thick), "a filter that changes")
}
