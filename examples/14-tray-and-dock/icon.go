package main

import (
	"image"
	"image/color"
)

// anvil is the tray's icon, 36×36 pixels drawn by their alpha alone: a
// template, which macOS shows in the bar's own colour.
func anvil() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 36, 36))
	ink := color.NRGBA{A: 255}

	fill := func(x0, y0, x1, y1 int) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				img.SetNRGBA(x, y, ink)
			}
		}
	}

	fill(2, 8, 34, 16)
	fill(12, 16, 24, 24)
	fill(6, 24, 30, 30)

	return img
}
