package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// gradientKinds are the gradient functions in the subset, by name.
//
//nolint:gochecknoglobals // lookup table
var gradientKinds = map[string]computed.GradientKind{
	"linear-gradient": computed.LinearGradient,
	"conic-gradient":  computed.ConicGradient,
	"radial-gradient": computed.RadialGradient,
}

// gradientKind is the kind of gradient c is, false when it is none.
func gradientKind(c Component) (computed.GradientKind, bool) {
	if c.Kind != Function {
		return 0, false
	}
	k, ok := gradientKinds[strings.ToLower(c.Text)]
	return k, ok
}

// gradientTerm checks a linear-, conic- or radial-gradient(): its own
// first part when it has one (an angle or "to" a side or corner; from an
// angle and at a position; a shape, a size keyword and at a position),
// then two colour stops or more, each a colour with up to two positions
// (a colour with two is two stops),
// lengths or percentages, a conic one's angles or percentages.
// Transition hints and repeating gradients aren't in the subset.
//
//nolint:gochecknoglobals // a grammar term, built once
var gradientTerm = term(func(c Component) error {
	kind, ok := gradientKind(c)
	if !ok {
		return fmt.Errorf("expected a linear, conic or radial gradient, found %q", c.String())
	}
	parts := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	if len(parts) == 0 {
		return fmt.Errorf("%s() needs two colour stops", c.Text)
	}
	own, method, err := splitMethod(parts[0])
	switch {
	case err != nil:
		return err
	case method != nil && len(own) == 0:
		parts = parts[1:]
	case method != nil:
		if preludeErr := prelude(kind, own); preludeErr != nil {
			return preludeErr
		}
		parts = parts[1:]
	case prelude(kind, parts[0]) == nil:
		parts = parts[1:]
	}
	return checkStops(kind, c, parts)
})

// checkStops checks a gradient's colour stops: two or more, each a colour
// with up to two positions, a lone position between two of them a
// transition hint.
func checkStops(kind computed.GradientKind, c Component, parts [][]Component) error {
	stops := 0
	hinted := true
	for i, p := range parts {
		if len(p) == 0 || len(p) > 3 {
			return fmt.Errorf("bad colour stop in %q", c.String())
		}
		if len(p) == 1 && colorTerm(p[0]) != nil {
			if hinted || i == len(parts)-1 {
				return fmt.Errorf("a transition hint stands between two colour stops in %q", c.String())
			}
			hinted = true
			if err := stopPosition(kind, p[0]); err != nil {
				return err
			}
			continue
		}
		hinted = false
		if err := colorTerm(p[0]); err != nil {
			return err
		}
		for _, at := range p[1:] {
			if err := stopPosition(kind, at); err != nil {
				return err
			}
		}
		stops += max(len(p)-1, 1)
	}
	if stops < 2 {
		return fmt.Errorf("%s() needs two colour stops, found %d", c.Text, stops)
	}
	return nil
}

// stopPosition checks a stop's position: a conic gradient's angle or
// percentage, another's length or percentage.
func stopPosition(kind computed.GradientKind, c Component) error {
	if kind == computed.ConicGradient {
		if d, err := parseDim(c); err == nil && (d.Type() == typeAngle || d.Type() == typePercent) ||
			c.Kind == Number && c.Num == 0 {
			return nil
		}
		return fmt.Errorf("expected an angle or a percentage, found %q", c.String())
	}
	return lengthPercent(c)
}

// prelude checks a gradient's first part, before its stops.
func prelude(kind computed.GradientKind, v []Component) error {
	switch kind {
	case computed.ConicGradient:
		return conicPrelude(v)
	case computed.RadialGradient:
		return radialPrelude(v)
	case computed.LinearGradient:
		// a direction, as below
	}
	return direction(v)
}

// conicPrelude checks "from <angle>" and "at <position>", either or both.
func conicPrelude(v []Component) error {
	if len(v) == 0 {
		return fmt.Errorf("empty")
	}
	if isWord(v[0], "from") {
		if len(v) < 2 {
			return fmt.Errorf("from needs an angle")
		}
		if _, err := angle(v[1]); err != nil {
			return err
		}
		v = v[2:]
	}
	return atPosition(v)
}

