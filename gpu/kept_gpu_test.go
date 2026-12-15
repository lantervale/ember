//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"bytes"
	"fmt"
	"image"
	"runtime"
	"testing"
	"time"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

func TestThePicturesOfSpritesRemovedLeaveTheRenderer(t *testing.T) {
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(200, 100), platform.Background(color.Black))
	win.Add(twod.NewCamera(twod.At(100, 50)))
	layer := twod.NewLayer(0)
	win.Add(layer)
	w.AddEntities(win)
	target := d.CreateTexture(200, 100, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	frame := func() {
		w.RunFrames(1)
		r.sweep()
		r.window(w, win, target, d.NewTimers(), draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
		if err := wgpu.TakeError(); err != nil {
			t.Fatal(err)
		}
	}
	stays := twod.NewSprite(twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 8, 8))), twod.At(20, 20))
	layer.Add(stays)
	frame()
	held := r.images.len()
	const sizes = 30
	for i := range sizes {
		sprite := twod.NewSprite(twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 16+i, 16+i))), twod.At(100, 50))
		layer.Add(sprite)
		frame()
		w.RemoveEntity(sprite)
	}
	// The last sprite's picture may still be named by a draw list's spare
	// room, which the next sprite drawn there takes.
	deadline := time.Now().Add(5 * time.Second)
	for r.images.len() > held+1 && time.Now().Before(deadline) {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
		frame()
	}
	if got := r.images.len(); got > held+1 {
		t.Fatalf("the renderer holds %d pictures after %d sprites came and went, want the %d it had", got, sizes, held)
	}
	runtime.KeepAlive(stays)
}

