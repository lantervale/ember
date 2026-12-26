package style

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// Image is a picture a property shows: none, or one by its address, as the
// engine keeps it (decision 0299). It is made by name: Picture, NoImage.
type Image = values.Image

// NoImage is no picture, the image properties' initial value.
//
//nolint:gochecknoglobals // a constant of a struct type
var NoImage = Image{}

// Picture is a picture by its address, as a url() names one: as written,
// joined to the sheet's address where the sheet has one, else as the
// Document names its pictures.
func Picture(address string) Image {
	return Image{Kind: values.ImageAddress, Address: address}
}

// Layers are the pictures of a layered property, the first on top, a copy
// the caller's own slice leaves alone; none of them is NoImage alone.
func Layers(pictures ...Image) []Image {
	return slices.Clone(pictures)
}

// ImageValue is what a property that shows one picture is given: the
// picture, a keyword of the cascade, or a late value, a picture only an
// element can settle. It holds a call to these and is no type of a
// variable: to keep a value for later, keep the Declaration it gives.
type ImageValue interface {
	Image | Keyword | *Late[Image]
}

// ImagesValue is what a layered property is given: one picture, its
// layers (Layers), a keyword of the cascade, or a late value, layers only
// an element can settle.
type ImagesValue interface {
	Image | []Image | Keyword | *Late[[]Image]
}

// BackgroundImage is the pictures drawn behind an element's content, the
// first on top.
func BackgroundImage[V ImagesValue](value V) Declaration {
	return declareLayers("background-image", value)
}

// MaskImage is the pictures whose alpha masks an element.
func MaskImage[V ImagesValue](value V) Declaration {
	return declareLayers("mask-image", value)
}

// BorderImageSource is the picture cut in nine for an element's border.
func BorderImageSource[V ImageValue](value V) Declaration {
	return declare[Image]("border-image-source", value)
}

// Slice is where a border's picture is cut in nine, as SliceAt makes it. Fill has its
// middle drawn too, under what the element holds.
type Slice = values.ImageSlice

// SliceAt cuts a picture that far in from each of its edges, in its own pixels.
func SliceAt(top, right, bottom, left float64) Slice {
	return Slice{
		Sides: computed.Sides[computed.ImageSlice]{
			Top:    computed.ImageSlice{V: float32(top)},
			Right:  computed.ImageSlice{V: float32(right)},
			Bottom: computed.ImageSlice{V: float32(bottom)},
			Left:   computed.ImageSlice{V: float32(left)},
		},
	}
}

// SliceValue is what BorderImageSlice is given: a Slice, a keyword of the cascade, or
// a late value.
type SliceValue interface {
	Slice | Keyword | *Late[Slice]
}

// BorderImageSlice is where the picture of BorderImageSource is cut: its corners keep
// their shape, and its edges and middle stretch.
func BorderImageSlice[V SliceValue](value V) Declaration {
	return declare[Slice]("border-image-slice", value)
}

// MaskBorderSource is the picture cut in nine that masks an element's
// border.
func MaskBorderSource[V ImageValue](value V) Declaration {
	return declare[Image]("mask-border-source", value)
}

// ListStyleImage is the picture a list item's marker shows.
func ListStyleImage[V ImageValue](value V) Declaration {
	return declare[Image]("list-style-image", value)
}

// declareLayers is a layered property's declaration: one picture is its
// one layer, and no layer at all is the one layer of no picture, as none
// is written.
func declareLayers[V ImagesValue](name string, value V) Declaration {
	switch v := any(value).(type) {
	case Image:
		return declare[[]Image](name, []Image{v})
	case []Image:
		if len(v) == 0 {
			return declare[[]Image](name, []Image{NoImage})
		}
	}

	return declare[[]Image](name, value)
}
