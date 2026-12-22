package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
)

func part(p computed.TablePart, edit func(s *computed.Computed)) func(s *computed.Computed) {
	return func(s *computed.Computed) {
		s.TablePart = p
		edit(s)
	}
}

func table(s *computed.Computed) { s.Table = true }

func TestAColumnAndAColumnGroupDrawNoOutline(t *testing.T) {
	outline := func(s *computed.Computed) {
		s.OutlineWidth, s.OutlineStyle, s.OutlineColor = 10, computed.BorderSolid, color.Black
	}
	for _, p := range []computed.TablePart{computed.TableColumn, computed.TableColumnGroup} {
		r := newRecorder()
		Paint(r, tree(el(0, 0, 200, 100, table, el(0, 0, 100, 100, part(p, outline)))))
		assert.Empty(t, r.of("border"), "part %d", p)
	}
	r := newRecorder()
	Paint(r, tree(el(0, 0, 200, 100, nil, el(0, 0, 100, 100, part(computed.TableColumnGroup, outline)))))
	assert.NotEmpty(t, r.of("border"), "outside a table, a box of the display is laid out otherwise and outlined")
}

func TestARowGroupsOverflowClipsNothing(t *testing.T) {
	hidden := func(s *computed.Computed) {
		s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	}
	for _, p := range []computed.TablePart{computed.TableRowGroup, computed.TableHeaderGroup, computed.TableFooterGroup,
		computed.TableRow} {
		cell := el(0, 0, 150, 20, part(computed.TableCell, func(s *computed.Computed) { s.Background = color.Black }))
		r := newRecorder()
		Paint(r, tree(el(0, 0, 400, 100, table, el(0, 0, 100, 20, part(p, hidden), cell))))
		for _, o := range r.of("rect") {
			assert.NotEqual(t, geom.Rect{W: 100, H: 20}, o.Clip, "part %d: %v", p, o)
		}
	}
}
