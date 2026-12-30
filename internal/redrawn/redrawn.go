// Package redrawn has pictures that can be drawn again, as those of shapes can, so that their pixels need
// not stay in Go once they are on the GPU.
package redrawn

import (
	"image"
	"image/color"
	"sync"
	"weak"

	"github.com/lantervale/ember/internal/memsize"
)

// Image is a picture whose pixels are let go of once they are on the GPU (LetGo), and drawn again for
// whoever asks for them after that: another window's renderer, or a CPU effect. Its size stays known. It
// may be asked from any goroutine.
type Image struct {
	size image.Rectangle
	draw func() (*image.RGBA, error)

	mu     sync.Mutex
	pixels *image.RGBA
	// again are pixels drawn again, for as long as someone else holds them.
	again weak.Pointer[image.RGBA]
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
		return m.pixels
	}
	if pixels := m.again.Value(); pixels != nil {
		return pixels
	}

	pixels, err := m.draw()
	if err != nil || pixels == nil || pixels.Rect != m.size {
		pixels = image.NewRGBA(m.size)
	}
	m.again = weak.Make(pixels)

	return pixels
}

// LetGo has m hold no pixels.
func (m *Image) LetGo() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pixels = nil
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
