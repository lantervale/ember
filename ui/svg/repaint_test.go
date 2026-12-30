package svg_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestAWindowShowsWhatTheRulesNowSayOfAShape has a window paint an svg again of whose shapes, or of
// whose copies, the rules say something else, once a class above it changes. Neither changes the svg's
// own style or its size, and a box beside it changes at the same time, which alone would be all there
// is to paint.
func TestAWindowShowsWhatTheRulesNowSayOfAShape(t *testing.T) {
	const blue = "fill: rgba(0,0,255,1)"
	for name, rule := range map[string]string{
		"a shape":                        ".on .own { fill: blue }",
		"a shape, by a variable":         ".on { --ink: blue } .own { fill: var(--ink, red) }",
		"a copy, by a variable":          ".on { --ink: blue } .ring { fill: var(--ink, red) }",
		"a copy, by a variable of a use": ".on use { --ink: blue } .ring { fill: var(--ink, red) }",
	} {
		t.Run(name, func(t *testing.T) {
			symbol := holding(ofSVG("symbol", "id", "bell"), ofSVG("path", "class", "ring", "d", "M0 0h8v8z"))
			icon := holding(ofSVG("svg", "class", "apart"),
				ofSVG("path", "class", "own", "d", "M9 0h8v8z"),
				ofSVG("use", "href", "#bell"),
			)
			around, beside := html.Div(icon), html.Div(ui.Class("apart", "box"))
			d := usual.Document(ui.ScrollingViewport(), css.CSS(rule+`
				.apart { isolation: isolate; }
				.box { width: 20px; height: 20px; background: gray; }
				.lit { background: gold; }
			`))
			d.Body().Append(holding(ofSVG("svg", "style", "display: none"), symbol), around, beside)
			win := platform.NewWindow(platform.Size(300, 200))
			win.Add(d)
			w := ember.New().AddEntities(win)
			w.RunFrames(3)
			t.Cleanup(kept.Set(kept.Check, func(what string) { t.Errorf("%.200s", what) }))

			for range 3 {
				around.AddClass("on")
				beside.AddClass("lit")
				w.RunFrames(2)
				assert.Contains(t, drawnFrom(t, icon), blue)

				around.RemoveClass("on")
				beside.RemoveClass("lit")
				w.RunFrames(2)
				assert.NotContains(t, drawnFrom(t, icon), blue)
			}
		})
	}
}

// TestAWindowShowsAShapeThatNoRuleReachesAnyMore takes away the one class by which a rule said something
// of what the svg holds: its shapes are styled no more, and lose what the rule said.
func TestAWindowShowsAShapeThatNoRuleReachesAnyMore(t *testing.T) {
	icon := holding(ofSVG("svg", "class", "apart on"), ofSVG("path", "d", "M0 0h8v8z"))
	beside := html.Div(ui.Class("apart", "box"))
	d := usual.Document(ui.ScrollingViewport(), css.CSS(`
		.on path { fill: blue; }
		.apart { isolation: isolate; }
		.box { width: 20px; height: 20px; background: gray; }
		.lit { background: gold; }
	`))
	d.Body().Append(icon, beside)
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)
	t.Cleanup(kept.Set(kept.Check, func(what string) { t.Errorf("%.200s", what) }))

	icon.RemoveClass("on")
	beside.AddClass("lit")
	w.RunFrames(2)

	assert.NotContains(t, drawnFrom(t, icon), "fill")
}
