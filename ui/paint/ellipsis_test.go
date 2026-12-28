package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/stretchr/testify/assert"
)

func TestAnEllipsisIsDrawnInTheColourItsBlockHasNow(t *testing.T) {
	inked := func(s *computed.Computed) { s.Color = blue }
	bold := el(0, 0, 60, 20, func(s *computed.Computed) { s.Color, s.Display = red, computed.Inline })
	bold.Fragments = []geom.Rect{{W: 60, H: 20}}
	run := text(0, 0, "lantern", bold.Style)
	run.Lines = append(run.Lines, box.Fragment{Text: "…", Rect: geom.Rect{X: 40, W: 10, H: 20}, Ellipsis: true})
	bold.Append(run)
	block := el(0, 0, 100, 20, inked, bold)
	page := tree(el(0, 0, 200, 200, nil, block))
	drawn := func() map[string]any {
		r := newRecorder()
		Paint(r, page)
		colours := map[string]any{}
		for _, o := range r.ops {
			if o.Kind == "text" {
				colours[o.Text] = o.Color
			}
		}

		return colours
	}

	assert.Equal(t, map[string]any{"lantern": red, "…": blue}, drawn())

	block.Style.Color = green
	assert.Equal(t, map[string]any{"lantern": red, "…": green}, drawn(), "with no layout between")
}
