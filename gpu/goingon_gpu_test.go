//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"fmt"
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"
	_ "github.com/lantervale/ember/ui/svg" // reads the filters of the page
	"github.com/lantervale/ember/world"
)

// filteredPage is a page with a bar of boxes over it, each with a backdrop filter.
type filteredPage struct {
	doc   *ui.Document
	under *ui.Node
	boxes []*ui.Node
	after *ui.Node
	w     *world.World
	win   *platform.Window
}

const filteredW, filteredH = 300, 200

func newFilteredPage(filter string) *filteredPage {
	p := &filteredPage{doc: usual.Document(css.CSS(`
		body {
			margin: 0;
			height: 200px;
			background: linear-gradient(90deg, #06c, #fc0);
		}

		.under {
			position: absolute;
			inset: 20px 40px 60px;
			background: #c30;
		}

		.box {
			position: absolute;
			top: 10px;
			width: 50px;
			height: 40px;
			border: 2px solid #fff;
		}

		.after {
			position: absolute;
			left: 200px;
			top: 150px;
			width: 30px;
			height: 30px;
			background: #0a0;
		}
	`))}
	p.under = html.Div(ui.Class("under"))
	p.doc.Body().Append(p.under)
	for i := range 4 {
		box := html.Div(ui.Class("box"), css.Style(fmt.Sprintf("left: %dpx; backdrop-filter: %s", 10+45*i, filter)))
		p.boxes = append(p.boxes, box)
		p.doc.Body().Append(box)
	}
	p.after = html.Div(ui.Class("after"))
	p.doc.Body().Append(p.after)
	p.w = world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	p.win = platform.NewWindow(platform.Size(filteredW, filteredH))
	p.win.Add(p.doc)
	p.w.AddEntities(p.win)

	return p
}

