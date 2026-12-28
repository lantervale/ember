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

const holderSheet = `
	body {
		margin: 0;
	}

	.holder {
		margin: 100px 0 0 100px;
		width: 200px;
		height: 50px;
	}

	.fixed,
	.absolute {
		position: fixed;
		top: 30px;
		left: 30px;
		width: 5px;
		height: 5px;
	}

	.absolute {
		position: absolute;
	}
`

// holder is a box of a fixed and an absolute one, placed by it at 130 and by the window at 30.
func holder() *ui.Node {
	return html.Div(
		ui.Class("holder"),
		html.Div(ui.Class("fixed")),
		html.Div(ui.Class("absolute")),
	)
}

// An animation of a transform has its element hold fixed and absolute boxes until it ends,
// whatever its value, and one of a filter while the value it shows is a filter. The answers
// are Chrome 158's, but for a rotate from none to none that is filled, which holds them there.
func TestAnAnimatedElementHoldsFixedBoxesAsInChrome(t *testing.T) {
	type ends struct{ from, to bool }
	states := []struct{ name, timing string }{
		{"in its delay", "10s linear 5s paused"},
		{"in its delay, filled", "10s linear 5s backwards paused"},
		{"running", "10s linear -5s paused"},
		{"ended", "1s linear -2s"},
		{"ended, filled", "1s linear -2s forwards"},
	}
	moves := map[ends][5]bool{
		{from: true, to: true}:   {true, true, true, false, true},
		{from: false, to: false}: {true, true, true, false, false},
		{from: false, to: true}:  {true, true, true, false, true},
		{from: true, to: false}:  {true, true, true, false, true},
	}
	shows := map[ends][5]bool{
		{from: true, to: true}:   {false, true, true, false, true},
		{from: false, to: false}: {false, false, false, false, false},
		{from: false, to: true}:  {false, true, true, false, true},
		{from: true, to: false}:  {false, true, true, false, true},
	}

	for property, c := range map[string]struct {
		value string
		held  map[ends][5]bool
	}{
		"transform":       {"scale(1)", moves},
		"translate":       {"0px", moves},
		"rotate":          {"1deg", moves},
		"scale":           {"1", moves},
		"filter":          {"blur(1px)", shows},
		"backdrop-filter": {"blur(1px)", shows},
	} {
		written := func(set bool) string {
			if set {
				return property + ": " + c.value
			}

			return property + ": none"
		}
		for between, want := range c.held {
			from, to := written(between.from), written(between.to)
			keyframes := "@keyframes a { from { " + from + " } to { " + to + " } }"

			for i, state := range states {
				t.Run(from+", "+to+", "+state.name, func(t *testing.T) {
					doc := usual.Document(css.CSS(holderSheet + keyframes))
					box := holder()
					doc.Body().Append(box)
					held := func(timing string) [2]bool {
						box.SetAttr("style", timing)
						doc.Layout(geom.V2(400, 300))
						inside := box.Children()

						return [2]bool{doc.BorderBox(inside[0]).X > 100, doc.BorderBox(inside[1]).X > 100}
					}

					assert.Equal(t, [2]bool{}, held(""), "before")
					assert.Equal(t, [2]bool{want[i], want[i]}, held("animation: a "+state.timing))
					assert.Equal(t, [2]bool{}, held(""), "taken off")
				})
			}
		}
	}
}

func TestAnElementGivesFixedBoxesBackOnceItsMoveEnds(t *testing.T) {
	const keyframes = `
		@keyframes turn {
			to {
				transform: scale(1);
			}
		}

		@keyframes blur {
			from,
			to {
				filter: blur(1px);
			}
		}
	`
	for name, c := range map[string]struct{ before, after string }{
		"an animation of a transform":   {"", "animation: turn 0.5s linear"},
		"an animation of a filter":      {"", "animation: blur 0.5s linear"},
		"a transition from a transform": {"transform: scale(1)", "transition: transform 0.5s linear"},
		"a transition from a rotate":    {"rotate: 1deg", "transition: rotate 0.5s linear"},
		"a transition from a filter":    {"filter: blur(1px)", "transition: filter 0.5s linear"},
		"a transition in its delay":     {"filter: blur(1px)", "transition: filter 0.1s linear 0.4s"},
	} {
		t.Run(name, func(t *testing.T) {
			box := holder()
			l := liveDocWith(t, []ui.DocumentOption{css.CSS(holderSheet + keyframes)}, box)
			fixed := box.Children()[0]
			box.SetAttr("style", c.before)
			l.frames(2)

			box.SetAttr("style", c.after)
			l.frames(10)
			assert.InDelta(t, 130, l.doc.BorderBox(fixed).X, 0.01, "while it runs")

			l.frames(40)
			assert.InDelta(t, 30, l.doc.BorderBox(fixed).X, 0.01, "once it ended")
		})
	}
}
