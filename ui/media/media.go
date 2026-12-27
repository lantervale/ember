package media

import "github.com/lantervale/ember/internal/conditions"

// Media is the medium a Document is shown on: the viewport's size and density,
// what the user prefers and points with, and the initial font.
type Media = conditions.Media

// FontUnits are what the units that read a font stand for in one, in points.
type FontUnits = conditions.FontUnits

// TitleBarArea is the part of a window's title bar a Document drawn under it
// has for its own. Its zero value is none.
type TitleBarArea = conditions.TitleBarArea

// SafeArea is how far a phone's notch, round corners and home bar reach over a
// Document from each of its edges.
type SafeArea = conditions.SafeArea

// ScrollState is how a container is scrolled, stuck and snapped, as the last
// layout or scroll left it.
type ScrollState = conditions.ScrollState

// Sides are the physical sides of a box, a bit each.
type Sides = conditions.Sides

const (
	SideTop    = conditions.SideTop
	SideRight  = conditions.SideRight
	SideBottom = conditions.SideBottom
	SideLeft   = conditions.SideLeft
)

// SnapAxes are the axes a snap area is snapped to.
type SnapAxes = conditions.SnapAxes

const (
	SnappedX = conditions.SnappedX
	SnappedY = conditions.SnappedY
)
