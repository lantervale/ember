package ui

import (
	"fmt"
	"image"
	"runtime"
	"testing"
	"weak"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

// lettersDrawn are the pictures of letters that win's last frame drew from.
func lettersDrawn(w *world.World, win *platform.Window) map[weak.Pointer[image.Alpha]]bool {
	drawn := map[weak.Pointer[image.Alpha]]bool{}
	note := func(batches []draw.Batch) {
		for _, b := range batches {
			if b.Atlas != nil {
				drawn[weak.Make(b.Atlas.Atlas)] = true
			}
		}
	}

	list := draw.FrontFor(w, win)
	note(list.Batches)
	for _, ref := range list.Refs {
		_, _, batches := ref.Rec.Data()
		note(batches)
	}

	return drawn
}

// TestALetterOfAPageGoneIsLetGoOf shows a page of many sizes of letters in a frame, and then a short
// one in its place, as a tab does.
func TestALetterOfAPageGoneIsLetGoOf(t *testing.T) {
	const sizes = 14
	win := platform.NewWindow(platform.Size(600, 500))
	tab := Iframe(nil, Attr("style", "border: 0; width: 600px; height: 500px"))
	host := usualDocument(ScrollingViewport())
	host.Body().Append(tab)
	win.Add(host)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(590, 490))
	show := func(sizes int) {
		page := usualDocument(ScrollingViewport())
		for i := range sizes {
			style := fmt.Sprintf("margin: 0; font-size: %dpx", 9+i)
			page.Body().Append(P(Attr("style", style), Text("letters")))
		}
		host.SetFrame(tab, page)
		w.RunFrames(6)
	}

	show(sizes)
	letters := lettersDrawn(w, win)
	require.GreaterOrEqual(t, len(letters), sizes-1)
	show(1)
	still := lettersDrawn(w, win)
	for range 3 {
		runtime.GC()
	}

	held := 0
	for letter := range letters {
		if letter.Value() != nil && !still[letter] {
			held++
		}
	}
	assert.Zero(t, held, "atlases of the page gone, of %d", len(letters))
	runtime.KeepAlive(w)
	runtime.KeepAlive(host)
}
