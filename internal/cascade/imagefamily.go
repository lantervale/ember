package cascade

import (
	"math"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// backgroundImageProp is background-image: its layers described.
func backgroundImageProp() engineProp {
	get := func(c *computed.Computed) *[]computed.Image { return &c.BackgroundImages }

	return imageLayersProp(get, writtenImage)
}

// maskImageProp is mask-image: its layers described.
func maskImageProp() engineProp {
	get := func(c *computed.Computed) *[]computed.Image { return &c.OwnRare().MaskImages }

	return imageLayersProp(get, writtenImage)
}

// imageLayersProp is background-image or mask-image: each layer an
// image worked out on the element in its scheme, its text written by text, the
// language's, the list flipping halfway.
func imageLayersProp(get func(*computed.Computed) *[]computed.Image, text imageText) engineProp {
	each := func(x *ctx, s values.Image) computed.Image {
		s = x.schemed(s)
		img := x.resolveImage(s)
		img.Text = text(x, s)

		return img
	}
	d := layered[values.Image, computed.Image]{
		each:  each,
		store: get,
		how:   flips[[]computed.Image](),
	}

	return d.engine()
}

// resolveImage works an image out on the element, the reading of its
// scheme (values.Image.Dark): a url()'s address joined to its sheet's, a
// gradient's geometry and stops, a cross-fade()'s pictures and its address
// made of them, an image()'s picture and colour, the picture an image-set()
// has for the element (pictured); its text is the
// language's to write (imageText).
func (x *ctx) resolveImage(s values.Image) computed.Image {
	s, density := x.pictured(x.schemed(s))
	img := computed.Image{Density: density}
	switch s.Kind {
	case values.ImageNone, values.ImageColour, values.ImageSet:
	case values.ImageAddress:
		img.Source = x.pictureAddress(s.Address, s.Request)
	case values.ImageGradient:
		img.Gradient = x.resolveGradient(s.Gradient)
	case values.ImageFade:
		img.Fades = x.resolveFades(s.Fades)
		img.Source = computed.FadeAddress(img.Fades)
	case values.ImageFunction:
		x.resolveImageFunction(s.Function, &img)
	case values.ImageFiltered:
		return x.resolveFiltered(s.Filtered)
	}

	return img
}

// resolveFiltered works filter() out: its picture's image, with the filters it
// is shown through. A filter() whose arguments did not read is no image.
func (x *ctx) resolveFiltered(filtered *values.FilteredImage) computed.Image {
	if filtered == nil {
		return computed.Image{}
	}
	img := x.resolveImage(filtered.Picture)
	img.Filters = x.resolveFilters(filtered.Filters)

	return img
}

// pictureAddress names the picture of a url(): its address joined to its
// sheet's, with the modifiers it is requested with.
func (x *ctx) pictureAddress(written string, request computed.RequestModifiers) string {
	return computed.RequestAddress(x.base.Resolve(written), request)
}

// schemed is the reading of s for the element's scheme: the dark one where
// the value has one and the element is dark, s itself otherwise.
func (x *ctx) schemed(s values.Image) values.Image {
	if x.c.Dark && s.Dark != nil {
		return *s.Dark
	}

	return s
}

// resolveImageFunction works image() out into img: its picture's address,
// its colour as the picture where it has none and as the fallback where
// it has one. An image() whose arguments did not read is no image.
func (x *ctx) resolveImageFunction(fn *values.ImageFn, img *computed.Image) {
	if fn == nil {
		return
	}
	if fn.HasSrc {
		img.Source = x.pictureAddress(fn.Address, fn.Request)
	}
	if !fn.HasFill {
		return
	}
	solid := computed.Solid(x.drawnColour(fn.Colour))
	if fn.HasSrc {
		img.Fallback = solid
		return
	}
	img.Gradient = solid
}

// drawnColour is a colour of an image as drawn on the element: currentcolor
// the element's, a function worked out in its units, in the light scheme
// whatever the element's, and through its sRGB encoding, which rounds it
// as drawing did.
func (x *ctx) drawnColour(s values.ColourValue) color.Color {
	if s.Kind == values.ColourCurrent {
		x.asked = true

		return x.c.Color
	}
	env := values.Env{Cur: values.SRGBOf(x.c.Color), HasCur: true, Units: x, Asked: &x.asked}
	encoded := x.writtenColour(s, env).SRGB()

	return values.Colour{Ch: [3]float64{encoded.R, encoded.G, encoded.B}, Alpha: encoded.A}.Linear()
}

// writtenColour is s as written, worked out in env in its own space and
// unclipped, for mixing; currentcolor is the element's colour.
func (x *ctx) writtenColour(s values.ColourValue, env values.Env) values.Colour {
	switch s.Kind {
	case values.ColourPlain:
		return s.Plain
	case values.ColourCurrent:
		x.asked = true

		return colourOfLinear(x.c.Color)
	case values.ColourWritten:
		if s.Expr != nil {
			return s.Expr.Eval(env)
		}
	case values.ColourAuto:
	}

	return values.Colour{}
}

// resolveGradient works a gradient out on the element: a linear one's
// direction, by default to bottom; a conic one's from angle and centre, by
// default 0 and the box's middle; a radial one's shape, size and centre,
// by default an ellipse to the farthest corner from the middle; and its
// stops, mixed as its method says, each transition hint kept at its place.
func (x *ctx) resolveGradient(s *values.Gradient) *computed.Gradient {
	middle := computed.BackgroundPosition{X: percentLength(50), Y: percentLength(50)}
	g := &computed.Gradient{Kind: s.Kind, Repeating: s.Repeating, At: middle, Circle: s.Circle, Size: s.Size}
	switch {
	case s.Angled:
		if s.Angle != nil {
			g.Angle = float32(x.resolveAngle(*s.Angle))
		}
	case s.Toward:
		g.Corner, g.Angle = s.Corner, s.SideAngle
	case s.Kind == computed.LinearGradient:
		g.Angle = 180
	}
	if s.At != nil {
		g.At = x.resolvePosition(*s.At)
	}
	x.resolveRadialSize(g, s.Sizes)
	g.Stops = make([]computed.Stop, 0, len(s.Stops))
	written := make([]values.Colour, 0, len(s.Stops))
	inks := values.Env{Cur: values.SRGBOf(x.c.Color), HasCur: true}
	for _, stop := range s.Stops {
		if stop.Hint {
			g.Stops = append(g.Stops, computed.Stop{At: x.resolveStopAt(stop), Placed: true, Hint: true})
			written = append(written, values.Colour{})
			continue
		}
		drawn := x.drawnColour(stop.Colour)
		g.Stops = append(g.Stops, computed.Stop{Color: drawn, At: x.resolveStopAt(stop), Placed: stop.Placed})
		written = append(written, x.writtenColour(stop.Colour, inks))
	}
	g.Stops = mixedStops(g.Stops, written, s.Method, s.Legacy)

	return g
}

// resolveStopAt is a stop's position on the element: a conic gradient's
// angle as a percentage of a turn, another's length or percentage.
func (x *ctx) resolveStopAt(s values.Stop) computed.Length {
	if s.Turn != nil {
		turn := s.Turn.Absolute(x.Units(s.Turn)).Resolve(360)

		return percentLength(computed.Finite(turn/3.6, computed.MaxLength))
	}

	return x.resolveLength(s.At)
}

// resolveFades works cross-fade()'s pictures out: each by its address, a
// gradient or a colour, with its share of the whole, 0 to 1, held to the
// whole where its percentage is over or under it.
func (x *ctx) resolveFades(fades []values.Fade) []computed.Fade {
	if fades == nil {
		return nil
	}
	composed := x.composing()
	defer composed()
	out := make([]computed.Fade, 0, len(fades))
	for _, fade := range fades {
		f := x.resolveFadePicture(fade.Picture)
		if fade.Share != nil {
			share := computed.Finite(fade.Share.Absolute(x.Units(fade.Share)).Resolve(1), math.MaxFloat32)
			f.Share = clamp01f(share)
			f.Shared = true
		}
		out = append(out, f)
	}

	return out
}

// resolveFadePicture works one picture of a cross-fade() out: an image()
// by its picture or its colour, a gradient, a url() by its address, a
// colour.
func (x *ctx) resolveFadePicture(s values.Image) computed.Fade {
	switch s.Kind {
	case values.ImageFunction:
		var img computed.Image
		x.resolveImageFunction(s.Function, &img)
		if img.Source != "" {
			return computed.Fade{Source: img.Source}
		}
		if img.Gradient != nil {
			return computed.Fade{Color: img.Gradient.Stops[0].Color, Colored: true}
		}
	case values.ImageGradient:
		return computed.Fade{Gradient: x.resolveGradient(s.Gradient)}
	case values.ImageAddress:
		return computed.Fade{Source: x.pictureAddress(s.Address, s.Request)}
	case values.ImageNone, values.ImageFade, values.ImageColour, values.ImageSet, values.ImageFiltered:
	}

	return computed.Fade{Color: x.drawnColour(s.Colour), Colored: true}
}