func TestAReplayedFrameUploadsNothingAndDrawsTheSame(t *testing.T) {
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(200, 100), platform.Background(color.Black))
	doc := ui.NewDocument(ui.CSS("body { color: #fff; font-size: 14px; margin: 8px }"))
	doc.Body().Append(ui.P(ui.Text("Kept on the GPU")), ui.Div(ui.Style("width: 60px; height: 20px; background: #c33")))
	win.Add(doc)
	w.AddEntities(win)
	target := d.CreateTexture(200, 100, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	frame := func() *image.RGBA {
		w.RunFrames(1)
		r.count(w)
		r.window(w, win, target, d.NewTimers(), draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
		if err := wgpu.TakeError(); err != nil {
			t.Fatal(err)
		}
		shot, err := d.Read(target)
		if err != nil {
			t.Fatal(err)
		}

		return shot
	}

	first := frame()
	if w.Stats().Uploaded2D == 0 {
		t.Fatal("the first frame paints, so it uploads")
	}
	second := frame()
	if len(draw.FrontFor(w, win).Refs) != 1 {
		t.Fatal("the second frame refers to the recording")
	}
	if w.Stats().Uploaded2D == 0 || r.ranges.len() != 1 {
		t.Fatalf("the second frame uploads the recording once: %d bytes, %d kept", w.Stats().Uploaded2D, r.ranges.len())
	}
	third := frame()

	if got := w.Stats().Uploaded2D; got != 0 {
		t.Fatalf("a replayed frame uploaded %d bytes, want none", got)
	}
	if !bytes.Equal(first.Pix, second.Pix) || !bytes.Equal(first.Pix, third.Pix) {
		t.Fatal("a replayed frame's pixels differ from the painted frame's")
	}
	lit := 0
	for i := 3; i < len(second.Pix); i += 4 {
		if second.Pix[i-3] > 0 || second.Pix[i-2] > 0 || second.Pix[i-1] > 0 {
			lit++
		}
	}
	if lit == 0 {
		t.Fatal("nothing drawn")
	}
}

func TestAPlacedReplayDrawsWhatAWholeDrawingAtItsPlaceDraws(t *testing.T) {
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(200, 100), platform.Background(color.Black))
	w.AddEntities(win)
	target := d.CreateTexture(200, 100, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	frame := func(paint func(c *draw.List)) *image.RGBA {
		w.RunFrames(1)
		front := draw.FrontFor(w, win)
		paint(front)
		r.count(w)
		r.window(w, win, target, d.NewTimers(), draw.PassesFor(w, win), draw.BackFor(w, win), front)
		if err := wgpu.TakeError(); err != nil {
			t.Fatal(err)
		}
		shot, err := d.Read(target)
		if err != nil {
			t.Fatal(err)
		}

		return shot
	}
	page := func(c *draw.List, dy float32) {
		c.Rect(geom.Rect{X: 20, Y: 20 + dy, W: 60, H: 40}, color.RGB(1, 0, 0))
		c.PushClipRounded(geom.Rect{X: 100, Y: 10 + dy, W: 60, H: 60}, [4]float32{20, 20, 20, 20})
		c.Rect(geom.Rect{X: 90, Y: dy, W: 80, H: 80}, color.RGB(0, 1, 0))
		c.PopClip()
	}
	var rec draw.Recording
	placement := draw.Placement{Offset: geom.V2(0, -15), Clip: geom.Rect{W: 200, H: 70}, Clipped: true}

	still := frame(func(c *draw.List) {
		m := c.Mark()
		page(c, 0)
		if !c.Record(m, &rec) {
			t.Fatal("the page is kept")
		}
	})
	placed := frame(func(c *draw.List) {
		if !c.ReplayAt(&rec, placement) {
			t.Fatal("the page replays placed")
		}
	})
	whole := frame(func(c *draw.List) {
		c.PushClip(placement.Clip)
		page(c, placement.Offset.Y)
		c.PopClip()
	})

	if w.Stats().Uploaded2D == 0 {
		t.Fatal("the whole drawing uploads")
	}
	if bytes.Equal(still.Pix, placed.Pix) {
		t.Fatal("the placed replay drew where the page was")
	}
	if !bytes.Equal(whole.Pix, placed.Pix) {
		t.Fatal("the placed replay's pixels differ from a whole drawing at its place")
	}
}

// scrolledPage is a Document whose viewport scrolls over rows of text,
// in a window of 200 by 100, scrolled to y before it first draws when y
// is not zero, drawn once.
func scrolledPage(t *testing.T, w *world.World, y float32) (*ui.Document, *platform.Window) {
	t.Helper()
	win := platform.NewWindow(platform.Size(200, 100), platform.Background(color.Black))
	sheet := "body { color: #fff; font-size: 13px; margin: 0 } p { margin: 0; height: 22px }"
	doc := ui.NewDocument(ui.ScrollingViewport(), ui.CSS(sheet))
	for i := range 40 {
		doc.Body().Append(ui.P(ui.Text(fmt.Sprintf("Row %d kept", i))))
	}
	win.Add(doc)
	w.AddEntities(win)
	if y != 0 {
		doc.SetScroll(doc.HTML(), geom.V2(0, y))
	}

	return doc, win
}

func TestAPlacedScrollFrameDrawsWhatAWholePaintAtItsScrollDraws(t *testing.T) {
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	target := d.CreateTexture(200, 100, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	shoot := func(win *platform.Window) *image.RGBA {
		w.RunFrames(1)
		r.count(w)
		r.window(w, win, target, d.NewTimers(), draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
		if err := wgpu.TakeError(); err != nil {
			t.Fatal(err)
		}
		shot, err := d.Read(target)
		if err != nil {
			t.Fatal(err)
		}

		return shot
	}
	doc, win := scrolledPage(t, w, 0)
	for range 3 {
		shoot(win)
	}
	still := w.Stats().Uploaded2D

	for _, y := range []float32{37, 37.3, 150} {
		doc.SetScroll(doc.HTML(), geom.V2(0, y))
		placed := shoot(win)
		uploaded := w.Stats().Uploaded2D
		_, fresh := scrolledPage(t, w, y)
		whole := shoot(fresh)
		w.RemoveEntity(fresh)

		if y != 150 && uploaded != still {
			t.Errorf("scrolled to %g, the placed frame uploaded %d bytes, a still frame %d (its scrollbars)", y, uploaded, still)
		}
		if !bytes.Equal(placed.Pix, whole.Pix) {
			t.Errorf("scrolled to %g, the placed frame's pixels differ from a page painted at that scroll", y)
		}
	}
}

// stickyPage is scrolledPage with a sticky header over its rows and a
// fixed badge in its corner.
func stickyPage(t *testing.T, w *world.World, y float32) (*ui.Document, *platform.Window) {
	t.Helper()
	win := platform.NewWindow(platform.Size(200, 100), platform.Background(color.Black))
	sheet := `body { color: #fff; font-size: 13px; margin: 0 } p { margin: 0; height: 22px }
		header { position: sticky; top: 0; height: 16px; background: #246 }
		.badge { position: fixed; right: 10px; bottom: 8px; width: 20px; height: 20px; background: #c33 }`
	doc := ui.NewDocument(ui.ScrollingViewport(), ui.CSS(sheet))
	doc.Body().Append(ui.Header(ui.Text("Stuck")))
	for i := range 40 {
		doc.Body().Append(ui.P(ui.Text(fmt.Sprintf("Row %d kept", i))))
	}
	doc.Body().Append(ui.Div(ui.Class("badge")))
	win.Add(doc)
	w.AddEntities(win)
	if y != 0 {
		doc.SetScroll(doc.HTML(), geom.V2(0, y))
	}

	return doc, win
}

func TestAPlacedStickyFrameDrawsWhatAWholePaintAtItsScrollDraws(t *testing.T) {
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	target := d.CreateTexture(200, 100, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	shoot := func(win *platform.Window) *image.RGBA {
		w.RunFrames(1)
		r.count(w)
		r.window(w, win, target, d.NewTimers(), draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
		if err := wgpu.TakeError(); err != nil {
			t.Fatal(err)
		}
		shot, err := d.Read(target)
		if err != nil {
			t.Fatal(err)
		}

		return shot
	}
	doc, win := stickyPage(t, w, 0)
	for range 3 {
		shoot(win)
	}
	still := w.Stats().Uploaded2D

	for _, y := range []float32{37, 37.3} {
		doc.SetScroll(doc.HTML(), geom.V2(0, y))
		placed := shoot(win)
		uploaded := w.Stats().Uploaded2D
		_, fresh := stickyPage(t, w, y)
		whole := shoot(fresh)
		w.RemoveEntity(fresh)

		if uploaded != still {
			t.Errorf("scrolled to %g, the placed frame uploaded %d bytes, a still frame %d (its scrollbars)", y, uploaded, still)
		}
		if !bytes.Equal(placed.Pix, whole.Pix) {
			t.Errorf("scrolled to %g, the placed frame's pixels differ from a page painted at that scroll", y)
		}
	}
}

// slidingPage is a page with a box sliding by a transition of its transform
// alone, to by pixels over a second, over a paragraph; still, the box at
// still pixels with no transition.
func slidingPage(t *testing.T, w *world.World, to string, still string) (*ui.Document, *ui.Node, *platform.Window) {
	t.Helper()
	win := platform.NewWindow(platform.Size(200, 100), platform.Background(color.Black))
	sheet := `body { color: #fff; font-size: 13px; margin: 0 } p { margin: 0 }
		.m { position: relative; width: 60px; height: 20px; background: #246; transition: transform 1s linear }`
	doc := ui.NewDocument(ui.CSS(sheet))
	mover := ui.Div(ui.Class("m"))
	if still != "" {
		mover = ui.Div(ui.Class("m"), ui.Style("transition: none; transform: "+still))
	}
	doc.Body().Append(mover, ui.P(ui.Text("Row kept below")))
	win.Add(doc)
	w.AddEntities(win)
	_ = to

	return doc, mover, win
}

func TestAPlacedTranslateFrameDrawsWhatAWholePaintAtItsTranslationDraws(t *testing.T) {
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	target := d.CreateTexture(200, 100, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	shoot := func(win *platform.Window) *image.RGBA {
		w.RunFrames(1)
		r.count(w)
		r.window(w, win, target, d.NewTimers(), draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
		if err := wgpu.TakeError(); err != nil {
			t.Fatal(err)
		}
		shot, err := d.Read(target)
		if err != nil {
			t.Fatal(err)
		}

		return shot
	}
	for _, to := range []string{"translateX(60px)", "translateX(61px)"} {
		doc, mover, win := slidingPage(t, w, to, "")
		for range 3 {
			shoot(win)
		}
		still := w.Stats().Uploaded2D
		mover.SetStyle("transform: " + to)
		shoot(win)
		for range 20 {
			shoot(win)
		}
		placed := shoot(win)
		uploaded := w.Stats().Uploaded2D
		value, _ := doc.ComputedValue(mover, "transform")
		_, _, freshWin := slidingPage(t, w, to, value)
		whole := shoot(freshWin)
		w.RemoveEntity(freshWin)
		w.RemoveEntity(win)

		if uploaded != still {
			t.Errorf("sliding to %s, the placed frame uploaded %d bytes, a still frame %d", to, uploaded, still)
		}
		if !bytes.Equal(placed.Pix, whole.Pix) {
			t.Errorf("sliding to %s, at %s, the placed frame's pixels differ from a page painted there", to, value)
		}
	}
}
