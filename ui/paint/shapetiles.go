package paint

import (
	"image"
	"math"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
)

// maxShapeTiles is how many tiles a picture of shapes is shown in at most: one that would take more, far
// larger than what can be painted, is drawn whole, small, and stretched.
const maxShapeTiles = 1024

// maxShapeSide is the longest side, in pixels, of a picture shown in tiles: a float32 has a place for each
// of its pixels.
const maxShapeSide = 1 << 22

// large reports whether a picture of shapes over at is shown in tiles: it is larger than the window, on
// one side at least, and drawn square.
func (p *painter) large(at geom.Rect) bool {
	return p.hosted && (at.W > p.window.W || at.H > p.window.H) && p.slant() == 0
}

// backgroundInTiles draws v, a background's one picture over at, in tiles cut to view. It reports false for
// one that is drawn whole, having drawn nothing.
func (p *painter) backgroundInTiles(v Vector, at, view geom.Rect, radius radii, tint color.Color) bool {
	if !p.large(at) {
		return false
	}
	p.clipTo(view, radius, insideAll(corners(at), view, radius))
	defer p.s.PopClip()

	return p.shapesInTiles(v, at, view, tint)
}

// shapesInTiles draws v over at, of which within alone may show, in tiles: each in its own clip, so that
// the pixels of one outside the window are never drawn. It reports false for a picture that has no tiles,
// having drawn nothing.
func (p *painter) shapesInTiles(v Vector, at, within geom.Rect, tint color.Color) bool {
	scale := p.scale
	if scale <= 0 {
		scale = 1
	}
	w, h := pixels(geom.V2(at.W, at.H), scale)
	if max(w, h) > maxShapeSide {
		return false
	}
	w, h, scale, ok := v.TileSize(w, h, scale)
	if !ok {
		return false
	}

	shown := intersect(at, within)
	if view, bounded := p.view(p.clip); bounded {
		shown = intersect(shown, view)
	}
	perX, perY := at.W/float32(w), at.H/float32(h)
	onPage := func(part image.Rectangle) geom.Rect {
		x0, y0 := at.X+float32(part.Min.X)*perX, at.Y+float32(part.Min.Y)*perY
		x1, y1 := at.X+float32(part.Max.X)*perX, at.Y+float32(part.Max.Y)*perY

		return geom.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
	}
	inPixels := image.Rect(
		int(math.Floor(float64((shown.X-at.X)/perX))),
		int(math.Floor(float64((shown.Y-at.Y)/perY))),
		int(math.Ceil(float64((shown.X+shown.W-at.X)/perX))),
		int(math.Ceil(float64((shown.Y+shown.H-at.Y)/perY))),
	)
	tiles := tilesOf(image.Pt(w, h), inPixels, tileFor(p.window, scale))
	if len(tiles) > maxShapeTiles {
		return false
	}

	all := image.Rect(0, 0, w, h)
	for _, tile := range tiles {
		// a pixel more on each side, for a tile that is stretched or stands between two pixels
		part := tile.Inset(-1).Intersect(all)
		tex := v.Tile(w, h, scale, part)
		if tex == nil {
			continue
		}
		p.s.PushClip(onPage(tile))
		p.s.SmoothImage(onPage(part), tex, whole, tint)
		p.s.PopClip()
	}

	return true
}

// tileFor is the size of a tile for a window, as Chrome's: as wide as it and a quarter as high, in steps,
// so that a window being resized keeps its tiles for a while.
func tileFor(window geom.Rect, scale float32) image.Point {
	const wide, high, quarter = 256, 128, 4
	upTo := func(length float32, step int) int {
		return (int(length)/step + 1) * step
	}

	return image.Pt(upTo(window.W*scale, wide), upTo(window.H*scale/quarter, high))
}

// tilesOf are the tiles of a picture of size that have a pixel of shown, in rows. It stops once there are
// too many.
func tilesOf(size image.Point, shown image.Rectangle, tile image.Point) []image.Rectangle {
	all := image.Rectangle{Max: size}
	shown = shown.Intersect(all)
	if shown.Empty() {
		return nil
	}

	var tiles []image.Rectangle
	for y := shown.Min.Y / tile.Y * tile.Y; y < shown.Max.Y; y += tile.Y {
		for x := shown.Min.X / tile.X * tile.X; x < shown.Max.X; x += tile.X {
			at := image.Rect(x, y, x+tile.X, y+tile.Y)
			tiles = append(tiles, at.Intersect(all))
			if len(tiles) > maxShapeTiles {
				return tiles
			}
		}
	}

	return tiles
}
