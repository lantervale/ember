package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// Size is what a property such as Width takes: a length, a percentage of what
// contains the element, or a size its content or its container gives.
type Size = values.Size

// The sizes the content or the container gives.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	// Auto leaves the size to the layout.
	Auto = Size{}
	// MinContent is the narrowest the content fits in without overflowing.
	MinContent = values.NewSize(computed.MinContent, Dim{})
	// MaxContent is what the content takes without wrapping.
	MaxContent = values.NewSize(computed.MaxContent, Dim{})
	// FitContent is MaxContent, held to the room there is.
	FitContent = values.NewSize(computed.FitContent, Dim{})
	// Stretch fills the room there is, margins aside.
	Stretch = values.NewSize(computed.Stretch, Dim{})
	// NoLimit is no maximum: MaxWidth and MaxHeight alone take it.
	NoLimit = values.NewSize(computed.None, Dim{})
)

// Px is n pixels.
//
//go:noinline
func Px(n float64) Size { return values.NewSize(computed.Fixed, values.Pixels(n)) }

// Em is n times the element's font size.
//
//go:noinline
func Em(n float64) Size { return values.NewSize(computed.Fixed, values.Ems(n)) }

// Rem is n times the root element's font size.
//
//go:noinline
func Rem(n float64) Size { return values.NewSize(computed.Fixed, values.Rems(n)) }

// Percent is n percent of what contains the element.
//
//go:noinline
func Percent(n float64) Size { return values.NewSize(computed.Fixed, values.Pct(n)) }

// SizeValue is what a property that takes a Size is given: the Size, a keyword of
// the cascade, or a late value, a Size only an element can settle. It holds a call
// to these and is no type of a variable: to keep a value for later, keep the
// Declaration it gives.
type SizeValue interface {
	Size | Keyword | *Late[Size]
}

// Width is the width of an element's content box, or of the box its box-sizing
// names.
//
//go:noinline
func Width[V SizeValue](value V) Declaration {
	return declare[Size]("width", value)
}

// Height is Width down the page.
//
//go:noinline
func Height[V SizeValue](value V) Declaration {
	return declare[Size]("height", value)
}

// MinWidth is the width an element is never narrower than, whatever its Width.
//
//go:noinline
func MinWidth[V SizeValue](value V) Declaration {
	return declare[Size]("min-width", value)
}

// MinHeight is MinWidth down the page.
//
//go:noinline
func MinHeight[V SizeValue](value V) Declaration {
	return declare[Size]("min-height", value)
}

// MaxWidth is the width an element is never wider than, MinWidth aside; NoLimit
// unless given.
//
//go:noinline
func MaxWidth[V SizeValue](value V) Declaration {
	return declare[Size]("max-width", value)
}

// MaxHeight is MaxWidth down the page.
//
//go:noinline
func MaxHeight[V SizeValue](value V) Declaration {
	return declare[Size]("max-height", value)
}
