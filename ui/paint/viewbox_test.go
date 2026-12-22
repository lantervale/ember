package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func viewBoxInset(top, right, bottom, left float32) computed.ObjectViewBox {
	return computed.ObjectViewBox{
		Kind:   computed.ViewBoxInset,
		Values: [4]computed.Length{computed.Px(top), computed.Px(right), computed.Px(bottom), computed.Px(left)},
	}
}

func TestAnImgShowsItsViewBoxFilledIntoItsBox(t *testing.T) {
	img := ctl(dom.Img, 40, 30, "src", "arrow")
	img.Style.OwnRare().ObjectViewBox = viewBoxInset(3, 0, 0, 5)
	r := pictures(img)

	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10 - 40, Y: 10 - 30, W: 80, H: 60}, imgs[0].Rect,
		"the 5 by 3 view box of the 10 by 6 picture over 40 by 30: eight times wide, ten times high")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 40, H: 30}, imgs[0].Clip, "cut to the view box's place")
}

func TestAnImgsViewBoxIsPlacedByObjectFit(t *testing.T) {
	img := ctl(dom.Img, 50, 100, "src", "arrow")
	img.Style.OwnRare().ObjectViewBox = viewBoxInset(3, 5, 0, 0)
	img.Style.ObjectFit = computed.FitContain
	img.Style.ObjectPosition = computed.TopLeft
	r := pictures(img)

	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10 - 30, W: 100, H: 60}, imgs[0].Rect,
		"a 5 by 3 view box contained in 50 by 100: 50 by 30 at the top, its picture ten times over, its top 30 above it")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 50, H: 30}, imgs[0].Clip)
}

func TestAnImgsEmptyViewBoxShowsItsWholePicture(t *testing.T) {
	img := ctl(dom.Img, 10, 6, "src", "arrow")
	img.Style.OwnRare().ObjectViewBox = viewBoxInset(3, 0, 3, 0)
	r := pictures(img)

	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 10, H: 6}, imgs[0].Rect)
}

func TestACanvasDrawsItsViewBoxIntoItsBox(t *testing.T) {
	w := world.New()
	win := platform.NewWindow(platform.Size(320, 200))
	w.AddEntities(win)
	w.AddPlugins(twod.Plugin{})
	w.Frame(1.0 / 60)
	c := twod.CanvasFor(w, win)
	require.NotNil(t, c)
	b, m, sizes := canvasElement(t)
	b.Node.SetAttr("width", "90")
	b.Node.SetAttr("height", "100")
	b.Style.OwnRare().ObjectViewBox = viewBoxInset(50, 0, 0, 0)

	Paint(c, tree(el(0, 0, 320, 200, nil, b)), Controls(func(*dom.Node) any { return m }))

	assert.Equal(t, []geom.Vec2{geom.V2(90, 100)}, *sizes, "drawn whole, at the scale its view box lands at")
	l := draw.FrontFor(w, win)
	require.NotNil(t, l)
	require.NotEmpty(t, l.Vertices)
	assert.Equal(t, geom.V2(25, -25), l.Vertices[len(l.Vertices)-4].Pos, "its origin above the content box")
	last := l.Batches[len(l.Batches)-1]
	assert.Equal(t, geom.Rect{X: 25, Y: 25, W: 90, H: 50}, last.Clip, "cut to its view box's place")
}
