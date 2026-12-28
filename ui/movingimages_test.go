package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

func imageAt(t *testing.T, property, to string, at float64) string {
	t.Helper()
	win := platform.NewWindow(platform.Size(320, 200))
	sheet := `.card { width: 80px; height: 20px; ` + property + `: url(own.png) }`
	doc := usual.Document(css.CSS(sheet))
	card := html.Div(ui.Class("card"))
	doc.Body().Append(card)
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)
	frames := []css.ScriptKeyframe{
		{Offset: 0, Declarations: property + ": url(a.png)"},
		{Offset: 1, Declarations: property + ": " + to},
	}
	timing := css.ScriptTiming{Duration: 100, Iterations: 1, Fill: "both", Easing: "linear"}

	animation := css.Animate(doc, card, frames, timing)
	animation.Seek(at, true)
	w.RunFrames(1)

	value, _ := css.ComputedValue(doc, card, property)
	return value
}

func TestAnAnimatedImageReadsAsTheEndItShows(t *testing.T) {
	for _, property := range []string{"background-image", "mask-image", "border-image-source", "mask-border-source"} {
		before := imageAt(t, property, `url("b.png")`, -30)
		early := imageAt(t, property, `url("b.png")`, 30)
		late := imageAt(t, property, `url("b.png")`, 70)

		assert.Equal(t, `url("a.png")`, before, property)
		assert.Equal(t, `url("a.png")`, early, property)
		assert.Equal(t, `url("b.png")`, late, property)
	}
}

func stillImage(t *testing.T, property, value string) string {
	t.Helper()
	win := platform.NewWindow(platform.Size(320, 200))
	doc := usual.Document(css.CSS(`.card { ` + property + `: ` + value + ` }`))
	card := html.Div(ui.Class("card"))
	doc.Body().Append(card)
	win.Add(doc)
	ember.New().AddEntities(win).RunFrames(1)

	text, _ := css.ComputedValue(doc, card, property)
	return text
}

func TestAnAnimatedGradientReadsAsTheSameGradientStill(t *testing.T) {
	const gradient = "linear-gradient(red, currentcolor)"
	for _, property := range []string{"background-image", "mask-image", "border-image-source", "mask-border-source"} {
		late := imageAt(t, property, gradient, 70)
		still := stillImage(t, property, gradient)

		assert.Equal(t, still, late, property)
		assert.Contains(t, late, "linear-gradient(", property)
	}
}
