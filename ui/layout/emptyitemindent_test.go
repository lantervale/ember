package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestAnEmptyListItemUnderATextIndentTakesTheLineOfItsMarker(t *testing.T) {
	for _, dir := range []computed.Direction{computed.LTR, computed.RTL} {
		for _, indent := range []float32{20, -20} {
			t.Run(fmt.Sprintf("%v %v", dir, indent), func(t *testing.T) {
				indented := func(edit func(*computed.Computed)) func(*computed.Computed) {
					return func(st *computed.Computed) {
						edit(st)
						st.Dir = dir
						st.TextIndent = computed.Px(indent)
					}
				}
				item := el(dom.Li, indented(listItem(computed.ListDisc)))
				list := el(dom.Ul, indented(block), item)
				tr := lay(el(dom.Div, indented(width(100)), list), 200)

				assert.Equal(t, geom.Rect{W: 100, H: 10}, tr.Of[item].Rect(), "one line, as Chrome's")
				disc := markerOfBox(tr.Of[item])
				require.NotNil(t, disc)
				assert.Len(t, tr.Of[item].Children, 1, "the marker alone: no run of text")
				assert.GreaterOrEqual(t, disc.Pos.Y, float32(0), "the bullet within the item's one line")
				assert.LessOrEqual(t, disc.Pos.Y+disc.Size.Y, float32(10))
			})
		}
	}
}
