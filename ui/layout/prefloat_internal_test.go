package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// A line too wide beside a float goes below it only where the block wraps its lines.
func TestALineOfABlockThatDoesNotWrapStaysBesideAFloat(t *testing.T) {
	t.Parallel()
	const picture = 50
	for _, c := range []struct {
		name  string
		space computed.WhiteSpace
		text  string
		x, y  float32
	}{
		{"pre", computed.Pre, "aaaaaaaa", picture, 0},
		{"pre, spaces at the end", computed.Pre, "aaaa    ", picture, 0},
		{"nowrap", computed.NoWrapSpace, "aaaa bbbb", picture, 0},
		{"normal", computed.Normal, "aaaaaaaa", 0, 30},
		{"pre-wrap", computed.PreWrap, "aaaaaaaa", 0, 30},
	} {
		words := text(c.text)
		p := el(dom.P, func(st *computed.Computed) {
			width(100)(st)
			st.WhiteSpace = c.space
		}, sideBox(picture, 30), words)

		tr := lay(el(dom.Div, block, p), 200)

		at := tr.Of[words].Rect()
		line := tr.Of[words].Lines[0].Rect
		assert.Equal(t, c.x, at.X+line.X, c.name)
		assert.Equal(t, c.y, at.Y+line.Y, c.name)
	}
}
