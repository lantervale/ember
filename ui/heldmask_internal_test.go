package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestAMaskThatComesAndGoesOnAnInlineElementRedrawsItsBlocks changes the mask, then the
// picture, of an inline element that holds a block, each frame held to a whole paint.
func TestAMaskThatComesAndGoesOnAnInlineElementRedrawsItsBlocks(t *testing.T) {
	t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
	r := &requested{picture: picture(t, 8, 8)}
	d := usualDocument(FetchImages(r.fetch), sheetText(`
		.ramp { mask-image: linear-gradient(black, transparent); }
		.late { mask-image: url(late.png); }
		.block { background: red; height: 20px; }
	`))
	round := Span(Text("before "), Div(Class("block"), Text("held")), Text(" after"))
	d.Body().Append(round, Div(Class("block")))
	win := platform.NewWindow(platform.Size(200, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)
	was := kept.Held()

	for _, class := range []string{"ramp", "late", "ramp"} {
		w.RunFrames(2)
		round.AddClass(class)
		w.RunFrames(2)
		d.fetching.Wait()
		w.RunFrames(3)
		round.RemoveClass(class)
	}
	w.RunFrames(2)

	assert.Empty(t, d.Warnings())
	assert.Greater(t, kept.Held(), was, "a frame was held to a whole paint")
}