// radialPrelude checks a shape, circle or ellipse, a size keyword and
// "at <position>", in that order, any of them. An explicit size is one
// length, for a circle, or two lengths or percentages, for an ellipse.
func radialPrelude(v []Component) error {
	if len(v) == 0 {
		return fmt.Errorf("empty")
	}
	shape, size := "", false
	var sizes []Component
	for len(v) > 0 && !isWord(v[0], "at") {
		switch {
		case shape == "" && isWord(v[0], "circle", kwEllipse):
			shape = strings.ToLower(v[0].Text)
			v = v[1:]
		case !size && isWord(v[0], "closest-side", "closest-corner", "farthest-side", "farthest-corner"):
			size = true
			v = v[1:]
		case !size && sizeLP(v[0]) == nil:
			size = true
			n := radialSizes(v)
			sizes = v[:n]
			v = v[n:]
		default:
			return fmt.Errorf("expected a shape or a size, found %q", v[0].String())
		}
	}
	if err := radialSizeFits(shape, sizes); err != nil {
		return err
	}
	return atPosition(v)
}

// radialSizeFits checks an explicit size against the shape it sizes: one
// length makes a circle, two lengths or percentages an ellipse.
func radialSizeFits(shape string, sizes []Component) error {
	switch {
	case len(sizes) == 1 && shape == kwEllipse:
		return fmt.Errorf("an ellipse takes two sizes")
	case len(sizes) == 1 && isPercentSize(sizes[0]):
		return fmt.Errorf("a circle's size is a length, not a percentage")
	case len(sizes) == 2 && shape == kwCircle:
		return fmt.Errorf("a circle takes one size")
	}
	return nil
}

// isPercentSize reports a size given as a percentage, alone or in a math
// function.
func isPercentSize(c Component) bool {
	if c.Kind == Percentage {
		return true
	}
	d, err := dimOf(c)
	return err == nil && (d.Type() == typePercent || d.HasPercent())
}

// radialSizes is how many sizes a radial gradient's explicit size takes
// at the start of v: two lengths or percentages, else one length.
func radialSizes(v []Component) int {
	if len(v) >= 2 && sizeLP(v[1]) == nil {
		return 2
	}
	return 1
}

// atPosition checks what may end a prelude: nothing, or "at" and a
// position.
func atPosition(v []Component) error {
	if len(v) == 0 {
		return nil
	}
	if !isWord(v[0], "at") || len(v) < 2 {
		return fmt.Errorf("expected at and a position")
	}
	return checkPosition(v[1:])
}

// imageTerm is a url(), a gradient or a cross-fade().
//
//nolint:gochecknoglobals // a grammar term, built once
var imageTerm = either(urlTerm, gradientTerm, crossFadeTerm, imageFunctionTerm)

// direction checks a gradient's direction: an angle, or "to" with a side
// or a corner.
func direction(v []Component) error {
	if len(v) == 1 {
		_, err := angle(v[0])
		return err
	}
	if len(v) < 2 || len(v) > 3 || !isWord(v[0], "to") {
		return fmt.Errorf("expected an angle or to a side")
	}
	x, y := 0, 0
	for _, c := range v[1:] {
		switch {
		case isWord(c, kwLeft, kwRight) && x == 0:
			x = 1
		case isWord(c, kwTop, kwBottom) && y == 0:
			y = 1
		default:
			return fmt.Errorf("expected to a side or a corner, found %q", c.String())
		}
	}
	return nil
}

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
	cur := colourOfLinear(x.c.Color).sRGB()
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

// toward is "to" sides as an angle, or a corner, whose angle the box's
// shape sets.
func toward(v []Component) ([2]int8, float32) {
	var c [2]int8
	for _, w := range v {
		switch strings.ToLower(w.Text) {
		case kwLeft:
			c[0] = -1
		case kwRight:
			c[0] = 1
		case kwTop:
			c[1] = -1
		case kwBottom:
			c[1] = 1
		}
	}
	if c[0] != 0 && c[1] != 0 {
		return c, 0
	}
	switch {
	case c[0] > 0:
		return [2]int8{}, 90
	case c[0] < 0:
		return [2]int8{}, 270
	case c[1] < 0:
		return [2]int8{}, 0
	}
	return [2]int8{}, 180
}

// backgroundImage is background-image's url() or gradient.
func backgroundImage(x *ctx, v []Component) computed.Image {
	var img computed.Image
	if len(v) > 0 {
		if _, ok := gradientKind(v[0]); ok {
			img.Gradient = x.gradient(v[0])
		}
		if x != nil && isCrossFade(v[0]) {
			img.Fades = x.fades(v[0])
		}
		if x != nil && isImageFunction(v[0]) {
			x.imageOf(v[0], &img)
		}
	}
	if img.Gradient == nil && img.Source == "" {
		img.Source = imageSource(x, v)
	}
	if x != nil {
		img.Text = x.imageText(v)
	}
	return img
}
