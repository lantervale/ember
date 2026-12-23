//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// borderImageSourceProp is border-image-source: a picture by its address,
// or a gradient, kept as a background image's is. A border image is cut
// from a picture: an image() of a colour is the composed picture of that
// colour, by its address.
func borderImageSourceProp() prop {
	get := func(c *computed.Computed) *computed.Image { return &c.OwnRare().BorderImage }
	resolve := func(x *ctx, s specifiedImage) computed.Image {
		s = x.schemed(s)
		img := x.resolveImage(s)
		if s.kind == imgFunction {
			img.Source, img.Gradient = x.imageFunctionAddress(s.function), nil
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

	p := describedFlagged[specifiedImage, computed.Image]{
		read: readSourceImage, resolve: resolve, store: store, inherit: inherit, anim: anim{kind: discrete},
	}.prop()
	p.set = settingSourceInScheme(func(x *ctx, s specifiedImage) {
		store(x.c, resolve(x, s))
	})

	return p
}

// maskBorderSourceProp is mask-border-source: the image's address and its
// text, flipping halfway.
func maskBorderSourceProp() prop {
	get := func(c *computed.Computed) *computed.Image { return &c.OwnRare().MaskBorder.Image }
	resolve := func(x *ctx, s specifiedImage) computed.Image {
		return computed.Image{Source: x.sourceAddress(s), Text: x.imageText(s.written)}
	}
	store := func(c *computed.Computed, img computed.Image) {
		mask := get(c)
		mask.Source, mask.Text = img.Source, img.Text
	}
	inherit := func(dst, src *computed.Computed) {
		store(dst, src.MaskBorder.Image)
	}

	return describedFlagged[specifiedImage, computed.Image]{
		read: readSourceAsWritten, resolve: resolve, store: store, inherit: inherit, anim: anim{kind: discrete},
	}.prop()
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
		switch s.kind {
		case imgNone:
			return listImage{}
		case imgGradient:
			return listImage{gradient: x.resolveGradient(s.gradient)}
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
		read: readSourceAsWritten, resolve: resolve, store: store, inherit: inherit, anim: anim{kind: discrete},
	}.prop()
}

// sourceAddress is an image as an address for the places that keep one: a
// url()'s joined to its sheet's, a cross-fade()'s own, an image()'s
// picture's or its colour's, a gradient's first word (readSourceAsWritten).
func (x *ctx) sourceAddress(s specifiedImage) string {
	switch s.kind {
	case imgFade:
		return FadeSource(x.resolveFades(s.fades))
	case imgFunction:
		return x.imageFunctionAddress(s.function)
	case imgNone, imgAddress, imgGradient, imgColour:
	}

	return x.base.Resolve(s.address)
}

// imageFunctionAddress is image() as an address: its picture's, or, of a
// colour alone, the address of a cross-fade of that one colour, which
// composes a solid picture.
func (x *ctx) imageFunctionAddress(fn *specifiedImageFn) string {
	if fn == nil {
		return ""
	}
	if fn.hasSrc {
		return x.base.Resolve(fn.address)
	}
	fade := computed.Fade{Color: x.drawnColour(fn.colour), Colored: true}

	return FadeSource([]computed.Fade{fade})
}

// sliceProp is a slice longhand, border-image-slice's or a mask border's:
// its sides and its fill, stored in the image get reads, moving side by
// side while the fill holds, flipping with it.
func sliceProp(get func(*computed.Computed) *computed.Image) prop {
	sides := func(c *computed.Computed) *computed.Sides[computed.ImageSlice] { return &get(c).Slice }
	resolve := func(_ *ctx, s specifiedImageSlice) specifiedImageSlice { return s }
	store := func(c *computed.Computed, s specifiedImageSlice) {
		img := get(c)
		img.Slice, img.Fill = s.sides, s.fill
	}
	inherit := func(dst, src *computed.Computed) {
		to, from := get(dst), get(src)
		to.Slice, to.Fill = from.Slice, from.Fill
	}
	moving := filled(get, prop{anim: imageSlices.on(sides)}).anim

	return describedFlagged[specifiedImageSlice, specifiedImageSlice]{
		read: readImageSlice, resolve: resolve, store: store, inherit: inherit, anim: moving,
	}.prop()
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
