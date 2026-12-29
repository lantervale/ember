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
		assert.InDelta(t, doc.BorderBox(still).X+width/2, doc.BorderBox(moved).X, 0.01, "in %v", width)
	}
}

// A ruby laid out again, in the same tree, is laid out as one of a page that was so from the
// start: with its annotations on their bases.
func TestARubyLaidOutAgainIsLaidOutAsANewOne(t *testing.T) {
	t.Parallel()
	const sheet = `
		body { margin: 0; }
		p { margin: 0; height: 40%; }
		rt { font-size: 8px; }
		.share { position: relative; top: 20%; }
		.half { display: inline-block; width: 50%; }
		.first::first-line { font-size: 24px; }
	`
	build := func(height string, class ui.Arg) (*ui.Document, *ui.Node, []*ui.Node) {
		first := html.Rt(ui.Text("no"))
		second := html.Rt(ui.Class("share"), ui.Text("no"))
		third := html.Rt(ui.Text("no"))
		fourth := html.Rt(ui.Text("a note of no base"))
		fifth := html.Rt(ui.Text("a note wider than its base"))
		p := html.P(
			ui.Text("some text "),
			html.Ruby(ui.Text("ab"), first),
			ui.Text(" words "),
			html.Ruby(ui.Text("ab"), second),
			html.Ruby(html.Span(ui.Class("half"), ui.Text("ab")), third),
			ui.Text(" and more words"),
			html.Ruby(fourth),
			html.Ruby(ui.Text("ab"), fifth),
			class,
		)
		block := html.Div(css.Style("height: "+height), p)
		doc := usual.Document(css.CSS(sheet))
		doc.Body().Append(block)
		doc.Layout(geom.V2(600, 400))

		return doc, block, []*ui.Node{p, first, second, third, fourth, fifth}
	}

	changes := []struct{ from, to string }{{"200px", "auto"}, {"auto", "200px"}, {"200px", "100px"}}
	for _, class := range []string{"", "first"} {
		for _, change := range changes {
			for _, width := range []float32{600, 300, 120} {
				doc, block, nodes := build(change.from, ui.Class(class))
				css.SetStyle(block, "height: "+change.to)
				doc.Layout(geom.V2(width, 400))

				fresh, _, wanted := build(change.to, ui.Class(class))
				fresh.Layout(geom.V2(width, 400))

				for i, n := range nodes {
					want, got := fresh.BorderBox(wanted[i]), doc.BorderBox(n)
					assert.Equal(t, want, got, "%q, %v, %v wide, box %d", class, change, width, i)
				}
			}
		}
	}
}

// An annotation stands on the line its base is on, the first with its ::first-line or another,
// whichever that stood on before, and with one of no base beside it.
func TestAnAnnotationFollowsTheLineOfItsRuby(t *testing.T) {
	t.Parallel()
	const sheet = `
		body { margin: 0; }
		p { margin: 0; }
		rt { font-size: 8px; }
		p::first-line { font-size: 18px; }
	`
	build := func() (*ui.Document, *ui.Node) {
		annotation := html.Rt(ui.Text("no"))
		ruby := html.Ruby(
			ui.Text("long base"),
			annotation,
			html.Rt(ui.Text("no")),
		)
		doc := usual.Document(css.CSS(sheet))
		doc.Body().Append(html.P(ui.Text("some text "), ruby))

		return doc, annotation
	}

	doc, annotation := build()
	for _, width := range []float32{300, 165, 84, 300, 84} {
		doc.Layout(geom.V2(width, 400))
		fresh, wanted := build()
		fresh.Layout(geom.V2(width, 400))

		assert.Equal(t, fresh.BorderBox(wanted), doc.BorderBox(annotation), "%v wide", width)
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
		annotation: geom.V2(doc.BorderBox(rt).X, doc.BorderBox(rt).Y),
		after:      geom.V2(doc.BorderBox(after).X, doc.BorderBox(after).Y),
		height:     doc.BorderBox(p).H,
	}
}
