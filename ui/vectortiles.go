package ui

import (
	"image"
	"maps"
	"math"
	"slices"

	"github.com/lantervale/ember/internal/redrawn"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
)

// A picture of shapes larger than the window is shown in tiles, as Chrome's. Each has its own clip, and is
// drawn as it goes to the GPU, which is when its clip is in the window: a page painted a screen ahead has
// the places of all its tiles, and the pixels of those that were seen.

// partDrawer is a picture of shapes that can be drawn in part, as ui/svg's can: part, in the pixels of
// the picture drawn w×h pixels large.
// Its pixels are in a redrawn.Room, for the next part to have.
type partDrawer interface {
	RasterisePart(w, h int, scale float64, part image.Rectangle) (*image.RGBA, error)
}

// vectorTile is a part of a vector picture, and the paint it was last asked for in. A fetched picture's
// has no texture while it is drawn off the frame.
type vectorTile struct {
	tex  *twod.Texture
	used uint64
	// at is where it stood in the last paint that went past the window.
	at box.TilePlace
}

// TileSize is the size to ask for tiles of, for the picture shown w×h pixels large on a screen of scale
// pixels a point (ui/paint): that, or while the size changes every frame the nearest there are tiles
// of, to stretch. ok is false for a picture that is drawn whole alone.
func (v *vector) TileSize(w, h int, scale float32) (int, int, float32, bool) {
	if _, can := v.pic.(partDrawer); !can || v.failed {
		return 0, 0, 0, false
	}

	size := drawnAt{w: w, h: h, scale: scale}
	settled := v.settled(size)
	nearest, exact := v.nearestTiled(size)
	if !exact && !settled && nearest != (drawnAt{}) {
		v.d.unsettled = true
		size = nearest
	}

	return size.w, size.h, size.scale, true
}

// nearestTiled is the size closest to at that there are tiles of, and whether it is at itself; none where
// there are no tiles.
func (v *vector) nearestTiled(at drawnAt) (drawnAt, bool) {
	var best drawnAt
	far := math.Inf(1)
	for tile := range v.tiles {
		size := drawnAt{w: tile.w, h: tile.h, scale: tile.scale}
		if size == at {
			return at, true
		}
		if d := at.from(size); d < far {
			best, far = size, d
		}
	}

	return best, false
}

// Tile is part of the picture drawn w×h pixels large, a size of TileSize's. Its pixels are
// drawn once it is in view. A fetched picture's first ones are drawn off the frame, as it was read, and nil
// until they are; those after them as any other's, or a page that scrolls fast would show holes.
func (v *vector) Tile(w, h int, scale float32, part image.Rectangle) *twod.Texture {
	at := drawnAt{w: w, h: h, scale: scale, part: part}
	if tile, ok := v.tiles[at]; ok {
		tile.used = v.d.painted
		return tile.tex
	}
	if v.async && len(v.tiles) == 0 && len(v.rasters) == 0 {
		if !v.drawing[at] {
			v.drawOffTheFrame(at)
		}
		return nil
	}

	// the format's drawing of a part does not fail: an error here would be told to no one
	pixels := redrawn.Later(part.Size(), func() (*image.RGBA, error) { return v.rasterise(at) })

	return v.keepTile(at, pixels)
}

// Soon has part of the picture drawn off the frame, at a size of TileSize's: a tile beside those in view,
// which a scroll may show next. It is kept as they are.
func (v *vector) Soon(w, h int, scale float32, part image.Rectangle) {
	tex := v.Tile(w, h, scale, part)
	if tex == nil {
		return // it is on its way already
	}
	if pixels, ok := tex.Image.(*redrawn.Image); ok {
		v.d.drawSoon(pixels)
	}
}

// Stands notes where the tile of part stands in the page that is being painted.
func (v *vector) Stands(w, h int, scale float32, part image.Rectangle, at box.TilePlace) {
	tile, ok := v.tiles[drawnAt{w: w, h: h, scale: scale, part: part}]
	if ok {
		tile.at = at
	}
}

// drawNextTiles has the row of tiles over the window and the one under it drawn off the frame, where the page was
// painted a screen ahead and may have scrolled since.
func (d *Document) drawNextTiles() {
	if !d.replay.chunk.built {
		return
	}

	down := d.snappedScroll().Y - d.replay.chunk.at.Y
	for _, v := range d.tiled {
		for _, tile := range v.tiles {
			under, over := tile.at.Under-down, tile.at.Over+down
			next := under >= 0 && under < tile.at.Row || over >= 0 && over < tile.at.Row
			if !next || tile.tex == nil {
				continue
			}
			if pixels, ok := tile.tex.Image.(*redrawn.Image); ok {
				d.drawSoon(pixels)
			}
		}
	}
}

// drawSoon has pixels drawn beside the frame, in one of the fetches' slots.
func (d *Document) drawSoon(pixels *redrawn.Image) {
	if !pixels.Ask() {
		return
	}
	f := &d.fetching
	f.open()
	f.Add(1)
	go func() {
		defer f.Done()
		f.slots <- struct{}{}
		defer func() { <-f.slots }()
		pixels.Prepare()
	}()
}

func (v *vector) keepTile(at drawnAt, pixels *redrawn.Image) *twod.Texture {
	pixels.InRoom = true
	tex := twod.NewTexture(pixels, twod.Encoded())
	if len(v.tiles) == 0 {
		v.tiles = map[drawnAt]*vectorTile{}
		v.d.tiled = append(v.d.tiled, v)
	}
	v.tiles[at] = &vectorTile{tex: tex, used: v.d.painted}

	return tex
}

// dropTiles drops the tiles that the paint just done did not ask for, of the pictures it showed: a page
// that scrolls on leaves them behind, and a picture that got small has none.
func (d *Document) dropTiles() {
	d.tiled = slices.DeleteFunc(d.tiled, func(v *vector) bool {
		maps.DeleteFunc(v.tiles, func(_ drawnAt, tile *vectorTile) bool {
			left := v.shown == d.painted && tile.used < d.painted
			if pixels, ok := tile.tex.Image.(*redrawn.Image); ok && left {
				pixels.LeaveGPU()
			}

			return left
		})

		return len(v.tiles) == 0
	})
}
