package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// AppRegionKind is what AppRegion takes: what a press on an element does to the
// window.
type AppRegionKind = computed.AppRegion

// What a press does to the window: moves it, or nothing, inside an element that moves
// it too.
const (
	AppRegionDrag   = computed.AppRegionDrag
	AppRegionNoDrag = computed.AppRegionNoDrag
)

// AppRegionValue is what AppRegion is given: an AppRegionKind, a keyword of the
// cascade, or a late value.
type AppRegionValue interface {
	AppRegionKind | Keyword | *Late[AppRegionKind]
}

// AppRegion is what a press on an element does to a window that draws its own title
// bar. What the element holds inherits it.
//
//go:noinline
func AppRegion[V AppRegionValue](value V) Declaration {
	return declare[AppRegionKind]("app-region", value)
}

// ScrollbarColor is the colours of an element's scroll bars, its thumb's and its
// track's, which what the element holds inherits.
//
//go:noinline
func ScrollbarColor(thumb, track AnyColor) Declaration {
	colours := values.ScrollbarColour{
		Coloured: true,
		Thumb:    thumb,
		Track:    track,
	}

	return declare[values.ScrollbarColour]("scrollbar-color", colours)
}
