//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// sourceImage is the engine's half of a longhand of one image kept as an
// address, a gradient and its text, border-image-source's and
// mask-border-source's: the image read, in the element's scheme where
// schemed says, worked out by resolve and stored by store, inherited by
// inherit, flipping halfway.
type sourceImage struct {
	schemed bool
	resolve func(x *ctx, s specifiedImage) computed.Image
	store   func(c *computed.Computed, img computed.Image)
	inherit func(dst, src *computed.Computed)
}

// lateProp is d met with its language l, in the table's shape: the image
// worked out, its text written as l says, settled late on the element where
// its value is read through variables.
func (d sourceImage) lateProp(l imageLanguage) prop {
	each := func(x *ctx, s specifiedImage) computed.Image {
		if d.schemed {
			s = x.schemed(s)
		}
		img := d.resolve(x, s)
		img.Text = l.text(x, s)

		return img
	}

	return describedFlagged[specifiedImage, computed.Image]{
		resolve: each,
		store:   d.store,
		inherit: d.inherit,
		anim:    anim{kind: discrete},
	}.lateProp(l.image)
}

// borderImageSourceProp is border-image-source: a picture by its address,
// or a gradient, kept as a background image's is, read in the element's
// scheme. A border image is cut from a picture: an image() of a colour is
// the composed picture of that colour, by its address.
func borderImageSourceProp() prop {
	get := func(c *computed.Computed) *computed.Image { return &c.OwnRare().BorderImage }
	resolve := func(x *ctx, s specifiedImage) computed.Image {
		img := x.resolveImage(s)
		if s.Kind == imgFunction {
			img.Source, img.Gradient = x.imageFunctionAddress(s.Function), nil
		}

		return img
	}
	store := func(c *computed.Computed, img computed.Image) {
		border := get(c)
		border.Source, border.Gradient, border.Text = img.Source, img.Gradient, img.Text
	}
	inherit := func(dst, src *computed.Computed) {
		store(dst, src.BorderImage)
	}

	return sourceImage{schemed: true, resolve: resolve, store: store, inherit: inherit}.
		lateProp(imagesRead(reads(readSourceImage)))
}

// maskBorderSourceProp is mask-border-source: the image's address and its
// text, the image as written, never in the element's scheme.
func maskBorderSourceProp() prop {
	get := func(c *computed.Computed) *computed.Image { return &c.OwnRare().MaskBorder.Image }
	resolve := func(x *ctx, s specifiedImage) computed.Image {
		return computed.Image{Source: x.sourceAddress(s)}
	}
	store := func(c *computed.Computed, img computed.Image) {
		mask := get(c)
		mask.Source, mask.Text = img.Source, img.Text
	}
	inherit := func(dst, src *computed.Computed) {
		store(dst, src.MaskBorder.Image)
	}

	return sourceImage{resolve: resolve, store: store, inherit: inherit}.
		lateProp(imagesRead(reads(readSourceAsWritten)))
}

// maskBoxSourceProp is -webkit-mask-box-image-source: a picture's address.
func maskBoxSourceProp() prop {
	get := func(c *computed.Computed) *string { return &c.OwnRare().MaskBoxImage.Image.Source }

	return onElement(get, readSourceAsWritten, (*ctx).sourceAddress, flips[string]())
}

// listImage is list-style-image computed: the marker's picture by its
// address, or its gradient.
type listImage struct {
	address  string
	gradient *computed.Gradient
}

// listStyleImageProp is list-style-image: none, a gradient the marker
// shows, or a picture by its address.
func listStyleImageProp() prop {
	resolve := func(x *ctx, s specifiedImage) listImage {
		switch s.Kind {
		case imgNone:
			return listImage{}
		case imgGradient:
			return listImage{gradient: x.resolveGradient(s.Gradient)}
		case imgAddress, imgFade, imgFunction, imgColour:
		}

		return listImage{address: x.sourceAddress(s)}
	}
	store := func(c *computed.Computed, l listImage) {
		c.ListImage, c.ListGradient = l.address, l.gradient
	}
	inherit := func(dst, src *computed.Computed) {
		dst.ListImage, dst.ListGradient = src.ListImage, src.ListGradient
	}

	return describedFlagged[specifiedImage, listImage]{
		resolve: resolve, store: store, inherit: inherit, anim: anim{kind: discrete},
	}.lateProp(reads(readSourceAsWritten))
}

// sourceAddress is an image as an address for the places that keep one: a
// url()'s joined to its sheet's, a cross-fade()'s own, an image()'s
// picture's or its colour's, a gradient's first word (readSourceAsWritten).
func (x *ctx) sourceAddress(s specifiedImage) string {
	switch s.Kind {
	case imgFade:
		return computed.FadeAddress(x.resolveFades(s.Fades))
	case imgFunction:
		return x.imageFunctionAddress(s.Function)
	case imgNone, imgAddress, imgGradient, imgColour:
	}

	return x.base.Resolve(s.Address)
}

// imageFunctionAddress is image() as an address: its picture's, or, of a
// colour alone, the address of a cross-fade of that one colour, which
// composes a solid picture.
func (x *ctx) imageFunctionAddress(fn *specifiedImageFn) string {
	if fn == nil {
		return ""
	}
	if fn.HasSrc {
		return x.base.Resolve(fn.Address)
	}
	fade := computed.Fade{Color: x.drawnColour(fn.Colour), Colored: true}

	return computed.FadeAddress([]computed.Fade{fade})
}

// sliceProp is a slice longhand, border-image-slice's or a mask border's:
// its sides and its fill, stored in the image get reads, moving side by
// side while the fill holds, flipping with it.
func sliceProp(get func(*computed.Computed) *computed.Image) prop {
	sides := func(c *computed.Computed) *computed.Sides[computed.ImageSlice] { return &get(c).Slice }
	resolve := func(_ *ctx, s specifiedImageSlice) specifiedImageSlice { return s }
	store := func(c *computed.Computed, s specifiedImageSlice) {
		img := get(c)
		img.Slice, img.Fill = s.Sides, s.Fill
	}
	inherit := func(dst, src *computed.Computed) {
		to, from := get(dst), get(src)
		to.Slice, to.Fill = from.Slice, from.Fill
	}
	moving := filled(get, prop{anim: imageSlices.on(sides)}).anim

	return describedFlagged[specifiedImageSlice, specifiedImageSlice]{
		resolve: resolve, store: store, inherit: inherit, anim: moving,
	}.lateProp(reads(readImageSlice))
}

func borderImageSliceProp() prop {
	return sliceProp(func(c *computed.Computed) *computed.Image { return &c.OwnRare().BorderImage })
}

func maskBorderSliceProp() prop {
	return sliceProp(func(c *computed.Computed) *computed.Image { return &c.OwnRare().MaskBorder.Image })
}

func maskBoxSliceProp() prop {
	return sliceProp(func(c *computed.Computed) *computed.Image { return &c.OwnRare().MaskBoxImage.Image })
}
