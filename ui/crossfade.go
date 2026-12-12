package ui

import (
	"fmt"
	"image"
	"math"

	xdraw "golang.org/x/image/draw"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/style"
)

// crossFade is the picture of a cross-fade() named by its address:
// each of its pictures at its share, every one sized as the cross-fade
// is (the average of their sizes weighted by their shares), their
// colours summed premultiplied, as CSS composes them; a colour is a
// solid picture. It is nil while a picture is on its way. A gradient
// in it is left out, with a warning: the CPU draws none.
func (d *Document) crossFade(url string, fades []style.Fade) *twod.Texture {
	shares := style.Shares(fades)
	pictures := make([]image.Image, len(fades))
	var sum geom.Vec2
	weight := float32(0)
	for i, f := range fades {
		switch {
		case f.Colored:
			continue
		case f.Gradient != nil:
			d.warn(fmt.Errorf("ui: %s: a gradient in a cross-fade() is drawn in a background alone", url))
			continue
		}
		img := d.pictureImage(f.Source)
		if img == nil {
			return nil
		}
		pictures[i] = img
		size := img.Bounds().Size()
		sum = sum.Add(geom.V2(float32(size.X), float32(size.Y)).Scale(shares[i]))
		weight += shares[i]
	}

	w, h := defaultPictureWidth, defaultPictureHeight
	if weight > 0 {
		w = max(int(math.Round(float64(sum.X/weight))), 1)
		h = max(int(math.Round(float64(sum.Y/weight))), 1)
	}
	out := compose(fades, shares, pictures, w, h)

	return twod.NewTexture(out, twod.Encoded())
}

// defaultPictureWidth and defaultPictureHeight size a cross-fade() of
// colours alone, which has no size of its own, as CSS sizes a picture
// that asks for none.
const defaultPictureWidth, defaultPictureHeight = 300, 150

// compose sums the pictures, each scaled to w by h and at its share, and
// the colours at theirs, premultiplied, into one picture.
func compose(fades []style.Fade, shares []float32, pictures []image.Image, w, h int) *image.RGBA {
	acc := make([]float32, w*h*4)
	for i, f := range fades {
		share := shares[i]
		if share <= 0 {
			continue
		}
		switch {
		case f.Colored:
			addColour(acc, f.Color, share)
		case pictures[i] != nil:
			addPicture(acc, pictures[i], w, h, share)
		}
	}

	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, v := range acc {
		out.Pix[i] = uint8(min(v+0.5, 255))
	}
	return out
}

// addColour adds c at share to every pixel of acc, premultiplied, in
// encoded sRGB.
func addColour(acc []float32, c color.Color, share float32) {
	encoded := c.SRGB()
	alpha := c.A * share
	r := encoded[0] * alpha * 255
	g := encoded[1] * alpha * 255
	b := encoded[2] * alpha * 255
	a := alpha * 255
	for i := 0; i+3 < len(acc); i += 4 {
		acc[i] += r
		acc[i+1] += g
		acc[i+2] += b
		acc[i+3] += a
	}
}

// addPicture adds img, scaled to w by h, at share to acc.
func addPicture(acc []float32, img image.Image, w, h int, share float32) {
	scaled := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.ApproxBiLinear.Scale(scaled, scaled.Bounds(), img, img.Bounds(), xdraw.Src, nil)
	for i, v := range scaled.Pix {
		acc[i] += share * float32(v)
	}
}

// pictureImage is the pixels of the picture url names: a texture's, or
// a picture of shapes drawn now at its natural size; nil while it is on
// its way or when there is none.
func (d *Document) pictureImage(url string) image.Image {
	tex := d.image(url)
	if v, ok := d.vectors[url]; ok {
		size := v.Intrinsic().Natural(geom.V2(defaultPictureWidth, defaultPictureHeight))
		at := vectorFit(max(int(size.X), 1), max(int(size.Y), 1), 1)
		img, err := v.rasterise(at)
		if err != nil {
			d.warn(fmt.Errorf("ui: %s: %w", url, err))
			return nil
		}
		return img
	}
	if tex == nil {
		return nil
	}
	return tex.Image
}
