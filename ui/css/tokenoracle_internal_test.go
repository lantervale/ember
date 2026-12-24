package css

import (
	"math"
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
)

// The token path read an image, a gradient and image() on the element in
// one walk of its tokens. The images are described now (read at parse,
// resolved and stored on the element), and the typed path is what the
// engine runs; the old readers stay here as the oracle of the parity
// tests, until the token path goes (#900, step 8).

// gradient is the gradient c: a linear one's direction, by default to
// bottom; a conic one's from angle and centre, by default 0 and the box's
// middle; a radial one's shape, size and centre, by default an ellipse to
// the farthest corner from the middle; and its stops, a stop with two
// positions counted as two, a conic one's angles made percentages of a
// turn.
func (x *ctx) gradient(c Component) *computed.Gradient {
	kind, _ := gradientKind(c)
	middle := computed.BackgroundPosition{X: computed.Length{Kind: computed.Fixed, Percent: 50, IsPercent: true},
		Y: computed.Length{Kind: computed.Fixed, Percent: 50, IsPercent: true}}
	g := &computed.Gradient{Kind: kind, At: middle}
	if kind == computed.LinearGradient {
		g.Angle = 180
	}
	parts := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	own, method, _ := splitMethod(parts[0])
	switch {
	case method != nil && len(own) == 0:
		parts = parts[1:]
	case prelude(kind, own) == nil:
		x.prelude(g, own)
		parts = parts[1:]
	}
	var written []colour
	for _, p := range parts {
		if len(p) == 1 && colorTerm(p[0]) != nil {
			continue
		}
		col := x.color(p[0])
		own := x.colour(p[0])
		if len(p) == 1 {
			g.Stops = append(g.Stops, computed.Stop{Color: col})
			written = append(written, own)
		}
		for _, at := range p[1:] {
			g.Stops = append(g.Stops, computed.Stop{Color: col, At: x.stopAt(kind, at), Placed: true})
			written = append(written, own)
		}
	}
	g.Stops = mixedStops(g.Stops, written, method, legacyStops(parts))
	return g
}

// colour is the colour c as written, in its own space and unclipped, for
// mixing; currentcolor and what does not read are the colour as drawn.
func (x *ctx) colour(c Component) colour {
	if isWord(c, kwCurrentColor) {
		return colourOfLinear(x.c.Color)
	}
	cur := colourOfLinear(x.c.Color).SRGB()
	own, err := colourParser{cur: &cur}.read(c)
	if err != nil {
		return colourOfLinear(x.color(c))
	}
	return own
}

// prelude reads a gradient's first part into g.
func (x *ctx) prelude(g *computed.Gradient, d []Component) {
	switch g.Kind {
	case computed.LinearGradient:
		if len(d) == 1 {
			g.Angle = float32(x.angle(d[0]))
		} else {
			g.Corner, g.Angle = toward(d[1:])
		}
		return
	case computed.ConicGradient:
		if isWord(d[0], "from") {
			g.Angle = float32(x.angle(d[1]))
			d = d[2:]
		}
	case computed.RadialGradient:
		for len(d) > 0 && !isWord(d[0], "at") {
			switch strings.ToLower(d[0].Text) {
			case "circle":
				g.Circle = true
			case "closest-side":
				g.Size = computed.ClosestSide
			case "closest-corner":
				g.Size = computed.ClosestCorner
			case "farthest-side":
				g.Size = computed.FarthestSide
			}
			if sizeLP(d[0]) == nil {
				d = d[radialSizes(d):]
				continue
			}
			d = d[1:]
		}
	}
	if len(d) > 1 && isWord(d[0], "at") {
		g.At = x.position(d[1:])
	}
}

// stopAt is a stop's position: a conic gradient's angle as a percentage
// of a turn.
func (x *ctx) stopAt(kind computed.GradientKind, c Component) computed.Length {
	if kind == computed.ConicGradient {
		d, _ := parseDim(c)
		turn := d.Absolute(x.units(&d)).Resolve(360)
		return computed.Length{Kind: computed.Fixed, Percent: computed.Finite(turn/3.6, computed.MaxLength), IsPercent: true}
	}
	return x.length(c)
}

// imageAddress is the address of image()'s picture: its string or its
// url(), resolved on the element.
func (x *ctx) imageAddress(fn imageFunction) string {
	if !fn.hasSrc {
		return ""
	}
	src := *fn.src
	if src.Kind == String {
		src = Component{Token: Token{Kind: URL, Text: src.Text}}
	}
	return imageSource(x, []Component{src})
}

// imageOf reads image() into img: its picture's address, its colour as
// the picture where it has none and as the fallback where it has one.
func (x *ctx) imageOf(c Component, img *computed.Image) {
	fn, err := imageParts(c)
	if err != nil {
		return
	}
	img.Source = x.imageAddress(fn)
	if !fn.hasFill {
		return
	}
	solid := computed.Solid(x.color(*fn.colour))
	if fn.hasSrc {
		img.Fallback = solid
		return
	}
	img.Gradient = solid
}

// imageFunctionSource is image() as an address for the places that keep
// one: its picture's, or, of a colour alone, the address of a cross-fade
// of that one colour, which composes a solid picture.
func (x *ctx) imageFunctionSource(c Component) string {
	fn, err := imageParts(c)
	if err != nil {
		return ""
	}
	if fn.hasSrc {
		return x.imageAddress(fn)
	}
	fade := computed.Fade{Color: x.color(*fn.colour), Colored: true}
	return computed.FadeAddress([]computed.Fade{fade})
}

// imageSource is an image's url as the token path kept it: a cross-fade's
// or image()'s composed address, else the url or string resolved against
// the sheet's origin.
func imageSource(x *ctx, v []Component) string {
	if x != nil && isCrossFade(v[0]) {
		return computed.FadeAddress(x.resolveFades(readFades(v[0])))
	}
	if x != nil && isImageFunction(v[0]) {
		return x.imageFunctionSource(v[0])
	}
	src := ""
	if v[0].Kind == URL {
		src = v[0].Text
	} else if a := items(v[0].Args); v[0].Kind == Function && len(a) > 0 {
		src = a[0].Text
	}
	if x == nil {
		return src
	}

	return x.base.Resolve(src)
}

// angle is c in degrees on the element.
func (x *ctx) angle(c Component) float64 {
	if c.Kind == Number {
		return 0
	}
	d, _ := parseDim(c)
	return float64(computed.Finite(d.Absolute(x.units(&d)).Resolve(0), math.MaxFloat32))
}

// position is a background position read on the element, as the token
// path read a gradient's centre.
func (x *ctx) position(v []Component) computed.BackgroundPosition {
	p, _ := parsePosition(v)
	return computed.BackgroundPosition{X: x.length(p.x), Y: x.length(p.y), FromRight: p.right, FromBottom: p.bot}
}

// length is c, a length-percentage or a sizing keyword, on the element: read
// with nothing of it, then resolved in its units.
func (x *ctx) length(c Component) computed.Length {
	s, _ := readLength(c)

	return x.resolveLength(s)
}

func (x *ctx) color(c Component) color.Color {
	if isWord(c, kwCurrentColor) {
		return x.c.Color
	}
	return x.linear(c, x.c.Color)
}

// linear is the colour c on the element, currentcolor in it standing for
// cur, a channel's math worked out with the element's units.
func (x *ctx) linear(c Component, cur color.Color) color.Color {
	return linearWith(c, cur, x)
}
