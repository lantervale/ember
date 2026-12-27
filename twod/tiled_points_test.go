package twod //nolint:testpackage // white-box: shares twod's test helpers, reaches unexported state

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
)

func TestRectOfIsWhereTheSpriteOfATileObjectIsDrawn(t *testing.T) {
	for _, alignment := range []string{"", "bottomleft", "bottom", "center", "topright"} {
		m, err := LoadTiled(wholeFS(t, alignment), "one.tmj", PixelScale(2))
		require.NoError(t, err)
		crate, _ := m.Object(12)
		crate.Tile.Tileset.offset = geom.V2(1, 2)

		sprite := m.Sprite(crate)
		corner := sprite.Position().Sub(sprite.Pivot().Mul(sprite.Size()))
		want := geom.Rect{
			X: corner.X,
			Y: corner.Y,
			W: sprite.Size().X,
			H: sprite.Size().Y,
		}

		assert.Equal(t, want, m.RectOf(crate), "%q", alignment)
	}
}

func TestRectOfScalesAnObjectAndLeavesItsRectInPixels(t *testing.T) {
	m, err := LoadTiled(wholeFS(t, ""), "one.tmj", PixelScale(2))
	require.NoError(t, err)
	door, _ := m.Object(15)

	assert.Equal(t, geom.Rect{X: 3, Y: -2, W: 16, H: 16}, door.Rect)
	assert.Equal(t, geom.Rect{X: 6, Y: -4, W: 32, H: 32}, m.RectOf(door))

	start := TiledObject{Shape: TiledPoint, Rect: geom.Rect{X: 80, Y: 96}}
	assert.Equal(t, geom.V2(160, 192), m.RectOf(start).Center())
}

func TestBoundsIsTheLevelInPoints(t *testing.T) {
	for _, c := range []struct {
		name string
		opts []TileMapOption
		want geom.Rect
	}{
		{"a point a pixel", nil, geom.Rect{W: 48, H: 32}},
		{"scaled", []TileMapOption{PixelScale(2)}, geom.Rect{W: 96, H: 64}},
		{"cells not square", []TileMapOption{CellSize(32, 20)}, geom.Rect{W: 96, H: 40}},
	} {
		m, err := LoadTiled(wholeFS(t, ""), "one.tmj", c.opts...)
		require.NoError(t, err)

		assert.Equal(t, c.want, m.Bounds(), c.name)
	}
}

func TestBoundsOfAnIsometricLevelHoldsItsDiamond(t *testing.T) {
	const diamond = `{"orientation": "isometric", "width": 3, "height": 2, "tilewidth": 32, "tileheight": 16,
 "tilesets": [{"firstgid": 1, "image": "tiles.png", "tilewidth": 32, "tileheight": 16}],
 "layers": [{"type": "tilelayer", "name": "floor", "width": 3, "height": 2, "data": [1, 1, 1, 1, 1, 1]}]}`
	m, err := LoadTiled(fstest.MapFS{
		"one.tmj":   {Data: []byte(diamond)},
		"tiles.png": {Data: pngOf(t, 32, 16)},
	}, "one.tmj")
	require.NoError(t, err)

	bounds := m.Bounds()

	assert.Equal(t, geom.Rect{X: -32, W: 80, H: 40}, bounds)
	floor, _ := m.TileLayer("floor")
	half := geom.V2(16, 8)
	for y := range m.Rows() {
		for x := range m.Columns() {
			centre := floor.Center(x, y)
			assert.True(t, bounds.X <= centre.X-half.X && centre.X+half.X <= bounds.X+bounds.W, "cell %d, %d", x, y)
			assert.True(t, bounds.Y <= centre.Y-half.Y && centre.Y+half.Y <= bounds.Y+bounds.H, "cell %d, %d", x, y)
		}
	}
}
