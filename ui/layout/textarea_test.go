package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// areaOf is a textarea 60 wide and 100 high showing text, laid out.
func areaOf(text string, edit func(*computed.Computed)) (*box.Box, *box.Box) {
	area, shadow := control(dom.Textarea, text, func(st *computed.Computed) {
		st.Size = computed.Size[computed.Length]{Width: computed.Px(60), Height: computed.Px(100)}
		edit(st)
	})
	tr := lay(el(dom.Div, block, area), 400)

	return tr.Of[area], tr.Of[shadow]
}

func TestARightToLeftTextareaScrollsToTheLeftEndOfItsLongLines(t *testing.T) {
	t.Parallel()

	long, _ := areaOf("aaaaaaaa\nb", func(st *computed.Computed) {
		st.WhiteSpace = computed.Pre
		st.Dir = computed.RTL
	})
	short, _ := areaOf("aaaa\nb", func(st *computed.Computed) {
		st.WhiteSpace = computed.Pre
		st.Dir = computed.RTL
	})

	assert.InDelta(t, 80, long.Content.X, 0.01)
	assert.Equal(t, geom.Vec2{X: -20}, long.ScrollStart)
	assert.InDelta(t, 60, short.Content.X, 0.01)
	assert.Equal(t, geom.Vec2{}, short.ScrollStart, "its lines have room")
}

func TestATextareaKeepsItsSpacesAndBreaksWhateverItsWhiteSpace(t *testing.T) {
	t.Parallel()

	for _, ws := range []computed.WhiteSpace{computed.Normal, computed.NoWrapSpace, computed.PreLine} {
		_, text := areaOf("a    b\nc", func(st *computed.Computed) { st.WhiteSpace = ws })

		var lines []string
		for _, f := range text.Lines {
			lines = append(lines, f.Text)
		}
		assert.Equal(t, []string{"a    b", "c"}, lines, "white-space %v", ws)
	}
}

func TestATextareaThatWrapsNothingKeepsItsLongLineWhole(t *testing.T) {
	t.Parallel()

	area, _ := areaOf("aaaa bbbb", func(st *computed.Computed) { st.WhiteSpace = computed.NoWrapSpace })

	assert.InDelta(t, 90, area.Content.X, 0.01)
}
