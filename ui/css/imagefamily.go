package css

import (
	"math"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
)

// describedLayers is a longhand of layers, a comma-separated list,
// described in the table's shape: each layer read by read with nothing of
// the element, resolved on it by resolve, the list stored where get says,
// moving as how says. A layer that reads as nothing makes the list read
// as nothing, which the grammar's check never passes. An element a
// declaration is applied to from its tokens reads and resolves layer by
// layer into the stored list, as the table did before the split, with no
// list of the read in between.
func describedLayers[Specified, Computed any](
	get func(*computed.Computed) *[]Computed,
	read func([]Component) (Specified, bool),
	resolve func(*ctx, Specified) Computed,
	how interp[[]Computed],
) prop {
	layers := func(v []Component) [][]Component {
		return splitOn(items(v), func(c Component) bool { return c.Kind == Comma })
	}
	readAll := func(v []Component) ([]Specified, bool) {
		parts := layers(v)
		out := make([]Specified, len(parts))
		ok := true
		for i, part := range parts {
			var readOK bool
			out[i], readOK = read(part)
			ok = ok && readOK
		}

		return out, ok
	}
	resolveAll := func(x *ctx, layers []Specified) []Computed {
		out := make([]Computed, len(layers))
		for i, layer := range layers {
			out[i] = resolve(x, layer)
		}

		return out
	}
	d := described[[]Specified, []Computed]{read: readAll, resolve: resolveAll, store: get, how: how}

	p := d.prop()
	p.set = func(x *ctx, v []Component) {
		parts := layers(v)
		out := make([]Computed, len(parts))
		for i, part := range parts {
			s, _ := read(part)
			out[i] = resolve(x, s)
		}
		*get(x.c) = out
	}

	return p
}

// backgroundImageProp is background-image: its layers described.
func backgroundImageProp() prop {
	get := func(c *computed.Computed) *[]computed.Image { return &c.BackgroundImages }

	return describedLayers(get, readImage, (*ctx).resolveImage, flips[[]computed.Image]())
}

// maskImageProp is mask-image: its layers described.
func maskImageProp() prop {
	get := func(c *computed.Computed) *[]computed.Image { return &c.OwnRare().MaskImages }

	return describedLayers(get, readImage, (*ctx).resolveImage, flips[[]computed.Image]())
}

// resolveImage works an image out on the element, the reading of its
// scheme (specifiedImage.dark): a url()'s address joined to its sheet's, a
// gradient's geometry and stops, a cross-fade()'s pictures and its address
// made of them, an image()'s picture and colour; and its text as
// getComputedStyle writes it.
func (x *ctx) resolveImage(s specifiedImage) computed.Image {
	s = x.schemed(s)
	var img computed.Image
	switch s.kind {
	case imgNone, imgColour:
	case imgAddress:
		img.Source = x.base.Resolve(s.address)
	case imgGradient:
		img.Gradient = x.resolveGradient(s.gradient)
	case imgFade:
		img.Fades = x.resolveFades(s.fades)
		img.Source = FadeSource(img.Fades)
	case imgFunction:
		x.resolveImageFunction(s.function, &img)
	}
	img.Text = x.imageText(s.written)

	return img
}

// schemed is the reading of s for the element's scheme: the dark one where
// the value has one and the element is dark, s itself otherwise.
func (x *ctx) schemed(s specifiedImage) specifiedImage {
	if x.c.Dark && s.dark != nil {
		return *s.dark
	}

	return s
}

// resolveImageFunction works image() out into img: its picture's address,
// its colour as the picture where it has none and as the fallback where
// it has one. An image() whose arguments did not read is no image.
func (x *ctx) resolveImageFunction(fn *specifiedImageFn, img *computed.Image) {
	if fn == nil {
		return
	}
	if fn.hasSrc {
		img.Source = x.base.Resolve(fn.address)
	}
	if !fn.hasFill {
		return
	}
	solid := computed.Solid(x.drawnColour(fn.colour))
	if fn.hasSrc {
		img.Fallback = solid
		return
	}
	img.Gradient = solid
}

// drawnColour is a colour of an image as drawn on the element: currentcolor
// the element's, a function worked out in its units, in the light scheme
// whatever the element's, and through its sRGB encoding, which rounds it
// as drawing did.
func (x *ctx) drawnColour(s specifiedColour) color.Color {
	if s.kind == colourCurrent {
		return x.c.Color
	}
	env := colourEnv{Cur: sRGBOf(x.c.Color), HasCur: true, Units: x}
	encoded := x.writtenColour(s, env).SRGB()

	return linearOf(colour{Ch: [3]float64{encoded.R, encoded.G, encoded.B}, Alpha: encoded.A})
}

