package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

func TestAProgramSaysHowManyPointsOfShadowsAreKept(t *testing.T) {
	t.Cleanup(func() { ui.KeepShadows(ui.DefaultKeptShadows) })
	caches.Shared.Empty("shadows")
	draw := func(blurs ...string) {
		d := usual.Document()
		for _, blur := range blurs {
			d.Body().Append(html.Div(css.Style("width: 50px; height: 50px; box-shadow: 0 0 " + blur + " black")))
		}
		win := platform.NewWindow(platform.Size(400, 400))
		win.Add(d)
		ember.New().AddEntities(win).RunFrames(1)
	}
	held := func() int {
		_, points := ui.KeptShadows()

		return points
	}

	limit, points := ui.KeptShadows()
	assert.Equal(t, 1<<20, limit)
	assert.Zero(t, points)

	draw("10px")
	one := held()
	assert.Positive(t, one)
	draw("10px", "12px")
	assert.Greater(t, held(), one, "both are kept")

	ui.KeepShadows(one)
	assert.Zero(t, held(), "over a smaller limit they leave at once")
	draw("10px")
	assert.Equal(t, one, held(), "one that fits stays")

	ui.KeepShadows(-1)
	limit, _ = ui.KeptShadows()
	assert.Zero(t, limit)
	draw("10px")
	assert.Equal(t, one, held(), "the last one made stays, whatever the limit")
}
