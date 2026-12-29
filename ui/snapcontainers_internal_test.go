package ui

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const snapSheet = `
	.port { overflow: auto; height: 90px; }
	.cut { overflow: hidden; height: 80px; }
	.clip { overflow: clip; height: 70px; }
	.y { scroll-snap-type: y mandatory; }
	.x { scroll-snap-type: x proximity; }
	.stop { scroll-snap-align: start; height: 60px; }
	.stuck { position: sticky; top: 0; }
	.fixed { position: fixed; top: 10px; }
	.gone { display: none; }
	.flat { display: contents; }
	.cols { columns: 2; }
`

// everySnapContainer looks for d's snap containers among all its boxes.
func everySnapContainer(d *Document) []*box.Box {
	var found []*box.Box
	var walk func(b *box.Box)
	walk = func(b *box.Box) {
		st := snapStyle(b)
		viewport := b.Kind == box.Viewport
		propagated := b.Node == d.top() && !viewport && d.tree.Root.Kind == box.Viewport
		ofNode := b.Node != nil && (viewport || b.Kind == box.Element) && !propagated
		if ofNode && st.Snap.Type != 0 && scrollContainer(b.Style.Overflow) {
			found = append(found, b)
		}
		for _, c := range b.Children {
			walk(c)
		}
	}
	walk(d.tree.Root)

	return found
}

func TestTheSnapContainersAreThoseAWalkOfEveryBoxFinds(t *testing.T) {
	size := geom.V2(400, 300)
	classes := []string{"port", "cut", "clip", "y", "x", "stop", "stuck", "fixed", "gone", "flat", "cols"}
	most := 0
	for seed := range uint64(20) {
		r := rand.New(rand.NewPCG(seed, 774))
		d := usualDocument(sheetText(snapSheet))
		nodes := []*Node{d.top(), d.pageBody()}
		for i := range 30 {
			n := Div(Text(fmt.Sprint("box ", i)))
			nodes[1+r.IntN(len(nodes)-1)].Append(n)
			nodes = append(nodes, n)
		}
		for step := range 80 {
			n, class := nodes[r.IntN(len(nodes))], classes[r.IntN(len(classes))]
			if n.HasClass(class) {
				n.RemoveClass(class)
			} else {
				n.AddClass(class)
			}
			d.Layout(size)

			want := everySnapContainer(d)
			require.True(t, slices.Equal(want, slices.Collect(d.snapContainers())), "seed %d, step %d", seed, step)
			most = max(most, len(want))
		}
	}
	assert.Greater(t, most, 2, "pages with several of them")
}

func TestALayoutLooksForSnapContainersAmongTheScrollersAlone(t *testing.T) {
	d := usualDocument(sheetText(snapSheet))
	for i := range 200 {
		d.Body().Append(P(Text(fmt.Sprint("paragraph ", i))))
	}
	port := Div(Class("port", "y"), Div(Class("stop"), Text("one")), Div(Class("stop"), Text("two")))
	d.Body().Append(port)
	d.Layout(geom.V2(400, 300))

	assert.Greater(t, len(d.tree.Of), 200)
	assert.LessOrEqual(t, len(d.tree.Live), 2, "the viewport and the box that scrolls")
	containers := slices.Collect(d.snapContainers())
	require.Len(t, containers, 1)
	assert.Same(t, port, containers[0].Node)
}

func TestABoxThatDoesNotScrollSnapsNothing(t *testing.T) {
	d := usualDocument(sheetText(snapSheet))
	box := Div(Class("clip", "y"), Div(Text("before")), Div(Class("stop"), Text("one")), Div(Class("stop"), Text("two")))
	d.Body().Append(box)
	d.Layout(geom.V2(400, 300))

	assert.Zero(t, d.Scroll(box))
	assert.NotContains(t, d.scrollers, box)
	assert.Equal(t, computed.Clip, dom.Data(box).Style.Overflow.Height)
}

func BenchmarkALongPageLooksForItsSnapContainers(b *testing.B) {
	d := usualDocument(sheetText(snapSheet))
	for i := range 5000 {
		d.Body().Append(P(Text(fmt.Sprint("paragraph ", i))))
	}
	d.Layout(geom.V2(400, 300))

	for b.Loop() {
		d.resnap()
	}
}
