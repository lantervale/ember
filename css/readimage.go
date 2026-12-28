package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

const kwClosestCorner = "closest-corner"

// readImage reads one layer of an image longhand with nothing of the
// element: none, a url(), a gradient, a cross-fade(), an image() or an
// image-set(), its
// light-dark() and system colours resolved in the light scheme, as the
// token path rewrote a coloured longhand's value before it was set
// (inScheme), and read once more in the dark scheme where that makes it
// another (dark), for the element to take its scheme's. A value that is
// none of them reads as nothing, which the grammar's check never passes.
func readImage(v []Component) (values.Image, bool) {
	light := inScheme(v, false)
	s, ok := readImageAsWritten(light)
	if !ok {
		return s, false
	}
	dark := inScheme(v, true)
	if sameComponents(dark, light) {
		return s, true
	}
	schemed, _ := readImageAsWritten(dark)
	s.Dark = &schemed

	return s, true
}

// sameComponents reports whether a and b are one value: the same slice,
// or both empty.
func sameComponents(a, b []Component) bool {
	if len(a) != len(b) {
		return false
	}

	return len(a) == 0 || &a[0] == &b[0]
}

// readImageAsWritten is readImage of a value as written: its light-dark()
// and system colours resolved in one scheme already (inScheme), or left as
// they are for a longhand the token path never rewrote.
func readImageAsWritten(v []Component) (values.Image, bool) {
	if len(v) == 0 {
		return values.Image{}, false
	}
	first := v[0]
	var s values.Image
	switch {
	case isWord(first, kwNone):
		s.Kind = values.ImageNone
	case isCrossFade(first):
		s.Kind = values.ImageFade
		s.Fades = readFades(first)
	case isImageFunction(first):
		s.Kind = values.ImageFunction
		s.Function = readImageFunction(first)
	case isImageSet(first):
		s.Kind = values.ImageSet
		s.Choices = readImageSet(first)
	case isFilterImage(first):
		s.Kind = values.ImageFiltered
		s.Filtered = readFilterImage(first)
	case urlTerm(first) == nil:
		s.Kind = values.ImageAddress
		s.Address = addressOf(first)
		s.Modifiers = modifiersOf(first)
		s.Request = requestOf(first)
	default:
		kind, isGradient := gradientKind(first)
		if !isGradient {
			return values.Image{}, false
		}
		s.Kind = values.ImageGradient
		s.Gradient = readGradient(kind, first)
	}

	return s, true
}

// addressOf is the address a url() holds as written: its token's, or its
// first argument's where it is written as a function; a string's is the
// string.
func addressOf(c Component) string {
	if c.Kind == URL || c.Kind == String {
		return c.Text
	}
	args := items(c.Args)
	if c.Kind == Function && len(args) > 0 {
		return args[0].Text
	}

	return ""
}

// readGradient reads the gradient c of kind: its first part when it has
// one, its method and its stops, a transition hint between two stops left
// out, a stop with two positions counted as two.
func readGradient(kind computed.GradientKind, c Component) *values.Gradient {
	g := &values.Gradient{Kind: kind, Repeating: gradientRepeats(c)}
	parts := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	own, method, _ := splitMethod(parts[0])
	g.Method = method
	switch {
	case method != nil && len(own) == 0:
		parts = parts[1:]
	case prelude(kind, own) == nil:
		readPrelude(g, own)
		parts = parts[1:]
	}
	g.Legacy = legacyStops(parts)
	for _, p := range parts {
		if len(p) == 1 && colorTerm(p[0]) != nil {
			hint := values.Stop{Hint: true, Placed: true}
			readStopAt(&hint, kind, p[0])
			g.Stops = append(g.Stops, hint)
			continue
		}
		colour, _ := readColourValue(false)(p[0])
		if len(p) == 1 {
			g.Stops = append(g.Stops, values.Stop{Colour: colour})
		}
		for _, at := range p[1:] {
			stop := values.Stop{Colour: colour, Placed: true}
			readStopAt(&stop, kind, at)
			g.Stops = append(g.Stops, stop)
		}
	}

	return g
}

