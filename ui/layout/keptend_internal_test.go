package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// The spaces pre-wrap keeps at the end of a paragraph's last line, or before a newline,
// take the room they fit in, and only hang past it.
func TestKeptSpacesThatFitCountWhereALineIsAligned(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		text  string
		align computed.TextAlign
		dir   computed.Direction
		want  []float32
	}{
		{"right", "HH  ", computed.Right, computed.LTR, []float32{60}},
		{"center", "HH  ", computed.Center, computed.LTR, []float32{30}},
		{"left", "HH  ", computed.Left, computed.LTR, []float32{0}},
		{"right to left, left", "HH  ", computed.Left, computed.RTL, []float32{20}},
		{"right to left, center", "HH  ", computed.Center, computed.RTL, []float32{50}},
		{"right to left, right", "HH  ", computed.Right, computed.RTL, []float32{80}},
		{"before a newline", "HH \nH", computed.Right, computed.LTR, []float32{70, 90}},
		{"some past the edge", "HHHHHHHH    ", computed.Right, computed.LTR, []float32{0}},
		{"a line that breaks by itself", "HHHHHH  HHHHHH", computed.Right, computed.LTR, []float32{40, 40}},
	} {
		content := text(c.text)
		p := el(dom.P, func(st *computed.Computed) {
			width(100)(st)
			st.WhiteSpace = computed.PreWrap
			st.TextAlign = c.align
			st.Dir = c.dir
		}, content)

		tr := lay(el(dom.Div, block, p), 300)

		assert.Equal(t, c.want, lineStarts(tr, content), c.name)
	}
}
