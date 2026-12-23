package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const kwClosestCorner = "closest-corner"

// imageKind is which kind of image a specifiedImage is.
type imageKind uint8

const (
	imgNone imageKind = iota
	// imgAddress is a url(), by its address as written.
	imgAddress
	imgGradient
	// imgFade is a cross-fade().
	imgFade
	// imgFunction is image().
	imgFunction
	// imgColour is a colour where an image goes: a picture of a
	// cross-fade().
	imgColour
)

// specifiedImage is an image read with nothing of the element: none, a
// url() by its address as written, a gradient, a cross-fade(), an image(),
// or, as a picture of a cross-fade(), a colour. written is the value as
// written, which its getComputedStyle text is still written from on the
// element.
type specifiedImage struct {
	kind     imageKind
	address  string
	gradient *specifiedGradient
	fades    []specifiedFade
	function *specifiedImageFn
	colour   specifiedColour
	// dark is the image read in the dark scheme, where light-dark() or a
	// system colour makes it another; nil where the scheme changes nothing.
	dark *specifiedImage
}

// specifiedGradient is a gradient read with nothing of the element: its
// kind, its first part, its colour interpolation method and its stops.
type specifiedGradient struct {
	kind computed.GradientKind
	// sizes are a radial gradient's explicit size, one length for a
	// circle or two for an ellipse, kept for the text; drawn as the
	// farthest corner (10-missing).
	sizes []specifiedLength
	// angle is a linear gradient's angle or a conic one's from angle, set
	// when one is written; a number written there is 0.
	angle  *Dim
	angled bool
	// toward is a linear gradient's "to" side or corner when one is
	// written: the corner, or the side's angle.
	toward    bool
	corner    [2]int8
	sideAngle float32
	// circle and size are a radial gradient's shape and extent.
	circle bool
	size   computed.RadialSize
	// at is a conic or radial gradient's centre, nil for the middle.
	at     *specifiedPosition
	method *interpolation
	legacy bool
	stops  []specifiedStop
}

// specifiedStop is a colour stop: its colour and, when placed, where it
// stands, a conic gradient's as the angle or percentage of a turn written;
// or a transition hint, a position alone between two stops, which the text
// keeps and the drawing leaves out (10-missing).
type specifiedStop struct {
	colour specifiedColour
	at     specifiedLength
	turn   *Dim
	placed bool
	hint   bool
}

// specifiedFade is one picture of a cross-fade(): the picture and its
// share of the whole, when one is written.
type specifiedFade struct {
	picture specifiedImage
	share   *Dim
}

// specifiedImageFn is image() read: its direction tag, its
// picture's address as written and its colour, each where it is.
type specifiedImageFn struct {
	tag     string
	address string
	colour  specifiedColour
	hasSrc  bool
	hasFill bool
}

