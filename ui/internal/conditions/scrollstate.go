package conditions

// Sides are the physical sides of a box, a bit each.
type Sides uint8

const (
	SideTop Sides = 1 << iota
	SideRight
	SideBottom
	SideLeft
)

// SnapAxes are the axes a snap area is snapped to.
type SnapAxes uint8

const (
	SnappedX SnapAxes = 1 << iota
	SnappedY
)

// ScrollState is what a scroll-state() query asks of a container, as the
// last layout or scroll left it: the sides it is stuck to as a sticky
// box; those toward which it can scroll, and those its last relative
// scroll went toward on each axis, as a scroll container; the axes its
// snap container is snapped to it on, as a snap area.
type ScrollState struct {
	Stuck, Scrollable, Scrolled Sides
	Snapped                     SnapAxes
}
