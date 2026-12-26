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
//
//go:noinline
func Picture(address string) Image {
	return Image{Kind: values.ImageAddress, Address: address}
}

// Layers are the pictures of a layered property, the first on top, a copy
// the caller's own slice leaves alone; none of them is NoImage alone.
//
//go:noinline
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
//
//go:noinline
func BackgroundImage[V ImagesValue](value V) Declaration {
	return declareLayers("background-image", value)
}

// MaskImage is the pictures whose alpha masks an element.
//
//go:noinline
func MaskImage[V ImagesValue](value V) Declaration {
	return declareLayers("mask-image", value)
}

// BorderImageSource is the picture cut in nine for an element's border.
//
//go:noinline
func BorderImageSource[V ImageValue](value V) Declaration {
	return declare[Image]("border-image-source", value)
}

// MaskBorderSource is the picture cut in nine that masks an element's
// border.
//
//go:noinline
func MaskBorderSource[V ImageValue](value V) Declaration {
	return declare[Image]("mask-border-source", value)
}

// ListStyleImage is the picture a list item's marker shows.
//
//go:noinline
func ListStyleImage[V ImageValue](value V) Declaration {
	return declare[Image]("list-style-image", value)
}

// ImageRenderingKind is what ImageRendering takes: how a picture drawn at another
// size than its own is scaled.
type ImageRenderingKind = computed.ImageRendering

// The ways to scale a picture.
const (
	// ImageRenderingAuto smooths a scaled picture.
	ImageRenderingAuto = computed.RenderAuto
	// ImageRenderingPixelated scales it by its nearest pixels, each a square of
	// one colour: the look of pixel art.
	ImageRenderingPixelated = computed.RenderPixelated
)

// ImageRenderingValue is what ImageRendering is given: an ImageRenderingKind, a
// keyword of the cascade, or a late value.
type ImageRenderingValue interface {
	ImageRenderingKind | Keyword | *Late[ImageRenderingKind]
}

// ImageRendering is how the pictures of an element are scaled, its own and those
// of its background and border, which what it holds inherits.
//
//go:noinline
func ImageRendering[V ImageRenderingValue](value V) Declaration {
	return declare[ImageRenderingKind]("image-rendering", value)
}

// declareLayers is a layered property's declaration: one picture is its
// one layer, and no layer at all is the one layer of no picture, as none
// is written.
//
//go:noinline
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
