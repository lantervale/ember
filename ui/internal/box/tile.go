package box

// TilePlace is how far under the window a tile of a large picture starts and how far over it one ends, less
// than 0 where it does not, and how high a row of tiles is, in points.
type TilePlace struct {
	Under, Over, Row float32
}
