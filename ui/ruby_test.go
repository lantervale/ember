package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestRubyElementsTakeChromesDefaultStyle(t *testing.T) {
	d := usual.Document(css.CSS(`
body {
  font-size: 20px;
}
`))
	rt := ui.Rt(ui.Text("an"))
	rp := ui.Rp(ui.Text("("))
	inner := ui.Rt(ui.Text("in"))
	rtc := ui.Rtc(inner)
	rb := ui.Rb(ui.Text("base"))
	ruby := ui.Ruby(
		rb,
		rp,
		rt,
		rtc,
	)
	d.Body().Append(ruby)
	d.Layout(geom.V2(300, 200))

	for _, c := range []struct {
		n    *ui.Node
		name string
		want string
	}{
		{
			n:    ruby,
			name: "display",
			want: "ruby",
		},
		{
			n:    rt,
			name: "display",
			want: "ruby-text",
		},
		{
			n:    rt,
			name: "font-size",
			want: "10px",
		},
		{
			n:    rtc,
			name: "display",
			want: "ruby-text",
		},
		{
			n:    inner,
			name: "font-size",
			want: "10px",
		},
		{
			n:    rp,
			name: "display",
			want: "none",
		},
		{
			n:    ruby,
			name: "ruby-position",
			want: "over",
		},
	} {
		got, ok := css.ComputedValue(d, c.n, c.name)
		require.True(t, ok)
		assert.Equal(t, c.want, got, "%s of %s", c.name, c.n.Tag())
	}
	_, shown := d.BoxOf(rp)
	assert.False(t, shown, "an rp is hidden")
}

func TestALineBreaksBeforeARubyOrBetweenItsColumnsNeverInsideOne(t *testing.T) {
	d := usual.Document(css.CSS(`
div {
  width: 60px;
  font-size: 20px;
}

rt {
  font-size: 50%;
}
`))
	ruby := func(base string) *ui.Node {
		return ui.Ruby(
			ui.Text(base),
			ui.Rt(ui.Text("x")),
		)
	}
	first := ruby("aaaa")
	second := ruby("bbbb")
	pairs := ui.Ruby(
		ui.Text("ccc"),
		ui.Rt(ui.Text("1")),
		ui.Text("ddd"),
		ui.Rt(ui.Text("2")),
	)
	d.Body().Append(
		ui.Div(
			first,
			ui.Text(" "),
			second,
		),
		ui.Div(pairs),
	)
	d.Layout(geom.V2(300, 300))

	one, _ := d.BoxOf(first)
	two, _ := d.BoxOf(second)
	assert.Greater(t, two.Y, one.Y, "the second ruby goes to the next line")
	assert.InDelta(t, one.H, two.H, 0.01, "its box with its column, none of it left on the line before")
	both, _ := d.BoxOf(pairs)
	assert.Greater(t, both.H, one.H+1, "two columns too wide for a line break between them")
}

func TestTheBlocksInARubyOrItsAnnotationsAreInlinified(t *testing.T) {
	d := usual.Document(css.CSS(`
.flex {
  display: flex;
}

.table {
  display: table;
}
`))
	inAnnotation := ui.Div()
	inRuby := ui.Div()
	flex := ui.Div(ui.Class("flex"))
	table := ui.Div(ui.Class("table"))
	outside := ui.Div()
	ruby := ui.Ruby(
		ui.Text("base"),
		inRuby,
		ui.Rt(inAnnotation, flex, table),
	)
	d.Body().Append(
		ruby,
		outside,
	)
	d.Layout(geom.V2(300, 200))

	for _, c := range []struct {
		n    *ui.Node
		want string
		why  string
	}{
		{
			n:    inAnnotation,
			want: "inline-block",
			why:  "a block in an annotation",
		},
		{
			n:    inRuby,
			want: "inline-block",
			why:  "a block in a ruby",
		},
		{
			n:    flex,
			want: "inline-flex",
			why:  "a flex container in an annotation",
		},
		{
			n:    table,
			want: "inline-table",
			why:  "a table in an annotation",
		},
		{
			n:    outside,
			want: "block",
			why:  "a block outside any ruby",
		},
	} {
		got, ok := css.ComputedValue(d, c.n, "display")
		require.True(t, ok)
		assert.Equal(t, c.want, got, c.why)
	}
}

func TestATabInARubysBaseStopsAtItsLinesTabStops(t *testing.T) {
	d := usual.Document(css.CSS(`
div {
  font-size: 20px;
  white-space: pre;
  tab-size: 100px;
}
`))
	after := ui.Span(ui.Text("Y"))
	nested := ui.Span(ui.Text("N"))
	annotation := ui.Rt(ui.Text("z"))
	tabbed := ui.Ruby(
		ui.Text("\t"),
		after,
		annotation,
	)
	line := ui.Div(
		ui.Text("X"),
		tabbed,
	)
	inner := ui.Ruby(
		ui.Text("\t"),
		nested,
		ui.Rt(ui.Text("y")),
	)
	outer := ui.Div(
		ui.Text("A"),
		ui.Ruby(
			ui.Text("B"),
			inner,
			ui.Rt(ui.Text("z")),
		),
	)
	d.Body().Append(
		line,
		outer,
	)
	d.Layout(geom.V2(400, 300))

	start, _ := d.BoxOf(line)
	y, _ := d.BoxOf(after)
	assert.InDelta(t, 100, y.X-start.X, 0.5, "the tab stops at the line's first stop, not the column's")
	z, _ := d.BoxOf(annotation)
	column, _ := d.BoxOf(tabbed)
	middle := (column.X + y.X + y.W) / 2
	assert.InDelta(t, middle, z.X+z.W/2, 0.5, "the annotation centred over the base, from the text before to the end")
	start, _ = d.BoxOf(outer)
	n, _ := d.BoxOf(nested)
	assert.InDelta(t, 100, n.X-start.X, 0.5, "a ruby in a ruby's base too")
}
