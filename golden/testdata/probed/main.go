// Command probed lights a floor and asks a light probe about it, for the
// golden package's test that a hidden capture answers a probe the same
// frame after it asked whatever the GPU's pace: it prints the frame the
// probe is first answered on.
package main

import (
	"fmt"
	"image"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/twod/light"
	"github.com/lantervale/ember/world"
)

// Report prints the frame on which the probe is first answered.
type Report struct {
	probe *light.Probe
	frame int
	said  bool
}

func (r *Report) Update(world.Frame) {
	r.frame++
	if r.said || !r.probe.Ready() {
		return
	}
	r.said = true
	fmt.Printf("probe answered at frame %d\n", r.frame)
}

func floor() *twod.Texture {
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for i := range img.Pix {
		img.Pix[i] = 255
	}

	return twod.NewTexture(img)
}

func main() {
	win := platform.NewWindow(platform.Title("Golden Probed"), platform.Size(200, 100), platform.FixedSize())
	lit := twod.NewLayer(0, light.Lit()).Add(twod.NewSprite(floor()))
	probe := light.NewProbe()
	things := twod.NewLayer(1).Add(light.NewPoint(120, color.White), probe)
	win.Add(lit, things, twod.NewCamera())

	ember.New().
		AddEntities(win).
		AddSystems(&Report{probe: probe}).
		MustRun()
}