// readImage reads one layer of an image longhand with nothing of the
// element: none, a url(), a gradient, a cross-fade() or an image(), its
// light-dark() and system colours resolved in the light scheme, as the
// token path rewrote a coloured longhand's value before it was set
// (inScheme), and read once more in the dark scheme where that makes it
// another (dark), for the element to take its scheme's. A value that is
// none of them reads as nothing, which the grammar's check never passes.
func readImage(v []Component) (specifiedImage, bool) {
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
	s.dark = &schemed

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
func readImageAsWritten(v []Component) (specifiedImage, bool) {
	if len(v) == 0 {
		return specifiedImage{}, false
	}
	first := v[0]
	var s specifiedImage
	switch {
	case isWord(first, kwNone):
		s.kind = imgNone
	case isCrossFade(first):
		s.kind = imgFade
		s.fades = readFades(first)
	case isImageFunction(first):
		s.kind = imgFunction
		s.function = readImageFunction(first)
	case urlTerm(first) == nil:
		s.kind = imgAddress
		s.address = addressOf(first)
	default:
		kind, isGradient := gradientKind(first)
		if !isGradient {
			return specifiedImage{}, false
		}
		s.kind = imgGradient
		s.gradient = readGradient(kind, first)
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
func readGradient(kind computed.GradientKind, c Component) *specifiedGradient {
	g := &specifiedGradient{kind: kind}
	parts := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	own, method, _ := splitMethod(parts[0])
	g.method = method
	switch {
	case method != nil && len(own) == 0:
		parts = parts[1:]
	case prelude(kind, own) == nil:
		g.readPrelude(own)
		parts = parts[1:]
	}
	g.legacy = legacyStops(parts)
	for _, p := range parts {
		if len(p) == 1 && colorTerm(p[0]) != nil {
			hint := specifiedStop{hint: true, placed: true}
			hint.readPosition(kind, p[0])
			g.stops = append(g.stops, hint)
			continue
		}
		colour, _ := readColourValue(false)(p[0])
		if len(p) == 1 {
			g.stops = append(g.stops, specifiedStop{colour: colour})
		}
		for _, at := range p[1:] {
			stop := specifiedStop{colour: colour, placed: true}
			stop.readPosition(kind, at)
			g.stops = append(g.stops, stop)
		}
	}

	return g
}

// readPrelude reads a gradient's first part into g: a linear one's angle
// or "to" side or corner, a conic one's from angle, a radial one's shape
// and extent keyword, then the centre after at.
func (g *specifiedGradient) readPrelude(d []Component) {
	switch g.kind {
	case computed.LinearGradient:
		if len(d) == 1 {
			g.readAngle(d[0])
		} else {
			g.toward = true
			g.corner, g.sideAngle = toward(d[1:])
		}
		return
	case computed.ConicGradient:
		if isWord(d[0], "from") {
			g.readAngle(d[1])
			d = d[2:]
		}
	case computed.RadialGradient:
		for len(d) > 0 && !isWord(d[0], "at") {
			switch strings.ToLower(d[0].Text) {
			case kwCircle:
				g.circle = true
			case kwClosestSide:
				g.size = computed.ClosestSide
			case kwClosestCorner:
				g.size = computed.ClosestCorner
			case kwFarthestSide:
				g.size = computed.FarthestSide
			}
			if sizeLP(d[0]) == nil {
				n := radialSizes(d)
				for _, size := range d[:n] {
					l, _ := readLength(size)
					g.sizes = append(g.sizes, l)
				}
				d = d[n:]
				continue
			}
			d = d[1:]
		}
	}
	if len(d) > 1 && isWord(d[0], "at") {
		at, _ := readPosition(d[1:])
		g.at = &at
	}
}

// readAngle reads an angle written in a gradient's first part; a number
// there is 0.
func (g *specifiedGradient) readAngle(c Component) {
	g.angled = true
	if c.Kind == Number {
		return
	}
	g.angle = dimOfComponent(c)
}

// dimOfComponent is c's maths, behind a pointer; what does not read is the
// zero maths, as it is on the element.
func dimOfComponent(c Component) *Dim {
	d, _ := parseDim(c)
	kept := new(Dim)
	*kept = d

	return kept
}

// readPosition reads a stop's position: a conic gradient's angle or
// percentage of a turn kept whole, another's length or percentage.
func (s *specifiedStop) readPosition(kind computed.GradientKind, c Component) {
	if kind == computed.ConicGradient {
		s.turn = dimOfComponent(c)
		return
	}
	s.at, _ = readLength(c)
}

// readFades reads cross-fade()'s pictures, each with its share where one
// is written; nil where a part is not a picture.
func readFades(c Component) []specifiedFade {
	parts := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	out := make([]specifiedFade, 0, len(parts))
	for _, part := range parts {
		picture, share, err := fadePart(part)
		if err != nil {
			return nil
		}
		f := specifiedFade{picture: readFadePicture(picture)}
		if share != nil {
			f.share = dimOfComponent(*share)
		}
		out = append(out, f)
	}

	return out
}

// readFadePicture reads one picture of a cross-fade(): an image(), a
// gradient, a url() or a colour.
func readFadePicture(c Component) specifiedImage {
	var s specifiedImage
	switch {
	case isImageFunction(c):
		s.kind = imgFunction
		s.function = readImageFunction(c)
	case urlTerm(c) == nil:
		s.kind = imgAddress
		s.address = addressOf(c)
	default:
		if kind, isGradient := gradientKind(c); isGradient {
			s.kind = imgGradient
			s.gradient = readGradient(kind, c)
			return s
		}
		s.kind = imgColour
		s.colour, _ = readColourValue(false)(c)
	}

	return s
}

// readImageFunction reads image(): its tag, its picture's address as
// written and its colour; nil where its arguments are not image()'s.
func readImageFunction(c Component) *specifiedImageFn {
	fn, err := imageParts(c)
	if err != nil {
		return nil
	}
	out := &specifiedImageFn{tag: fn.tag, hasSrc: fn.hasSrc, hasFill: fn.hasFill}
	if fn.hasSrc {
		out.address = addressOf(*fn.src)
	}
	if fn.hasFill {
		out.colour, _ = readColourValue(false)(*fn.colour)
	}

	return out
}