// writtenColour is s as written, worked out in env in its own space and
// unclipped, for mixing; currentcolor is the element's colour.
func (x *ctx) writtenColour(s specifiedColour, env colourEnv) colour {
	switch s.kind {
	case colourPlain:
		return s.plain
	case colourCurrent:
		return colourOfLinear(x.c.Color)
	case colourWritten:
		if s.expr != nil {
			return s.expr.Eval(env)
		}
	case colourAuto:
	}

	return colour{}
}

// resolveGradient works a gradient out on the element: a linear one's
// direction, by default to bottom; a conic one's from angle and centre, by
// default 0 and the box's middle; a radial one's shape, size and centre,
// by default an ellipse to the farthest corner from the middle; and its
// stops, mixed as its method says.
func (x *ctx) resolveGradient(s *specifiedGradient) *computed.Gradient {
	middle := computed.BackgroundPosition{X: percentLength(50), Y: percentLength(50)}
	g := &computed.Gradient{Kind: s.kind, At: middle, Circle: s.circle, Size: s.size}
	switch {
	case s.angled:
		g.Angle = float32(x.resolveAngle(s.angle))
	case s.toward:
		g.Corner, g.Angle = s.corner, s.sideAngle
	case s.kind == computed.LinearGradient:
		g.Angle = 180
	}
	if s.at != nil {
		g.At = x.resolvePosition(*s.at)
	}
	g.Stops = make([]computed.Stop, 0, len(s.stops))
	written := make([]colour, 0, len(s.stops))
	mixing := colourEnv{Cur: sRGBOf(x.c.Color), HasCur: true}
	for _, stop := range s.stops {
		drawn := x.drawnColour(stop.colour)
		g.Stops = append(g.Stops, computed.Stop{Color: drawn, At: x.resolveStopAt(stop), Placed: stop.placed})
		written = append(written, x.writtenColour(stop.colour, mixing))
	}
	g.Stops = mixedStops(g.Stops, written, s.method, s.legacy)

	return g
}

// resolveAngle is an angle of a gradient in degrees on the element, 0 for
// none.
func (x *ctx) resolveAngle(d *Dim) float64 {
	if d == nil {
		return 0
	}

	return float64(computed.Finite(d.Absolute(x.units(d)).Resolve(0), math.MaxFloat32))
}

// resolveStopAt is a stop's position on the element: a conic gradient's
// angle as a percentage of a turn, another's length or percentage.
func (x *ctx) resolveStopAt(s specifiedStop) computed.Length {
	if s.turn != nil {
		turn := s.turn.Absolute(x.units(s.turn)).Resolve(360)

		return percentLength(computed.Finite(turn/3.6, computed.MaxLength))
	}

	return x.resolveLength(s.at)
}

// resolveFades works cross-fade()'s pictures out: each by its address, a
// gradient or a colour, with its share of the whole, 0 to 1, held to the
// whole where its percentage is over or under it.
func (x *ctx) resolveFades(fades []specifiedFade) []computed.Fade {
	if fades == nil {
		return nil
	}
	out := make([]computed.Fade, 0, len(fades))
	for _, fade := range fades {
		f := x.resolveFadePicture(fade.picture)
		if fade.share != nil {
			share := computed.Finite(fade.share.Absolute(x.units(fade.share)).Resolve(1), math.MaxFloat32)
			f.Share = clamp01f(share)
			f.Shared = true
		}
		out = append(out, f)
	}

	return out
}

// resolveFadePicture works one picture of a cross-fade() out: an image()
// by its picture or its colour, a gradient with its text, a url() by its
// address, a colour.
func (x *ctx) resolveFadePicture(s specifiedImage) computed.Fade {
	switch s.kind {
	case imgFunction:
		var img computed.Image
		x.resolveImageFunction(s.function, &img)
		if img.Source != "" {
			return computed.Fade{Source: img.Source}
		}
		if img.Gradient != nil {
			return computed.Fade{Color: img.Gradient.Stops[0].Color, Colored: true}
		}
	case imgGradient:
		return computed.Fade{Gradient: x.resolveGradient(s.gradient), Text: x.fadeGradientText(s.written)}
	case imgAddress:
		return computed.Fade{Source: x.base.Resolve(s.address)}
	case imgNone, imgFade, imgColour:
	}

	return computed.Fade{Color: x.drawnColour(s.colour), Colored: true}
}
