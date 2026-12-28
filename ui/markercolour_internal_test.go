package ui

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/kept"
)

const markedItems = `
li { color: green; }
.number { list-style-type: decimal; }
.inside { list-style-position: inside; }
.own::marker { content: "M "; color: blue; }
.before::before { content: "b"; display: list-item; list-style-type: square; }
.before::before::marker { color: blue; }
.red { color: red; }
.red-marker::marker { color: red; }
.red-before::before::marker { color: red; }
.shadow::marker { text-shadow: 1px 1px red; }
.big::marker { font-size: 30px; }
.other::marker { content: "Other "; }
.square { list-style-type: square; }
.pointer::marker { cursor: pointer; }
`

// itemsDrawn is a list of five items of the classes given, the third with more besides once
// it is drawn, or from the start.
func itemsDrawn(t *testing.T, class, besides string, late bool) (*Document, *Node, func() [][]draw.Vertex) {
	t.Helper()
	d := usualDocument(sheetText(markedItems))
	list := dom.NewElement(dom.Ul)
	for range 5 {
		item := dom.NewElement(dom.Li)
		item.AddClass(class)
		item.Append(dom.NewText("item"))
		list.Append(item)
	}
	d.Body().Append(list)
	item := dom.ChildAt(list, 2)
	if !late {
		item.AddClass(besides)
	}
	win := platform.NewWindow(platform.Size(240, 240))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)

	return d, item, func() [][]draw.Vertex {
		w.RunFrames(3)

		return drawing(w, win)
	}
}

// A marker that is given another colour, or anything else that layout does not read, is
// drawn as in a page that had it from the start, with nothing laid out. What layout reads
// lays its item out.
func TestAMarkersNewLooksLayNothingOut(t *testing.T) {
	t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
	cases := []struct {
		class, besides string
		lays           bool
	}{
		{"bullet", "red", false},
		{"number", "red", false},
		{"inside", "red", false},
		{"own", "red", false},
		{"bullet", "red-marker", false},
		{"number", "red-marker", false},
		{"inside", "red-marker", false},
		{"own", "red-marker", false},
		{"before", "red-before", false},
		{"number", "shadow", false},
		{"bullet", "pointer", false},
		{"number", "big", true},
		{"own", "other", true},
		{"number", "square", true},
	}
	for _, c := range cases {
		t.Run(c.class+", "+c.besides, func(t *testing.T) {
			d, item, draws := itemsDrawn(t, c.class, c.besides, true)
			_, _, fresh := itemsDrawn(t, c.class, c.besides, false)
			before := d.placed

			item.AddClass(c.besides)

			// Two drawings written out would fill the screen: that they differ is enough.
			require.True(t, reflect.DeepEqual(fresh(), draws()), "drawn as from the start")
			assert.Equal(t, c.lays, d.placed > before, "laid out")
		})
	}
}

// The pointer over a marker has the marker's cursor as it stands, though nothing was laid
// out since it changed.
func TestAMarkersNewCursorIsThePointers(t *testing.T) {
	d, item, draws := itemsDrawn(t, "inside", "pointer", true)
	item.AddClass("pointer")
	draws()

	var marker *box.Box
	for _, b := range d.tree.Of {
		for _, c := range markersOf(b) {
			if c.Node == item {
				marker = c
			}
		}
	}

	require.NotNil(t, marker)
	assert.Equal(t, computed.Cursor("pointer"), d.cursorAt(marker))
}

func markersOf(b *box.Box) []*box.Box {
	var markers []*box.Box
	for _, c := range b.Children {
		if c.Kind == box.Marker {
			markers = append(markers, c)
		}
		markers = append(markers, markersOf(c)...)
	}

	return markers
}
