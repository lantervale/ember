package ui_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// heapHeldKB is the heap in use once the garbage is collected.
func heapHeldKB() int {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return int(m.HeapAlloc) / 1024
}

// contextsPage is a page of 400 stacking contexts, one in nine of sixty
// lines and the rest of one, some holding raised notes: a long article.
func contextsPage() *ui.Document {
	doc := usual.Document(ui.ScrollingViewport(), css.CSS(`
.s { position: relative; z-index: 0; }
.n { position: relative; z-index: 1; }
p { margin: 0; }
`))
	for i := range 400 {
		section := html.Div(ui.Class("s"))
		for j := range i * 7 % 5 {
			section.Append(html.Div(ui.Class("n"), ui.Text(fmt.Sprint("note ", i, " ", j))))
		}
		lines := 1
		if i%9 == 0 {
			lines = 60
		}
		for range lines {
			section.Append(html.P(ui.Text("The quick brown fox jumps over the lazy dog, and the dog sleeps on in the sun.")))
		}
		doc.Body().Append(section)
	}

	return doc
}

// A page scrolled to its end holds the recordings of the contexts in the
// paint's reach, those left behind given back (decision 0286): a few MB
// on this page, where a slot keeping the largest recording it ever held
// kept 26 MB.
func TestAPageScrolledToItsEndHoldsTheRoomOfTheContextsInReach(t *testing.T) {
	doc := contextsPage()
	win := platform.NewWindow(platform.Size(1000, 700))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)
	base := heapHeldKB()

	high := ui.ScrollSize(doc, doc.HTML()).Y - 700
	frames := 0
	for y := float32(0); y < high; y += 90 {
		ui.ScrollTo(doc, doc.HTML(), geom.V2(0, y))
		w.RunFrames(1)
		frames++
	}
	atEnd := heapHeldKB() - base
	ui.ScrollTo(doc, doc.HTML(), geom.V2(0, 0))
	w.RunFrames(3)
	atTop := heapHeldKB() - base
	t.Logf("%d frames over %.0f pt: %+d KB held at the end, %+d KB back at the top", frames, high, atEnd, atTop)

	const most = 6 * 1024
	assert.Less(t, atEnd, most, "the room of the contexts in reach, a paint's worth spare")
	assert.Less(t, atTop, most)
	runtime.KeepAlive(w)
}