// readPrelude reads a gradient's first part into g: a linear one's angle
// or "to" side or corner, a conic one's from angle, a radial one's shape
// and extent keyword, then the centre after at.
func readPrelude(g *values.Gradient, d []Component) {
	switch g.Kind {
	case computed.LinearGradient:
		if len(d) == 1 {
			readGradientAngle(g, d[0])
		} else {
			g.Corner, g.SideAngle = toward(d[1:])
			downward := g.Corner == [2]int8{} && g.SideAngle == 180
			g.Toward = !downward
			if downward {
				g.SideAngle = 0
			}
		}
		return
	case computed.ConicGradient:
		if isWord(d[0], "from") {
			readGradientAngle(g, d[1])
			d = d[2:]
		}
	case computed.RadialGradient:
		for len(d) > 0 && !isWord(d[0], "at") {
			switch strings.ToLower(d[0].Text) {
			case kwCircle:
				g.Circle = true
			case kwClosestSide:
				g.Size = computed.ClosestSide
			case kwClosestCorner:
				g.Size = computed.ClosestCorner
			case kwFarthestSide:
				g.Size = computed.FarthestSide
			}
			if sizeLP(d[0]) == nil {
				n := radialSizes(d)
				for _, size := range d[:n] {
					l, _ := readLength(size)
					g.Sizes = append(g.Sizes, l)
				}
				d = d[n:]
				continue
			}
			d = d[1:]
		}
	}
	if len(d) > 1 && isWord(d[0], "at") {
		at, _ := readPosition(d[1:])
		g.At = &at
	}
}

// readGradientAngle reads an angle written in a gradient's first part; a number
// there is 0.
func readGradientAngle(g *values.Gradient, c Component) {
	g.Angled = true
	if c.Kind == Number {
		return
	}
	g.Angle = dimOfComponent(c)
}

// dimOfComponent is c's maths, behind a pointer; what does not read is the
// zero maths, as it is on the element.
func dimOfComponent(c Component) *Dim {
	d, _ := parseDim(c)
	kept := new(Dim)
	*kept = d

	return kept
}

// readStopAt reads a stop's position: a conic gradient's angle or
// percentage of a turn kept whole, another's length or percentage.
func readStopAt(s *values.Stop, kind computed.GradientKind, c Component) {
	if kind == computed.ConicGradient {
		s.Turn = dimOfComponent(c)
		return
	}
	s.At, _ = readLength(c)
}

// readFades reads cross-fade()'s pictures, each with its share where one
// is written; nil where a part is not a picture.
func readFades(c Component) []values.Fade {
	parts := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	out := make([]values.Fade, 0, len(parts))
	for _, part := range parts {
		picture, share, err := fadePart(part)
		if err != nil {
			return nil
		}
		f := values.Fade{Picture: readFadePicture(picture)}
		if share != nil {
			f.Share = dimOfComponent(*share)
		}
		out = append(out, f)
	}

	return out
}

// readFadePicture reads one picture of a cross-fade(): an image(), a
// gradient, a url() or a colour.
func readFadePicture(c Component) values.Image {
	var s values.Image
	switch {
	case isImageFunction(c):
		s.Kind = values.ImageFunction
		s.Function = readImageFunction(c)
	case urlTerm(c) == nil:
		s.Kind = values.ImageAddress
		s.Address = addressOf(c)
		s.Modifiers = modifiersOf(c)
		s.Request = requestOf(c)
	default:
		if kind, isGradient := gradientKind(c); isGradient {
			s.Kind = values.ImageGradient
			s.Gradient = readGradient(kind, c)
			return s
		}
		s.Kind = values.ImageColour
		s.Colour, _ = readColourValue(false)(c)
	}

	return s
}

// readImageFunction reads image(): its tag, its picture's address as
// written and its colour; nil where its arguments are not image()'s.
func readImageFunction(c Component) *values.ImageFn {
	fn, err := imageParts(c)
	if err != nil {
		return nil
	}
	out := &values.ImageFn{Tag: fn.tag, HasSrc: fn.hasSrc, HasFill: fn.hasFill}
	if fn.hasSrc {
		out.Address = addressOf(*fn.src)
		out.Modifiers = modifiersOf(*fn.src)
		out.Request = requestOf(*fn.src)
	}
	if fn.hasFill {
		out.Colour, _ = readColourValue(false)(*fn.colour)
	}

	return out
}
