//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported frame

import (
	"testing"
	"unsafe"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

// A frame of more vertices than the device's largest buffer holds draws
// what fits and says so: made whole, its buffer is refused and submitting
// aborts the process.
func TestAFramePastTheDevicesBuffersDrawsWhatFits(t *testing.T) {
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{})
	win := platform.NewWindow(platform.Size(64, 64), platform.Background(color.Black))
	w.AddEntities(win)
	w.RunFrames(1)

	front := &draw.List{}
	front.Reset(0)
	for len(front.Vertices)*int(unsafe.Sizeof(draw.Vertex{})) <= maxBuffer {
		front.Rect(geom.Rect{W: 64, H: 64}, color.RGB(1, 0, 0))
		front.Rect(geom.Rect{X: -10, Y: -10, W: 1, H: 1}, color.White)
	}
	target := d.CreateTexture(64, 64, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	r.window(w, win, target, d.NewTimers(), nil, nil, front)
	if err := wgpu.TakeError(); err != nil {
		t.Fatal(err)
	}
	if r.err == nil {
		t.Error("the cut frame is not reported")
	}

	img, err := d.Read(target)
	if err != nil {
		t.Fatal(err)
	}
	if c := img.RGBAAt(32, 32); c.R < 250 {
		t.Errorf("the middle is %v, want what fits drawn, red", c)
	}
}
