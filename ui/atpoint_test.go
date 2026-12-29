package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// pointed is a page of 600 by 400 laid out, holding nodes.
func pointed(sheet string, nodes ...*ui.Node) *ui.Document {
	d := usual.Document(css.CSS("* { margin: 0 }" + sheet))
	d.Body().Append(nodes...)
	d.Layout(geom.V2(600, 400))

	return d
}

func TestTheElementsAtAPointAreThoseWithABoxThereFrontToBack(t *testing.T) {
	named := func(id, style string, held ...*ui.Node) *ui.Node {
		n := html.Div(ui.ID(id), css.Style(style))
		n.Append(held...)

		return n
	}
	const over = "position: absolute; inset: 0; "
	const aside = "position: absolute; left: 90px; top: 90px; width: 50px; height: 50px"

	for _, c := range []struct {
		name string
		page []*ui.Node
		at   geom.Vec2
		want string
	}{
		{"under an overlay", []*ui.Node{named("p", "height: 50px"), named("o", over)}, geom.V2(5, 5), "o p body html"},
		{
			"one out of what holds it",
			[]*ui.Node{named("a", "height: 10px", named("p", aside))},
			geom.V2(100, 100),
			"p",
		},
		{
			"one that takes no pointer",
			[]*ui.Node{named("p", "height: 50px"), named("o", over+"pointer-events: none")},
			geom.V2(5, 5),
			"p body html",
		},
		{
			"by z-index",
			[]*ui.Node{named("a", over+"z-index: 2"), named("b", over+"z-index: 1", named("c", over+"z-index: 9"))},
			geom.V2(5, 5),
			"a c b",
		},
		{
			"cut off",
			[]*ui.Node{named("a", "width: 20px; height: 20px; overflow: hidden", named("p", "width: 90px; height: 90px"))},
			geom.V2(50, 10),
			"body html",
		},
		{
			"in a table, whose rows are never hit",
			[]*ui.Node{html.Table(ui.ID("t"), css.Style("border-spacing: 10px"), html.Tbody(html.Tr(
				html.Td(ui.ID("cell"), css.Style("width: 50px; height: 50px"))))),
			},
			geom.V2(30, 30),
			"cell t body html",
		},
		{
			"between its cells",
			[]*ui.Node{html.Table(ui.ID("t"), css.Style("border-spacing: 10px"), html.Tbody(html.Tr(
				html.Td(css.Style("width: 50px; height: 50px")), html.Td(css.Style("width: 50px")))))},
			geom.V2(66, 30),
			"t body html",
		},
		{"past the page", []*ui.Node{named("p", "height: 50px")}, geom.V2(-5, 5), ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := pointed("", c.page...)

			var got []string
			for _, n := range d.ElementsAt(c.at) {
				name := n.ID()
				if name == "" {
					name = n.TagName()
				}
				got = append(got, name)
			}

			assert.Equal(t, c.want, strings.Join(got, " "))
			if len(got) > 0 {
				assert.Same(t, d.ElementAt(c.at), d.ElementsAt(c.at)[0])
			}
		})
	}
}

func TestAnElementInTwoPiecesIsAtAPointOnce(t *testing.T) {
	inner := html.Span(ui.ID("inner"), ui.Text("ab"))
	outer := html.P(css.Style("line-height: 30px"), html.Span(inner))
	d := pointed("", outer)

	elements := d.ElementsAt(geom.V2(3, 15))

	assert.Equal(t, []*ui.Node{inner, inner.Parent(), outer, d.Body(), d.HTML()}, elements)
}

func TestAnElementIsAtAPointAgainWhereItsGeneratedBoxLiesUnderAnother(t *testing.T) {
	first := html.Div(ui.ID("first"))
	between := html.Div(ui.ID("between"))
	d := pointed(`
		div { position: absolute; inset: 0; }
		#first::before { content: ""; position: absolute; inset: 0; z-index: -1; }
		#between { z-index: -1; }
	`, first, between)

	assert.Equal(t, []*ui.Node{first, between, first}, d.ElementsAt(geom.V2(5, 5))[:3])
}

func TestThePositionAtAPointIsInTheTextOfWhatIsThere(t *testing.T) {
	const wide = "font: 20px/30px monospace;"
	text := html.P(css.Style(wide), ui.Text("abcdef"))
	unselected := html.P(css.Style(wide+"user-select: none"), ui.Text("ghijkl"))
	field := html.Input(ui.Value("mnopqr"), css.Style(wide+"display: block; padding: 0; border: 0"))
	empty := html.Div(css.Style("height: 30px"))
	d := pointed("", text, unselected, field, empty)
	column := d.TextRects(text.Children()[0], 0, 1)[0].W

	third := 2*column + 1
	for _, c := range []struct {
		name string
		y    float32
		want ui.Position
	}{
		{"a text", 15, ui.Position{Node: text.Children()[0], Offset: 2}},
		{"one that takes no selection", 45, ui.Position{Node: unselected.Children()[0], Offset: 2}},
		{"a field", 75, ui.Position{Node: field, Offset: 2}},
	} {
		got, ok := d.PositionAt(geom.V2(third, c.y))

		assert.True(t, ok, c.name)
		assert.Equal(t, c.want, got, c.name)
	}

	_, ok := d.PositionAt(geom.V2(third, 105))
	assert.False(t, ok, "an element without a text")

	got, ok := d.PositionAt(geom.V2(5, 300))
	assert.True(t, ok)
	assert.Equal(t, ui.Position{Node: unselected.Children()[0], Offset: 6}, got, "below all that is there")
}
