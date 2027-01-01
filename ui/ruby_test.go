package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestRubyElementsTakeChromesDefaultStyle(t *testing.T) {
	d := usual.Document(css.CSS(`
body {
  font-size: 20px;
}
`))
	rt := html.Rt(ui.Text("an"))
	rp := html.Rp(ui.Text("("))
	inner := html.Rt(ui.Text("in"))
	rtc := html.Rtc(inner)
	rb := html.Rb(ui.Text("base"))
	ruby := html.Ruby(
		rb,
		rp,
		rt,
		rtc,
	)
	loose := html.Rt(ui.Text("alone"))
	d.Body().Append(ruby, loose)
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
			want: "inline",
		},
		{
			n:    rtc,
			name: "font-size",
			want: "20px",
		},
		{
			n:    inner,
			name: "display",
			want: "inline",
		},
		{
			n:    inner,
			name: "font-size",
			want: "20px",
		},
		{
			n:    loose,
			name: "display",
			want: "inline",
		},
		{
			n:    rt,
			name: "text-emphasis-style",
			want: "none",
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
		assert.Equal(t, c.want, got, "%s of %s", c.name, dom.TagOf(c.n))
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
		return html.Ruby(
			ui.Text(base),
			html.Rt(ui.Text("x")),
		)
	}
	first := ruby("aaaa")
	second := ruby("bbbb")
	pairs := html.Ruby(
		ui.Text("ccc"),
		html.Rt(ui.Text("1")),
		ui.Text("ddd"),
		html.Rt(ui.Text("2")),
	)
	d.Body().Append(
		html.Div(
			first,
			ui.Text(" "),
			second,
		),
		html.Div(pairs),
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
	inAnnotation := html.Div()
	inRuby := html.Div()
	flex := html.Div(ui.Class("flex"))
	table := html.Div(ui.Class("table"))
	outside := html.Div()
	ruby := html.Ruby(
		ui.Text("base"),
		inRuby,
		html.Rt(inAnnotation, flex, table),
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
	after := html.Span(ui.Text("Y"))
	nested := html.Span(ui.Text("N"))
	annotation := html.Rt(ui.Text("z"))
	tabbed := html.Ruby(
		ui.Text("\t"),
		after,
		annotation,
	)
	line := html.Div(
		ui.Text("X"),
		tabbed,
	)
	inner := html.Ruby(
		ui.Text("\t"),
		nested,
		html.Rt(ui.Text("y")),
	)
	outer := html.Div(
		ui.Text("A"),
		html.Ruby(
			ui.Text("B"),
			inner,
			html.Rt(ui.Text("z")),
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

// What Chrome 158 makes of an rt, asked on a page without ember's sheet: some of its style
// belongs to every rt, the rest to a child of a ruby alone.
func TestAnRtTakesTheStyleOfWhereItStands(t *testing.T) {
	const sheet = `
		.box {
			font-size: 20px;
			line-height: 50px;
			text-indent: 7px;
			text-align: right;
			text-emphasis: "x" red;
		}
	`
	names := []string{"line-height", "text-indent", "text-emphasis-style", "font-size", "text-align", "display"}
	inRuby, inRtc, inSpan, outside := html.Rt(), html.Rt(), html.Rt(), html.Rt()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(html.Div(
		ui.Class("box"),
		html.Ruby(inRuby, html.Rtc(inRtc), html.Span(inSpan)),
		outside,
	))
	d.Layout(geom.V2(300, 200))

	valuesOf := func(n *ui.Node) []string {
		values := make([]string, len(names))
		for i, name := range names {
			values[i], _ = css.ComputedValue(d, n, name)
		}

		return values
	}
	plain := []string{"normal", "0px", "none", "20px", "right", "inline"}

	assert.Equal(t, []string{"normal", "0px", "none", "10px", "start", "ruby-text"}, valuesOf(inRuby))
	assert.Equal(t, plain, valuesOf(inRtc), "in an rtc")
	assert.Equal(t, plain, valuesOf(inSpan), "in a span")
	assert.Equal(t, plain, valuesOf(outside), "outside a ruby")
}
