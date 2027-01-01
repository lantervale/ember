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

// Vertical text in a block of no height breaks its lines at the window's height, or at the
// block's max-height where that is less. The block's min-height and the boxes further out do
// not count.
func TestVerticalTextBreaksAtTheMaxHeightOfItsParent(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name, outer, inner string
		want               geom.Vec2
	}{
		{name: "nothing", want: geom.V2(20, 120)},
		{name: "a max-height", inner: "max-height: 100px", want: geom.V2(20, 100)},
		{name: "a max-height past the window", inner: "max-height: 300px", want: geom.V2(20, 120)},
		{name: "a max-height with its padding", inner: "max-height: 110px; padding: 5px 0; box-sizing: border-box",
			want: geom.V2(20, 100)},
		{name: "a min-height past the window", inner: "min-height: 300px", want: geom.V2(20, 120)},
		{name: "a height further out", outer: "height: 300px", want: geom.V2(20, 120)},
		{name: "a max-height further out", outer: "max-height: 100px", want: geom.V2(20, 120)},
	} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			p { float: left; margin: 0; writing-mode: vertical-rl; font-size: 0; line-height: 0; }
			b { display: inline-block; vertical-align: top; width: 10px; height: 60px; }
			b + b { height: 70px; }
		`))
		text := html.P(html.B(), html.B())
		inner := html.Section(css.Style(c.inner), text)
		doc.Body().Append(html.Div(css.Style(c.outer), inner))
		doc.Layout(geom.V2(400, 120))

		box := doc.BorderBox(text)

		assert.InDelta(t, c.want.X, box.W, 0.01, c.name)
		assert.InDelta(t, c.want.Y, box.H, 0.01, c.name)
	}
}

// The max-height of a block bounds the lines of vertical text in it, not those of text that an
// inline element holds or that stands among words beside a block: Chrome has a box of its own
// round these.
func TestAMaxHeightDoesNotBoundTextInABoxOfItsOwn(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		inside func(text *ui.Node) []ui.Arg
		height float32
	}{
		"among words": {
			inside: func(text *ui.Node) []ui.Arg { return []ui.Arg{ui.Text("x"), text} },
			height: 100,
		},
		"among words, beside a block": {
			inside: func(text *ui.Node) []ui.Arg { return []ui.Arg{ui.Text("x"), text, html.Div()} },
			height: 120,
		},
	} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			section { max-height: 100px; font-size: 0; line-height: 0; }
			p { float: left; margin: 0; writing-mode: vertical-rl; }
			b { display: inline-block; vertical-align: top; width: 10px; height: 60px; }
			b + b { height: 70px; }
		`))
		text := html.P(html.B(), html.B())
		doc.Body().Append(html.Section(c.inside(text)...))
		doc.Layout(geom.V2(400, 120))

		assert.InDelta(t, c.height, doc.BorderBox(text).H, 0.01, name)
	}
}
