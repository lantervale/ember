package paint

import (
	"runtime"
	"testing"
	"weak"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// clippingPage is a page holding an open select in a panel that clips it
// and moves, painted apart from the rest.
func clippingPage() (*box.Tree, Option) {
	page, sel, machine, find := selectPage(20, 50, three()...)
	machine.Do(control.Activate)

	inner := el(0, 0, 200, 200, func(s *computed.Computed) {
		s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	}, el(0, 0, 100, 100, bg(red)))
	moving := el(0, 0, 200, 200, func(s *computed.Computed) {
		s.Position = computed.Relative
		s.ZIndex, s.ZAuto = 1, false
	}, inner)
	moving.Node = dom.NewElement(dom.Div)
	sel.Parent.Append(moving)

	return page, find
}

// fillEveryGap paints page and draws each of its chunks again, as a
// replay does, and reports how many it drew.
func fillEveryGap(t *testing.T, page *box.Tree, find Option) int {
	t.Helper()

	var set LiveSet
	frame := Frame{
		Live:   &set,
		Moving: func(n *dom.Node) bool { return n.Tag() == dom.Div },
	}
	canvas, _ := onCanvas(t)
	Paint(canvas, page, find, Each(&frame))

	gaps := set.Gaps()
	for i := range gaps {
		FillGap(canvas, &set, i, 0, find)
	}

	return len(gaps)
}

func TestAPageIsLetGoOnceWalked(t *testing.T) {
	at := geom.V2(30, 60)

	walks := []struct {
		name string
		walk func(page *box.Tree, find Option)
	}{
		{"painted", func(page *box.Tree, find Option) { Paint(newRecorder(), page, find) }},
		{"filled in its gaps", func(page *box.Tree, find Option) { fillEveryGap(t, page, find) }},
		{"hit", func(page *box.Tree, find Option) { HitTest(page, at, find) }},
		{"picked from", func(page *box.Tree, find Option) { PickOption(page, at, find) }},
	}

	for _, w := range walks {
		t.Run(w.name, func(t *testing.T) {
			gone := func() weak.Pointer[box.Box] {
				page, find := clippingPage()
				w.walk(page, find)
				return weak.Make(page.Root)
			}()

			// A pool keeps what it holds through one collection.
			runtime.GC()

			if gone.Value() != nil {
				t.Error("the page walked is still held")
			}
		})
	}
}

func TestTheClippingPageHasChunksToFill(t *testing.T) {
	page, find := clippingPage()

	if fillEveryGap(t, page, find) < 2 {
		t.Error("the moving box and the open list are not both chunks")
	}
}
