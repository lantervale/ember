package computed

// CornerShapeLonghands are the four corners' longhands, in corner-shape's
// order, by the field each sets.
//
//nolint:gochecknoglobals // the corners' table
var CornerShapeLonghands = map[string]func(c *Computed) *float32{
	"corner-top-left-shape":     func(c *Computed) *float32 { return &c.CornerShapes.TopLeft },
	"corner-top-right-shape":    func(c *Computed) *float32 { return &c.CornerShapes.TopRight },
	"corner-bottom-right-shape": func(c *Computed) *float32 { return &c.CornerShapes.BottomRight },
	"corner-bottom-left-shape":  func(c *Computed) *float32 { return &c.CornerShapes.BottomLeft },
}
