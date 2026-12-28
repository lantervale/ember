package computed

// RaySize is how far a ray() reaches from where it starts.
type RaySize uint8

const (
	// RayClosestSide is the default: as far as the box's closest side.
	RayClosestSide RaySize = iota
	RayClosestCorner
	RayFarthestSide
	RayFarthestCorner
	RaySides
)

// Ray is ray(): a line at Deg degrees clockwise from up, as long as
// Size says, shortened to keep the box inside when Contain, starting
// at At when AtSet.
type Ray struct {
	Deg     float32
	Size    RaySize
	Contain bool
	At      [2]Length
	AtSet   bool
}

// OffsetPath is offset-path: a ray when IsRay, else a basic shape, a
// box or a path() as clip-path holds them, none when Shape is. Its box
// is Shape.Box for a ray too.
type OffsetPath struct {
	Shape ClipPath
	Ray   Ray
	IsRay bool
}

// None reports whether p is none.
func (p *OffsetPath) None() bool { return !p.IsRay && p.Shape.None() }

// Equal reports whether p and o are the same offset-path.
func (p *OffsetPath) Equal(o *OffsetPath) bool {
	return p.IsRay == o.IsRay && p.Ray == o.Ray && p.Shape.Equal(&o.Shape)
}

// PlaceKind is what an offset-position or an offset-anchor names.
type PlaceKind uint8

const (
	PlaceAuto PlaceKind = iota
	PlaceNormal
	// PlaceAt is a position, At from the box's top-left.
	PlaceAt
)

// OffsetPlace is offset-position or offset-anchor.
type OffsetPlace struct {
	Kind PlaceKind
	At   [2]Length
}

// OffsetRotation is offset-rotate: Deg degrees, added to the path's
// direction when Auto (reverse being auto 180deg more).
type OffsetRotation struct {
	Auto bool
	Deg  float32
}
