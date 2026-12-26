package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

const fnShape = "shape"

var (
	_ = specifiedForm(computed.PropClipPath, shapesSpecified(computed.PropClipPath))
	_ = specifiedForm(computed.PropOffsetPath, shapesSpecified(computed.PropOffsetPath))
	_ = specifiedForm(computed.PropShapeOutside, shapesSpecified(computed.PropShapeOutside))
)

// shapesSpecified is a property holding basic shapes as the CSSOM
// serializes it, as Chrome does: each shape(), circle(), ellipse() and
// inset() canonical, the rest as written.
func shapesSpecified(property string) func(v []Component) string {
	return func(v []Component) string {
		if !slices.ContainsFunc(v, isCanonicalShape) {
			return specifiedText(property, v)
		}
		words := make([]string, 0, len(v))
		for _, c := range items(v) {
			words = append(words, basicShapeSpecified(property, c))
		}
		return strings.Join(words, " ")
	}
}

func isCanonicalShape(c Component) bool {
	canonical := []string{fnShape, kwCircle, kwEllipse, kwInset}
	return c.Kind == Function && slices.Contains(canonical, strings.ToLower(c.Text))
}

// basicShapeSpecified is c, a basic shape or a box, in its canonical form.
func basicShapeSpecified(property string, c Component) string {
	if !isCanonicalShape(c) {
		return specifiedComponent(property, c)
	}
	w := shapeWriter{property: property}
	name := strings.ToLower(c.Text)
	args := items(c.Args)
	switch name {
	case fnShape:
		return shapeSpecified(property, c.Args)
	case kwInset:
		return name + "(" + w.inset(args) + ")"
	}
	return name + "(" + w.centred(args) + ")"
}

// centred is a circle's or an ellipse's arguments: its radii as written,
// then its centre after at, a length alone given center below it and
// four values written across then down.
func (w shapeWriter) centred(v []Component) string {
	at := indexOfWord(v, "at")
	if at < 0 {
		return w.words(v)
	}
	text := "at " + w.centre(v[at+1:])
	if at == 0 {
		return text
	}
	return w.words(v[:at]) + " " + text
}

func (w shapeWriter) centre(v []Component) string {
	switch {
	case len(v) == 1 && v[0].Kind != Ident:
		return w.word(v[0]) + " " + kwCenter
	case len(v) == 4 && isWord(v[0], kwTop, kwBottom):
		return w.words(v[2:]) + " " + w.words(v[:2])
	}
	return w.position(v)
}

// inset is an inset's arguments, its corners' vertical radii left out
// where they are their horizontal ones.
func (w shapeWriter) inset(v []Component) string {
	round := indexOfWord(v, "round")
	if round < 0 {
		return w.words(v)
	}
	radii := splitOn(v[round+1:], isSlash)
	text := w.words(v[:round+1]) + " " + w.words(radii[0])
	if len(radii) == 2 && w.words(radii[1]) != w.words(radii[0]) {
		text += " / " + w.words(radii[1])
	}
	return text
}

// shapeSpecified is shape()'s arguments in their canonical form: nonzero
// left out, positions of keywords alone written across then down, each
// zero a length, a control point's own anchor left out, and an arc's
// small, ccw and rotation of nothing left out.
func shapeSpecified(property string, args []Component) string {
	w := shapeWriter{property: property}
	parts := splitOn(items(args), func(c Component) bool { return c.Kind == Comma })
	texts := make([]string, 0, len(parts))
	for i, part := range parts {
		if i == 0 {
			texts = append(texts, w.start(part))
			continue
		}
		texts = append(texts, w.command(part))
	}
	return fnShape + "(" + strings.Join(texts, ", ") + ")"
}

// shapeWriter writes shape()'s parts as the CSSOM serializes them.
type shapeWriter struct {
	property string
}

func (w shapeWriter) start(v []Component) string {
	if len(v) > 0 && isWord(v[0], "nonzero") {
		v = v[1:]
	}
	if len(v) > 0 && isWord(v[0], "evenodd") {
		return "evenodd " + w.start(v[1:])
	}
	if len(v) == 0 || !isWord(v[0], "from") {
		return w.words(v)
	}
	return "from " + w.position(v[1:])
}

