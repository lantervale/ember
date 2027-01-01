package svg_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/export"
	"github.com/lantervale/ember/ui/style"
)

// chart is an svg of the class chart that holds a g of the class bars, and in it a rect of the class
// bar and a path.
func chart(sheet string) (*ui.Document, *ui.Node, *ui.Node, *ui.Node) {
	rect := ofSVG("rect", "class", "bar", "fill", "green", "width", "8", "height", "8")
	bars := ofSVG("g", "class", "bars")
	bars.Append(rect, ofSVG("path", "d", "M0 0h8v8z"))
	picture := ofSVG("svg", "class", "chart", "viewBox", "0 0 8 8", "width", "16")
	picture.Append(bars)
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(html.Div(picture))

	return d, picture, bars, rect
}

func TestARuleReachesTheShapesOfAnSvg(t *testing.T) {
	for _, c := range []struct{ name, sheet, want string }{
		{"by its class", ".bar { fill: red }", "fill: rgba(255,0,0,1)"},
		{"by its element and the svg", ".chart rect { fill: red }", "fill: rgba(255,0,0,1)"},
		{"display", ".bar { display: none }", "display: none"},
		{"opacity", ".bars { opacity: .5 }", "opacity: 0.5"},
		{"transform", ".bar { transform: translate(4px, 0) }", "transform: matrix(1,0,0,1,4,0)"},
		{"visibility", ".bar { visibility: hidden }", "visibility: hidden"},
		{"its dashes", ".bar { stroke-dasharray: 4 2px; stroke-linecap: round }",
			"stroke-linecap: round; stroke-dasharray: 4px, 2px"},
		{"what is in it", ".bar { fill-rule: evenodd; paint-order: stroke }", "fill-rule: evenodd; paint-order: stroke"},
		{"a variable", ":root { --ink: blue } .bar { fill: var(--ink) }", "fill: rgba(0,0,255,1)"},
		{"currentcolor", ".bar { color: red; fill: currentcolor }", "color: rgba(255,0,0,1); fill: currentColor"},
		{"what stands above", ".bars { fill: blue } .bar { fill: inherit }", "fill: rgba(0,0,255,1)"},
		{"taken back", ".bar { opacity: .5; stroke: red } .bar { stroke: unset }", "opacity: 0.5; stroke: none"},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, picture, _, _ := chart(c.sheet)

			d.Layout(geom.V2(200, 200))

			assert.Contains(t, drawnFrom(t, picture), c.want)
			assert.Empty(t, d.Warnings())
		})
	}
}

func TestAShapeFollowsWhatItsRulesRead(t *testing.T) {
	const red = "fill: rgba(255,0,0,1)"
	size := geom.V2(200, 200)
	d, picture, bars, rect := chart(".on rect, rect.on { fill: red }")
	shows := func() string {
		d.Layout(size)

		return drawnFrom(t, picture)
	}
	require.NotContains(t, shows(), "style=")

	for name, n := range map[string]*ui.Node{
		"the shape":          rect,
		"its group":          bars,
		"the svg":            picture,
		"what holds the svg": picture.Parent(),
		"the body":           d.Body(),
	} {
		n.AddClass("on")
		assert.Contains(t, shows(), red, "on %s", name)
		n.RemoveClass("on")
		assert.NotContains(t, shows(), red, "no more on %s", name)
	}

	sheet := css.AddSheet(d, ".bar { fill: red }")
	assert.Contains(t, shows(), red, "a sheet added")
	sheet.Remove()
	assert.NotContains(t, shows(), red, "and taken out")

	late := ofSVG("rect", "class", "on")
	bars.Append(late)
	assert.Contains(t, shows(), red, "a shape added")
	late.Remove()
	assert.NotContains(t, shows(), red, "and taken out")
}

// TestAShapeHasNoBox holds that a shape a rule reaches is styled for its picture alone.
func TestAShapeHasNoBox(t *testing.T) {
	d, picture, _, rect := chart(".bar { fill: red; display: block; width: 90px; height: 90px }")
	d.Layout(geom.V2(200, 200))
	box := d.BorderBox(picture)

	assert.Equal(t, geom.V2(16, 16), geom.V2(box.W, box.H))
	assert.Equal(t, geom.Rect{}, d.BorderBox(rect))
}

// TestAnAnimatedShapeStandsAtItsEnd has a picture, which does not move, show where an animation or a
// transition of a shape ends.
func TestAnAnimatedShapeStandsAtItsEnd(t *testing.T) {
	const frames = `
		@keyframes show { from { opacity: 0 } to { opacity: 1 } }
		@keyframes grow { to { transform: none } }
		@keyframes turn { to { transform: rotate(360deg) } }
		@keyframes tint { to { fill: blue } }
	`
	for _, c := range []struct{ name, rule, want string }{
		{"it fades in", ".bar { opacity: 0; animation: show 1s 2s forwards }", "opacity: 1"},
		{"it grows", ".bar { transform: scale(0); animation: grow 1s both }", "transform: matrix(1,0,0,1,0,0)"},
		{"it turns for ever", ".bar { opacity: 1; animation: turn 1s linear infinite }", "transform: matrix(1,0,0,1,0,0)"},
		{"for ever and nothing else", ".bar { animation: tint 1s infinite }", "fill: rgba(0,0,255,1)"},
		{"no fill: its own style", ".bar { opacity: 0.5; animation: show 1s }", "opacity: 0.5"},
		{"backwards", ".bar { animation: show 1s reverse forwards }", "opacity: 0"},
		{"not begun", ".bar { opacity: 0; animation: show 1s forwards paused }", "opacity: 0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, picture, _, _ := chart(frames + c.rule)

			d.Layout(geom.V2(200, 200))

			assert.Contains(t, drawnFrom(t, picture), c.want+`"`)
		})
	}

	d, picture, _, rect := chart(".bar { fill: red; opacity: 1; transition: all 1s } .bar.on { fill: blue; opacity: 0.5 }")
	d.Layout(geom.V2(200, 200))
	rect.AddClass("on")
	d.Layout(geom.V2(200, 200))
	assert.Contains(t, drawnFrom(t, picture), "opacity: 0.5; fill: rgba(0,0,255,1)")
}

func TestAScriptMovesAShapeItself(t *testing.T) {
	d, picture, _, rect := chart(".bar { opacity: 1 }")
	d.Layout(geom.V2(200, 200))
	frames := []style.Keyframe{
		style.Frame(0, style.Opacity(0)),
		style.Frame(1, style.Opacity(1)),
	}
	moving := d.Animate(rect, frames, style.Timing{Duration: 1, Iterations: 1})

	moving.Seek(0.25, true)
	d.Layout(geom.V2(200, 200))
	assert.Contains(t, drawnFrom(t, picture), "opacity: 0.408", "a quarter of the way, eased")

	moving.Seek(0.5, true)
	d.Layout(geom.V2(200, 200))
	assert.Contains(t, drawnFrom(t, picture), "opacity: 0.802")
}

// TestAPageIsExportedWithTheShapesOfItsTree has a browser apply the rules itself: what ember's rules
// came to is of ember's picture alone.
func TestAPageIsExportedWithTheShapesOfItsTree(t *testing.T) {
	d, picture, _, _ := chart(".bar { fill: red }")
	d.Layout(geom.V2(200, 200))
	require.Contains(t, drawnFrom(t, picture), "fill: rgba(255,0,0,1)")

	var page strings.Builder
	require.NoError(t, export.Write(&page, d))

	assert.Contains(t, page.String(), `<rect class="bar" fill="green" width="8" height="8"></rect>`)
}
