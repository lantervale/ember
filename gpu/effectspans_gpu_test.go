//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"testing"
	"time"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/world"
)

// tinted is a picture named blurred, shown through an effect.
type tinted struct{ twod.Item }

func (p *tinted) Draw(c *twod.Canvas) {
	before := c.NamePictures("blurred")
	c.BeginPicture()
	c.Rect(geom.Rect{W: 50, H: 50}, color.White)
	pic := c.EndPicture(0)
	c.NamePictures(before)
	tint := c.Effect(`fn effect(vUV: vec2f) -> vec4f { return color(vUV); }`)
	tint.SetName("tint")
	c.DrawPicture(pic, tint)
}

func TestAPicturesEffectsAreTimedUnderItsName(t *testing.T) {
	d := device(t)
	r := &webgpu2D{}
	if err := r.init(d); err != nil {
		t.Fatal(err)
	}
	w := world.New().AddPlugins(wm.Plugin{}, twod.Plugin{})
	win := platform.NewWindow(platform.Size(200, 100))
	win.Add(twod.NewCamera(), twod.Build(&tinted{Item: twod.Base()}, "tinted"))
	w.AddEntities(win)
	w.RunFrames(2)
	target := d.CreateTexture(200, 100, wgpu.RGBA8Unorm, wgpu.UsageRenderAttachment|wgpu.UsageCopySrc)
	timers := d.NewTimers()
	timers.On = true
	spans := map[string]time.Duration{}
	for range 8 {
		timers.Frame(func(s wgpu.SpanTime) { spans[s.Name] = s.Took() })
		r.window(w, win, target, timers, draw.PassesFor(w, win), draw.BackFor(w, win), draw.FrontFor(w, win))
		if _, err := d.Read(target); err != nil {
			t.Fatal(err)
		}
	}
	if len(spans) == 0 {
		t.Skip("this GPU writes no timestamps")
	}
	if _, ok := spans["pass blurred"]; !ok {
		t.Errorf("the picture's pass is not timed under its name: %v", spans)
	}
	if _, ok := spans["effects blurred · tint"]; !ok {
		t.Errorf("its effects are not timed under its name and theirs: %v", spans)
	}
}
