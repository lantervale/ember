// Package redrawn has pictures that can be drawn again, as those of shapes can, so that their pixels need
// not stay in Go once they are on the GPU.
package redrawn

import (
	"image"
	"image/color"
	"sync"
	"sync/atomic"
	"weak"

	"github.com/lantervale/ember/internal/memsize"
)

// Image is a picture whose pixels are let go of once they are on the GPU (Spend), and drawn again for
// whoever asks for them after that: another window's renderer, or a CPU effect. Its size stays known. It
// may be asked from any goroutine.
type Image struct {
	// InRoom is set for a picture whose draw takes its pixels from Room, which may have them back.
	InRoom bool

	size image.Rectangle
	draw func() (*image.RGBA, error)

	// asked is set once Ask was.
	asked atomic.Bool

	mu     sync.Mutex
	pixels *image.RGBA
	// lent is set once someone else was given pixels, who may hold them.
	lent bool
	// spent is set once the pixels were on the GPU: Prepare has nothing to do then.
	spent bool
	// again are pixels drawn again, for as long as someone else holds them.
	again weak.Pointer[image.RGBA]

	// held guards letGo apart from mu, which a draw may hold for long.
	held sync.Mutex
	// letGo has each renderer let go of what it holds of m on its GPU.
	letGo []func()
}

// New is the picture of pixels, which start at 0, 0 and draw draws again.
func New(pixels *image.RGBA, draw func() (*image.RGBA, error)) *Image {
	return &Image{size: pixels.Rect, draw: draw, pixels: pixels}
}

// Later is a picture of size, from 0, 0, that nobody has drawn yet: draw does as it is first asked for, on
// the GPU as soon as it is in view.
func Later(size image.Point, draw func() (*image.RGBA, error)) *Image {
	return &Image{size: image.Rectangle{Max: size}, draw: draw}
}

// RGBA are the pixels of m, drawn again when they were let go of. Where that fails they are clear.
func (m *Image) RGBA() *image.RGBA {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pixels != nil {
		m.lent = true
		return m.pixels
	}
	if pixels := m.again.Value(); pixels != nil {
		return pixels
	}

	pixels := m.drawn()
	m.again = weak.Make(pixels)

	return pixels
}

// Ready reports whether m has its pixels, was spent, or is being drawn: whether a Prepare is of no use.
func (m *Image) Ready() bool {
	if !m.mu.TryLock() {
		return true
	}
	defer m.mu.Unlock()

	return m.pixels != nil || m.spent
}

// Ask reports whether a Prepare of m is to be started: to one alone, however long that one then waits.
func (m *Image) Ask() bool { return !m.Ready() && m.asked.CompareAndSwap(false, true) }

// Prepare draws m now, for a Spend to come, where it was never spent and has no pixels. It is for a
// goroutine beside the frame; a Spend meanwhile waits for it.
func (m *Image) Prepare() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pixels == nil && !m.spent {
		m.pixels = m.drawn()
	}
}

// Spend gives use the pixels of m, for as long as it runs, and has m hold none after it: they are on the
// GPU then. Those in a Room that nobody else was given are used again for the next picture.
func (m *Image) Spend(use func(pixels *image.RGBA)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	pixels, lent := m.pixels, m.lent
	if pixels == nil {
		pixels, lent = m.again.Value(), true
	}
	if pixels == nil {
		pixels, lent = m.drawn(), false
	}

	use(pixels)

	m.pixels, m.lent, m.spent = nil, false, true
	if m.InRoom && !lent {
		giveBack(pixels)
	}
}

// OnGPU tells m that a renderer holds its pixels on a GPU, and lets go of them by letGo.
func (m *Image) OnGPU(letGo func()) {
	m.held.Lock()
	defer m.held.Unlock()
	m.letGo = append(m.letGo, letGo)
}

// LeaveGPU has the renderers let go of m now, where whoever showed it is done with it: the collector, which
// has them do so otherwise, does not see how much a GPU holds. Shown after all, m is drawn again.
func (m *Image) LeaveGPU() {
	m.held.Lock()
	letGo := m.letGo
	m.letGo = nil
	m.held.Unlock()

	for _, one := range letGo {
		one()
	}
}

// drawn is m drawn, or clear pixels where that fails.
func (m *Image) drawn() *image.RGBA {
	pixels, err := m.draw()
	if err != nil || pixels == nil || pixels.Rect != m.size {
		return image.NewRGBA(m.size)
	}

	return pixels
}

// Held is the bytes of the pixels m holds.
func (m *Image) Held() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pixels == nil {
		return 0
	}

	return memsize.Image(m.pixels)
}

// ColorModel is that of an image.RGBA.
func (m *Image) ColorModel() color.Model { return color.RGBAModel }

// Bounds is the size of m, which it has without its pixels too.
func (m *Image) Bounds() image.Rectangle { return m.size }

// At is the pixel at x, y. Whoever reads them all asks Of first.
func (m *Image) At(x, y int) color.Color { return m.RGBA().RGBAAt(x, y) }

// Of is img, or its pixels where it is a picture that is drawn again.
func Of(img image.Image) image.Image {
	if m, ok := img.(*Image); ok {
		return m.RGBA()
	}

	return img
}