// shotBy is what r draws of the page as it is now.
func (p *filteredPage) shotBy(t *testing.T, r *webgpu2D) *image.RGBA {
	t.Helper()
	d := device(t)
	target := d.CreateTexture(filteredW, filteredH, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	defer target.Release()
	passes := draw.PassesFor(p.w, p.win)
	r.window(p.w, p.win, target, d.NewTimers(), passes, draw.BackFor(p.w, p.win), draw.FrontFor(p.w, p.win))
	require.NoError(t, wgpu.TakeError())
	shot, err := d.Read(target)
	require.NoError(t, err)

	return shot
}

func freshRenderer(t *testing.T) *webgpu2D {
	t.Helper()
	r := &webgpu2D{}
	r.listCaches(&caches.Registry{})
	require.NoError(t, r.init(device(t)))

	return r
}

// surfaces are the textures as large as the page that r holds.
func surfaces(r *webgpu2D) int {
	large := map[*wgpu.Texture]bool{}
	for _, target := range r.targets {
		if target.gpu.Width*target.gpu.Height > filteredW*filteredH*8/10 {
			large[target.gpu] = true
		}
	}

	return len(large)
}

func TestAPageUnderBackdropFiltersGoesOnInOneTexture(t *testing.T) {
	filtered, plain := newFilteredPage("brightness(1)"), newFilteredPage("none")
	filtered.w.RunFrames(2)
	plain.w.RunFrames(2)
	r := freshRenderer(t)

	assert.Zero(t, apart(plain.shotBy(t, freshRenderer(t)), filtered.shotBy(t, r)), "a filter that changes nothing")
	assert.Equal(t, 1, surfaces(r))
}

// TestAPageUnderBackdropFiltersIsDrawnAnewWhereItChanged changes what is under the boxes, one of them, its
// filter, and what is after them, and holds the renderer that kept its textures to one that never drew.
func TestAPageUnderBackdropFiltersIsDrawnAnewWhereItChanged(t *testing.T) {
	page := newFilteredPage("invert(1) blur(2px)")
	kept := freshRenderer(t)
	page.w.RunFrames(2)
	first := page.shotBy(t, kept)
	assert.Equal(t, 1, surfaces(kept))

	for _, change := range []struct {
		what string
		do   func()
	}{
		{"nothing", func() {}},
		{"what is under them", func() { page.under.SetAttr("style", "background: #339") }},
		{"the second box", func() {
			page.boxes[1].SetAttr("style", "left: 55px; backdrop-filter: invert(1) blur(2px); background: #fff8")
		}},
		{"the last filter", func() { page.boxes[3].SetAttr("style", "left: 145px; backdrop-filter: invert(0.3)") }},
		{"what is after them", func() { page.after.SetAttr("style", "background: #000") }},
		{"the first loses its filter", func() { page.boxes[0].SetAttr("style", "left: 10px") }},
		{"one mixes with what is under it", func() {
			page.after.SetAttr("style", "mix-blend-mode: difference; background: #fff")
		}},
		{"and no more", func() { page.after.SetAttr("style", "background: #fff") }},
		{"none has a filter", func() {
			for i, box := range page.boxes {
				box.SetAttr("style", fmt.Sprintf("left: %dpx", 10+45*i))
			}
		}},
		{"all have again", func() {
			for i, box := range page.boxes {
				box.SetAttr("style", fmt.Sprintf("left: %dpx; backdrop-filter: sepia(1)", 10+45*i))
			}
		}},
	} {
		change.do()
		for range 3 {
			page.w.RunFrames(1)
			assert.Zero(t, apart(page.shotBy(t, freshRenderer(t)), page.shotBy(t, kept)), "changed: %s", change.what)
		}
	}
	assert.Positive(t, apart(first, page.shotBy(t, kept)))
	assert.Equal(t, 1, surfaces(kept))
}

// TestAPassKeptIsDrawnAgainWhereAnotherWentOnInItsTexture has the passes of such a page made by hand, so that
// each changes while the lists of the others stay as they were drawn.
func TestAPassKeptIsDrawnAgainWhereAnotherWentOnInItsTexture(t *testing.T) {
	const w, h = 60, 40
	screen := geom.Rect{W: w, H: h}
	pass := func(width, height int) *draw.Pass {
		p := draw.NewPass()
		p.Width, p.Height, p.Screen = width, height, geom.V2(float32(width), float32(height))

		return p
	}
	page, part, next := pass(w, h), pass(20, 20), pass(w, h)
	page.Passing, next.Passing = true, true
	front := &draw.List{}
	page.List.Rect(screen, color.RGB(0, 0, 1))
	part.List.Picture(geom.Rect{X: -10, Y: -10, W: w, H: h}, page, draw.Alpha, nil)
	goOn := func(square geom.Rect) {
		next.List.Reset(0)
		next.List.Picture(screen, page, draw.Alpha, nil)
		next.List.Picture(geom.Rect{X: 30, Y: 10, W: 20, H: 20}, part, draw.Alpha, nil)
		next.List.Rect(square, color.RGB(1, 0, 0))
	}
	goOn(geom.Rect{X: 5, Y: 5, W: 25, H: 25})
	front.Picture(screen, next, draw.Alpha, nil)

	world, win := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{}), platform.NewWindow(platform.Size(w, h))
	d := device(t)
	target := d.CreateTexture(w, h, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	shot := func(r *webgpu2D) *image.RGBA {
		r.window(world, win, target, d.NewTimers(), []*draw.Pass{page, part, next}, nil, front)
		require.NoError(t, wgpu.TakeError())
		drawn, err := d.Read(target)
		require.NoError(t, err)

		return drawn
	}
	kept := freshRenderer(t)
	same := func(what string) {
		assert.Zero(t, apart(shot(freshRenderer(t)), shot(kept)), what)
	}

	same("the first frame")
	assert.Same(t, kept.targets[page.Target].gpu, kept.targets[next.Target].gpu)
	drawings := kept.drawings
	same("nothing changed")
	assert.Equal(t, drawings, kept.drawings, "nothing is drawn")

	goOn(geom.Rect{X: 5, Y: 5, W: 4, H: 4})
	same("less is drawn in what goes on")

	part.List.Reset(0)
	part.List.Picture(geom.Rect{X: -5, Y: -5, W: w, H: h}, page, draw.Alpha, nil)
	same("another part is shown")

	front.Reset(0)
	front.Picture(screen, next, draw.Alpha, nil)
	front.Picture(geom.Rect{W: 30, H: 20}, page, draw.Alpha, nil)
	same("the page is read after it, and so has a texture of its own")
	assert.NotSame(t, kept.targets[page.Target].gpu, kept.targets[next.Target].gpu)
}

// TestAListDrawnTwiceIsWholeWhereOneOfItsPassesGoesOn has the page drawn by two passes, one of them through
// an effect, as a url() filter of a backdrop has it.
func TestAListDrawnTwiceIsWholeWhereOneOfItsPassesGoesOn(t *testing.T) {
	filtered, plain := newFilteredPage("brightness(1)"), newFilteredPage("none")
	filter := `<filter id="same" color-interpolation-filters="sRGB" x="0" y="0" width="1" height="1">` +
		`<feColorMatrix values="1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0"/></filter>`
	hidden := []ui.Arg{css.Style("position: absolute"), ui.Attr("width", "0"), ui.Attr("height", "0")}
	filtered.doc.Body().Append(html.Svg(filter, hidden...))
	for i, box := range filtered.boxes[2:] {
		box.SetAttr("style", fmt.Sprintf("left: %dpx; backdrop-filter: url(#same)", 100+45*i))
	}
	filtered.w.RunFrames(3)
	plain.w.RunFrames(3)
	r := freshRenderer(t)

	assert.LessOrEqual(t, furthest(plain.shotBy(t, freshRenderer(t)), filtered.shotBy(t, r)), 1)
	assert.True(t, r.goingOn)
}

// TestATextureThatOutlivesTheFrameIsNotGoneOnIn is by css-om: a camera's texture, which another window shows
// too, and a pass before it, with what it held the frame before.
func TestATextureThatOutlivesTheFrameIsNotGoneOnIn(t *testing.T) {
	const w, h = 60, 40
	screen := geom.Rect{W: w, H: h}
	pass := func() *draw.Pass {
		p := draw.NewPass()
		p.Width, p.Height, p.Screen = w, h, geom.V2(w, h)

		return p
	}
	shows := func(p *draw.Pass) *draw.List {
		list := &draw.List{}
		list.Picture(screen, p, draw.Alpha, nil)

		return list
	}
	before, camera, next := pass(), pass(), pass()
	before.List.Picture(screen, camera, draw.Alpha, nil)
	camera.List.Rect(screen, color.RGB(0, 0, 1))
	next.List.Picture(screen, camera, draw.Alpha, nil)
	next.List.Rect(screen, color.RGB(1, 0, 0))

	world := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	one, two := platform.NewWindow(platform.Size(w, h)), platform.NewWindow(platform.Size(w, h))
	d, r := device(t), freshRenderer(t)
	target := d.CreateTexture(w, h, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	blueIn := func(win *platform.Window, passes []*draw.Pass, front *draw.List) bool {
		r.window(world, win, target, d.NewTimers(), passes, nil, front)
		require.NoError(t, wgpu.TakeError())
		shot, err := d.Read(target)
		require.NoError(t, err)
		at := shot.RGBAAt(30, 20)

		return at.B == 255 && at.R == 0
	}

	assert.False(t, blueIn(one, []*draw.Pass{camera, next}, shows(next)))
	assert.True(t, blueIn(two, nil, shows(camera)), "another window")

	passes := []*draw.Pass{before, camera, next}
	blueIn(one, passes, shows(before))
	assert.True(t, blueIn(one, passes, shows(before)), "the frame before")
}

// furthest is the most that two frames differ by in one byte.
func furthest(a, b *image.RGBA) int {
	most := 0
	for i := range a.Pix {
		most = max(most, int(a.Pix[i])-int(b.Pix[i]), int(b.Pix[i])-int(a.Pix[i]))
	}

	return most
}

// apart is how many bytes of two frames differ.
func apart(a, b *image.RGBA) int {
	n := 0
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			n++
		}
	}

	return n
}
