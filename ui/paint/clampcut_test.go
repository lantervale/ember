package paint //nolint:testpackage // white-box: builds box trees by hand and reads the clips of the draws

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/stretchr/testify/assert"
)

// hanging is a float 20 wide and 90 tall.
func hanging(edit ...func(s *computed.Computed)) *box.Box {
	return el(0, 0, 20, 90, func(s *computed.Computed) {
		s.Background, s.Float = red, computed.FloatLeft
		for _, e := range edit {
			e(s)
		}
	})
}

func TestAClampCutsTheFloatsOfItsFlowAtTheEndOfItsContent(t *testing.T) {
	flowRoot := func(s *computed.Computed) { s.FlowRoot = true }
	inlineBlock := func(s *computed.Computed) { s.Display = computed.InlineBlock }
	flex := func(s *computed.Computed) { s.Display = computed.FlexDisplay }
	faint := func(s *computed.Computed) { s.Opacity = 0.5 }

	for name, c := range map[string]struct {
		held *box.Box
		cut  bool
	}{
		"a float":                 {hanging(), true},
		"a relative float":        {hanging(relative), true},
		"a faint float":           {hanging(faint), true},
		"in a block":              {el(0, 0, 100, 40, nil, hanging()), true},
		"in a relative block":     {el(0, 0, 100, 40, relative, hanging()), true},
		"in a faint block":        {el(0, 0, 100, 40, faint, hanging()), true},
		"in a flow-root":          {el(0, 0, 100, 10, flowRoot, hanging()), false},
		"in an inline-block":      {el(0, 0, 100, 10, inlineBlock, hanging()), false},
		"a flex item":             {el(0, 0, 100, 10, flex, hanging()), false},
		"a block that is not one": {el(0, 0, 20, 90, bg(red)), false},
	} {
		t.Run(name, func(t *testing.T) {
			clamp := el(10, 10, 100, 52, bg(white), c.held)
			clamp.CutsFloats = true
			clamp.Padding.Bottom = 12
			r := newRecorder()

			Paint(r, tree(el(0, 0, 200, 200, nil, clamp)))

			assert.Equal(t, c.cut, cutAt(r, 50), "at the end of the content box, above its padding")
		})
	}
}

// cutAt reports whether what r drew in red is cut at y, on no other side.
func cutAt(r *recorder, y float32) bool {
	for _, o := range r.ops {
		if o.Kind != "rect" || o.Color.R <= o.Color.G || o.Color.G > 0.5 {
			continue
		}

		return o.Clip.Y+o.Clip.H == y && o.Clip.Y < 0 && o.Clip.X < 0 && o.Clip.X+o.Clip.W > 200
	}

	return false
}

func TestThePointerIsOnAFloatBelowAClampsCut(t *testing.T) {
	float := hanging()
	clamp := el(0, 0, 100, 40, bg(white), float)
	clamp.CutsFloats = true
	page := tree(el(0, 0, 200, 200, nil, clamp))

	assert.Same(t, float, HitTest(page, geom.V2(5, 70)), "as Chrome's")
}
