package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// A relatively positioned annotation moves from its place over its base, down and up as well
// as sideways, and moves neither its base nor the line.
func TestARelativeAnnotationMovesFromItsPlace(t *testing.T) {
	t.Parallel()

	still := layRubyMoved("", "base")
	moved := layRubyMoved("position: relative; left: 10px; top: -50px", "base")
	raised := layRubyMoved("position: relative; bottom: 7px", "base")

	assert.Equal(t, still.annotation.Add(geom.V2(10, -50)), moved.annotation)
	assert.Equal(t, still.annotation.Add(geom.V2(0, -7)), raised.annotation)
	assert.Equal(t, still.after, moved.after)
	assert.Equal(t, still.after, raised.after)
	assert.InDelta(t, still.height, moved.height, 0)
	assert.InDelta(t, still.height, raised.height, 0)
}

// So does one that has no base.
func TestARelativeAnnotationOfNoBaseMovesFromItsPlace(t *testing.T) {
	t.Parallel()

	still := layRubyMoved("", "")
	moved := layRubyMoved("position: relative; left: 10px; top: -50px", "")

	assert.Equal(t, still.annotation.Add(geom.V2(10, -50)), moved.annotation)
	assert.Equal(t, still.after, moved.after)
	assert.InDelta(t, still.height, moved.height, 0)
}

// A share counts of the block the ruby's line is in, and follows its width.
func TestAShareMovesAnAnnotationByItsBlocksWidth(t *testing.T) {
	t.Parallel()
	doc := usual.Document(css.CSS(`body { margin: 0; } p { margin: 60px 0; }`))
	still := html.Rt(ui.Text("note"))
	moved := html.Rt(
		css.Style("position: relative; left: 50%"),
		ui.Text("note"),
	)
	doc.Body().Append(
		html.P(html.Ruby(ui.Text("base"), still)),
		html.P(html.Ruby(ui.Text("base"), moved)),
	)

	for _, width := range []float32{600, 400} {
		doc.Layout(geom.V2(width, 400))
		assert.InDelta(t, still.Box().X+width/2, moved.Box().X, 0.01, "in %v", width)
	}
}

// rubyMoved is where a paragraph's annotation and the text after its ruby stand, and how
// tall the paragraph is.
type rubyMoved struct {
	annotation, after geom.Vec2
	height            float32
}

func layRubyMoved(style, base string) rubyMoved {
	doc := usual.Document(css.CSS(`p { margin: 60px 20px; font-size: 20px; }`))
	rt := html.Rt(
		css.Style(style),
		ui.Text("note"),
	)
	ruby := html.Ruby(ui.Text(base))
	if base == "" {
		ruby = html.Ruby()
	}
	ruby.Append(rt)
	after := html.Span(ui.Text("after"))
	p := html.P(
		ui.Text("before"),
		ruby,
		after,
	)
	doc.Body().Append(p)
	doc.Layout(geom.V2(600, 400))

	return rubyMoved{
		annotation: geom.V2(rt.Box().X, rt.Box().Y),
		after:      geom.V2(after.Box().X, after.Box().Y),
		height:     p.Box().H,
	}
}
