package cascade

import (
	"github.com/lantervale/ember/internal/computed"

	"github.com/lantervale/ember/internal/values"
)

// sourceImage is the engine's half of a longhand of one image kept as an
// address, a gradient and its text, border-image-source's and
// mask-border-source's: the image read, in the element's scheme where
// schemed says, worked out by resolve and stored by store, inherited by
// inherit, flipping halfway.
type sourceImage struct {
	schemed bool
	resolve func(x *ctx, s values.Image) computed.Image
	store   func(c *computed.Computed, img computed.Image)
	inherit func(dst, src *computed.Computed)
}

// engine is d as the table holds it: the image worked out, its text written by
// text, the language's.
func (d sourceImage) engine(text imageText) engineProp {
	each := func(x *ctx, s values.Image) computed.Image {
		if d.schemed {
			s = x.schemed(s)
		}
		img := d.resolve(x, s)
		img.Text = text(x, s)

		return img
	}

	return describedFlagged[values.Image, computed.Image]{
		resolve: each,
		store:   d.store,
		inherit: d.inherit,
		anim:    anim{kind: discrete},
	}.engine()
}

// borderImageSourceProp is border-image-source: a picture by its address,
// or a gradient, kept as a background image's is, read in the element's
// scheme. A border image is cut from a picture: an image() of a colour is
// the composed picture of that colour, by its address.
func borderImageSourceProp() engineProp {
	get := func(c *computed.Computed) *computed.Image { return &c.OwnRare().BorderImage }
	resolve := func(x *ctx, s values.Image) computed.Image {
		img := x.resolveImage(s)
		if chosen, _ := x.pictured(s); chosen.Kind == values.ImageFunction {
			img.Source, img.Gradient = x.imageFunctionAddress(chosen.Function), nil
		}

		return img
	}
	store := func(c *computed.Computed, img computed.Image) {
		border := get(c)
		border.Source, border.Gradient, border.Text = img.Source, img.Gradient, img.Text
		border.Density = img.Density
	}
	inherit := func(dst, src *computed.Computed) {
		store(dst, src.BorderImage)
	}

	return sourceImage{schemed: true, resolve: resolve, store: store, inherit: inherit}.
		engine(writtenImage)
}

// maskBorderSourceProp is mask-border-source: the image's address and its
// text, the image as written, never in the element's scheme.
func maskBorderSourceProp() engineProp {
	get := func(c *computed.Computed) *computed.Image { return &c.OwnRare().MaskBorder.Image }
	resolve := func(x *ctx, s values.Image) computed.Image {
		address, density := x.sourceAddress(s)

		return computed.Image{Source: address, Density: density}
	}
	store := func(c *computed.Computed, img computed.Image) {
		mask := get(c)
		mask.Source, mask.Text = img.Source, img.Text
		mask.Density = img.Density
	}
	inherit := func(dst, src *computed.Computed) {
		store(dst, src.MaskBorder.Image)
	}

	return sourceImage{resolve: resolve, store: store, inherit: inherit}.
		engine(writtenImage)
}

// maskBoxSourceProp is -webkit-mask-box-image-source: a picture's address.
func maskBoxSourceProp() engineProp {
	get := func(c *computed.Computed) *string { return &c.OwnRare().MaskBoxImage.Image.Source }
	resolve := func(x *ctx, s values.Image) string {
		address, _ := x.sourceAddress(s)

		return address
	}

	return describedOn(get, resolve, flips[string]()).engine()
}

// listImage is list-style-image computed: the marker's picture by its
// address, with its density, or its gradient.
type listImage struct {
	address  string
	density  float32
	gradient *computed.Gradient
}

// listStyleImageProp is list-style-image: none, a gradient the marker
// shows, or a picture by its address.
func listStyleImageProp() engineProp {
	resolve := func(x *ctx, s values.Image) listImage {
		chosen, _ := x.pictured(s)
		switch chosen.Kind {
		case values.ImageNone:
			return listImage{}
		case values.ImageGradient:
			return listImage{gradient: x.resolveGradient(chosen.Gradient)}
		case values.ImageAddress, values.ImageFade, values.ImageFunction, values.ImageColour, values.ImageSet,
			values.ImageFiltered:
		}
		address, density := x.sourceAddress(s)

		return listImage{address: address, density: density}
	}
	store := func(c *computed.Computed, l listImage) {
		c.ListImage, c.ListDensity, c.ListGradient = l.address, l.density, l.gradient
	}
	inherit := func(dst, src *computed.Computed) {
		dst.ListImage, dst.ListDensity, dst.ListGradient = src.ListImage, src.ListDensity, src.ListGradient
	}

	return describedFlagged[values.Image, listImage]{
		resolve: resolve, store: store, inherit: inherit, anim: anim{kind: discrete},
	}.engine()
}

// sourceAddress is an image as an address for the places that keep one, and
// how many of the picture's pixels make one point, 0 for 1: a
// url()'s joined to its sheet's, a cross-fade()'s own, an image()'s
// picture's or its colour's, the picture's an image-set() has for the
// element, a gradient's first word (readSourceAsWritten).
func (x *ctx) sourceAddress(s values.Image) (string, float32) {
	s, density := x.pictured(s)
	switch s.Kind {
	case values.ImageFade:
		return computed.FadeAddress(x.resolveFades(s.Fades)), density
	case values.ImageFunction:
		return x.imageFunctionAddress(s.Function), density
	case values.ImageNone:
		return "", 0
	case values.ImageAddress, values.ImageGradient, values.ImageColour, values.ImageSet, values.ImageFiltered:
	}

	return x.pictureAddress(s.Address, s.Request), density
}

// imageFunctionAddress is image() as an address: its picture's, or, of a
// colour alone, the address of a cross-fade of that one colour, which
// composes a solid picture.
func (x *ctx) imageFunctionAddress(fn *values.ImageFn) string {
	if fn == nil {
		return ""
	}
	if fn.HasSrc {
		return x.pictureAddress(fn.Address, fn.Request)
	}
	composed := x.composing()
	fade := computed.Fade{Color: x.drawnColour(fn.Colour), Colored: true}
	composed()

	return computed.FadeAddress([]computed.Fade{fade})
}

// sliceProp is a slice longhand, border-image-slice's or a mask border's:
// its sides and its fill, stored in the image get reads, moving side by
// side while the fill holds, flipping with it.
func sliceProp(get func(*computed.Computed) *computed.Image) engineProp {
	sides := func(c *computed.Computed) *computed.Sides[computed.ImageSlice] { return &get(c).Slice }
	resolve := func(_ *ctx, s values.ImageSlice) values.ImageSlice { return s }
	store := func(c *computed.Computed, s values.ImageSlice) {
		img := get(c)
		img.Slice, img.Fill = s.Sides, s.Fill
	}
	inherit := func(dst, src *computed.Computed) {
		to, from := get(dst), get(src)
		to.Slice, to.Fill = from.Slice, from.Fill
	}
	moving := filled(get, imageSlices.on(sides))

	return describedFlagged[values.ImageSlice, values.ImageSlice]{
		resolve: resolve, store: store, inherit: inherit, anim: moving,
	}.engine()
}

func borderImageSliceProp() engineProp {
	return sliceProp(func(c *computed.Computed) *computed.Image { return &c.OwnRare().BorderImage })
}

func maskBorderSliceProp() engineProp {
	return sliceProp(func(c *computed.Computed) *computed.Image { return &c.OwnRare().MaskBorder.Image })
}

func maskBoxSliceProp() engineProp {
	return sliceProp(func(c *computed.Computed) *computed.Image { return &c.OwnRare().MaskBoxImage.Image })
}