func (w shapeWriter) command(v []Component) string {
	if len(v) < 3 {
		return w.words(v)
	}
	op := strings.ToLower(v[0].Text)
	by := isWord(v[1], "by")
	head := op + " " + strings.ToLower(v[1].Text)
	rest := v[2:]

	switch op {
	case "curve", "smooth":
		with := indexOfWord(rest, "with")
		if with < 0 {
			return head + " " + w.position(rest)
		}
		return head + " " + w.position(rest[:with]) + " with " + w.controls(rest[with+1:], by)
	case "hline", "vline":
		return head + " " + w.words(rest)
	case "arc":
		of := indexOfWord(rest, "of")
		if of < 0 {
			return head + " " + w.position(rest)
		}
		return head + " " + w.position(rest[:of]) + " of " + w.arcEnd(rest[of+1:])
	}
	return head + " " + w.position(rest)
}

// controls are a curve's or a smooth's control points, split at slashes,
// each without the anchor it takes by default: start for a command by an
// offset, origin for one to a point.
func (w shapeWriter) controls(v []Component, by bool) string {
	own := "origin"
	if by {
		own = kwStart
	}
	points := splitOn(v, isSlash)
	texts := make([]string, len(points))
	for i, point := range points {
		anchor := ""
		if n := len(point); n >= 2 && isWord(point[n-2], "from") {
			anchor = strings.ToLower(point[n-1].Text)
			point = point[:n-2]
		}
		texts[i] = w.position(point)
		if anchor != "" && anchor != own {
			texts[i] += " from " + anchor
		}
	}
	return strings.Join(texts, " / ")
}

// arcEnd is an arc's radii, then cw, large and its rotation where they
// are not the default.
func (w shapeWriter) arcEnd(v []Component) string {
	var radii []string
	cw := false
	large := false
	rotate := ""
	for i := 0; i < len(v); i++ {
		c := v[i]
		switch {
		case isWord(c, "cw"):
			cw = true
		case isWord(c, "large"):
			large = true
		case isWord(c, "ccw", "small"):
		case isWord(c, "rotate") && i+1 < len(v):
			i++
			if v[i].Num != 0 {
				rotate = w.word(v[i])
			}
		default:
			radii = append(radii, w.word(c))
		}
	}

	text := strings.Join(radii, " ")
	if cw {
		text += " cw"
	}
	if large {
		text += " large"
	}
	if rotate != "" {
		text += " rotate " + rotate
	}
	return text
}

// position is a point: keywords alone written across then down, the
// missing one center; anything else word by word.
func (w shapeWriter) position(v []Component) string {
	across, down, ok := keywordPosition(v)
	if !ok {
		return w.words(v)
	}
	return across + " " + down
}

// keywordPosition is a position of one or two keywords as its across and
// down keywords, false for any other.
func keywordPosition(v []Component) (string, string, bool) {
	if len(v) == 0 || len(v) > 2 {
		return "", "", false
	}
	across, down := kwCenter, kwCenter
	for _, c := range v {
		if c.Kind != Ident {
			return "", "", false
		}
		word := strings.ToLower(c.Text)
		switch word {
		case kwLeft, kwRight:
			across = word
		case kwTop, kwBottom:
			down = word
		case kwCenter:
		default:
			return "", "", false
		}
	}
	return across, down, true
}

func (w shapeWriter) words(v []Component) string {
	texts := make([]string, len(v))
	for i, c := range v {
		texts[i] = w.word(c)
	}
	return strings.Join(texts, " ")
}

// word is one component, a bare zero written as a length.
func (w shapeWriter) word(c Component) string {
	if c.Kind == Number && c.Num == 0 {
		return zeroPx
	}
	return specifiedComponent(w.property, c)
}

func indexOfWord(v []Component, word string) int {
	for i, c := range v {
		if isWord(c, word) {
			return i
		}
	}
	return -1
}
