package style

import (
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/internal/values"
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
)

// Px is n pixels.
func Px(n float64) Size { return values.NewSize(computed.Fixed, values.Pixels(n)) }

// Em is n times the element's font size.
func Em(n float64) Size { return values.NewSize(computed.Fixed, values.Ems(n)) }

// Rem is n times the root element's font size.
func Rem(n float64) Size { return values.NewSize(computed.Fixed, values.Rems(n)) }

// Percent is n percent of what contains the element.
func Percent(n float64) Size { return values.NewSize(computed.Fixed, values.Pct(n)) }

// SizeProperty is a property that takes a Size.
type SizeProperty struct {
	name string
}

// Width is the width of an element's content box, or of what its box-sizing
// names.
var Width = SizeProperty{name: "width"} //nolint:gochecknoglobals // a constant of a struct type

// Is gives the property size.
func (p SizeProperty) Is(size Size) Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:      p.name,
		Specified: size,
		Read:      true,
	})
}

// Px gives the property n pixels.
func (p SizeProperty) Px(n float64) Declaration { return p.Is(Px(n)) }

// As gives the property a keyword of the cascade, Inherit or another.
func (p SizeProperty) As(keyword Keyword) Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:       p.name,
		Keyword:    keyword,
		MayInherit: keyword == Inherit,
	})
}
