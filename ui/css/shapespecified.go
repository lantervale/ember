package css

import (
	"slices"
	"strings"
)

const fnShape = "shape"

var (
	_ = specifiedForm(propClipPath, shapesSpecified(propClipPath))
	_ = specifiedForm(propOffsetPath, shapesSpecified(propOffsetPath))
	_ = specifiedForm(propShapeOutside, shapesSpecified(propShapeOutside))
)

// shapesSpecified is a property holding basic shapes as the CSSOM
// serializes it, as Chrome does: each shape() canonical, the rest as
// written.
func shapesSpecified(property string) func(v []Component) string {
	return func(v []Component) string {
		if !slices.ContainsFunc(v, isShapeFunction) {
			return specifiedText(property, v)
		}
		words := make([]string, 0, len(v))
		for _, c := range items(v) {
			if isShapeFunction(c) {
				words = append(words, shapeSpecified(property, c.Args))
				continue
			}
			words = append(words, specifiedComponent(property, c))
		}
		return strings.Join(words, " ")
	}
}

func isShapeFunction(c Component) bool {
	return c.Kind == Function && strings.EqualFold(c.Text, fnShape)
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
