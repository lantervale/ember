package paint

import (
	"image"
	"math"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/twod"
)

// tiled is a Vector that is shown in tiles where it is larger than the window.
type tiled interface {
	// TileSize is the size to show it at in tiles, for w×h device pixels: that, or another to stretch
	// while the size is changing. ok is false where it is to be drawn whole.
	TileSize(w, h int, scale float32) (tw, th int, ts float32, ok bool)
	// Tile is part of it drawn at a size of TileSize's, nil while there is none yet. Its pixels are drawn
	// only once it is in the window.
	Tile(w, h int, scale float32, part image.Rectangle) *twod.Texture
	// Soon has such a part drawn beside the frame, for a scroll that may show it next.
	Soon(w, h int, scale float32, part image.Rectangle)
	// Stands says where such a part that was drawn stands, in a paint that goes past the window: what a
	// scroll shows next is then known without another paint.
	Stands(w, h int, scale float32, part image.Rectangle, at Standing)
}

// Standing is how far under the window a tile starts and how far over it one ends, less than 0 where it does
// not, and how high a row of tiles is, in points.
type Standing struct {
	Under, Over, Row float32
}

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
	shapes, has := v.(tiled)
	if !has || max(w, h) > maxShapeSide {
		return false
	}
	w, h, scale, ok := shapes.TileSize(w, h, scale)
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
	size, step := image.Pt(w, h), tileFor(p.window, scale)
	tiles := tilesOf(size, inPixels, step)
	if len(tiles) > maxShapeTiles {
		return false
	}

	// a pixel more on each side, for a tile that is stretched or stands between two pixels
	partOf := func(tile image.Rectangle) image.Rectangle {
		return tile.Inset(-1).Intersect(image.Rectangle{Max: size})
	}
	for _, tile := range tiles {
		part := partOf(tile)
		tex := shapes.Tile(w, h, scale, part)
		if tex == nil {
			continue
		}
		if p.ahead != (geom.Vec2{}) {
			shapes.Stands(w, h, scale, part, p.tileStands(onPage(tile), float32(step.Y)*perY))
		}
		p.s.PushClip(onPage(tile))
		p.s.SmoothImage(onPage(part), tex, whole, tint)
		p.s.PopClip()
	}
	if p.ahead != (geom.Vec2{}) {
		return true
	}
	for _, tile := range besides(size, tiles, step) {
		shapes.Soon(w, h, scale, partOf(tile))
	}

	return true
}

func (p *painter) tileStands(tile geom.Rect, row float32) Standing {
	return Standing{
		Under: tile.Y - (p.window.Y + p.window.H),
		Over:  p.window.Y - (tile.Y + tile.H),
		Row:   row,
	}
}

// besides are the rows of tiles over and under those of tiles, as wide as they are, in a picture of size.
func besides(size image.Point, tiles []image.Rectangle, step image.Point) []image.Rectangle {
	if len(tiles) == 0 {
		return nil
	}

	first, last := tiles[0], tiles[len(tiles)-1]
	over := image.Rect(first.Min.X, first.Min.Y-step.Y, last.Max.X, first.Min.Y)
	under := image.Rect(first.Min.X, last.Max.Y, last.Max.X, last.Max.Y+step.Y)

	return append(tilesOf(size, over, step), tilesOf(size, under, step)...)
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
