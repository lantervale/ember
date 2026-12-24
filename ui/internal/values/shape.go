package values

import "github.com/lantervale/ember/ui/internal/computed"

// Shape is a basic shape in a reference box as declared, as
// computed.ClipPath holds it once resolved: its lengths are the element's
// to work out, the rest as read.
type Shape struct {
	Shape computed.ShapeKind
	Box   computed.ShapeBox
	// Inset and Round are inset()'s sides and corners, and those of
	// xywh() and rect(), which are read as the inset that leaves them.
	Inset [4]Size
	Round [4][2]Size
	// Radius and At are circle()'s and ellipse()'s; At is the centre,
	// written when AtSet.
	Radius [2]Radius
	At     [2]Size
	AtSet  bool
	// Points are polygon()'s, rounded by PolygonRound.
	Points       [][2]Size
	PolygonRound Size
	// Path is path()'s data, Ref the address of a url().
	Path    string
	Ref     string
	EvenOdd bool
	// Start and Commands are shape()'s.
	Start    [2]Size
	Commands []Command
}

// Radius is one radius of a circle() or an ellipse() as declared.
type Radius struct {
	Side   computed.RadiusSide
	Length Size
}

// Command is one command of shape() as declared, as
// computed.ShapeCommand holds it once resolved.
type Command struct {
	Op       computed.ShapeOp
	By       bool
	To       [2]Size
	Control  [2]Control
	Controls uint8
	Radius   [2]Size
	Rotate   Dim
	Cw       bool
	Large    bool
}

// Control is a control point of a curve as declared.
type Control struct {
	At   [2]Size
	From computed.ControlAnchor
}

// BorderShape is border-shape as declared: none, or an outer shape and an
// inner one, each with its box.
type BorderShape struct {
	Outer    Shape
	Inner    Shape
	HasInner bool
	None     bool
}

// ViewBox is object-view-box as declared: none, or inset(), rect() or
// xywh(), its four values, auto among rect()'s.
type ViewBox struct {
	Kind   computed.ViewBoxKind
	Values [4]Size
	Auto   [4]bool
}

// ClipRect is clip as declared: auto, or rect()'s four edges, each a
// length or auto.
type ClipRect struct {
	Set   bool
	Edges [4]Size
	Auto  [4]bool
}

// OffsetPath is offset-path as declared: a ray and its box, or a basic
// shape in its box, as computed.OffsetPath holds them once resolved.
type OffsetPath struct {
	Shape Shape
	Ray   Ray
	IsRay bool
}

// Ray is ray() as declared: its angle, size, contain and start.
type Ray struct {
	Deg     Dim
	Size    computed.RaySize
	Contain bool
	At      [2]Size
	AtSet   bool
}

// OffsetPlace is offset-position or offset-anchor as declared: auto,
// normal, or a position.
type OffsetPlace struct {
	Kind computed.PlaceKind
	At   [2]Size
}

// OffsetRotation is offset-rotate as declared: auto or reverse, an angle,
// or both.
type OffsetRotation struct {
	Auto    bool
	Reverse bool
	Deg     Dim
}
