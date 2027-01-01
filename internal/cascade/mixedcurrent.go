package cascade

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// A style holds a color-mix(), a relative colour or a gradient of currentcolor worked out.
// So the longhands that read the element's colour that way are noted as they are settled
// (Computed.MixesCurrent), and only an element that has one, and shows another colour than
// its style's, has them worked out again: where that colour moves, at each frame.

// mixing are the longhands that may read the element's colour in an expression. color's is
// that of the parent.
//
//nolint:gochecknoglobals // the longhands' names
var mixing = strings.Fields(`
	color
	background-color
	background-image
	border-top-color
	border-right-color
	border-bottom-color
	border-left-color
	border-image-source
	outline-color
	text-decoration-color
	-webkit-text-stroke-color
	-webkit-text-fill-color
	caret-color
	accent-color
	column-rule-color
	row-rule-color
	text-emphasis-color
	list-style-image
	mask-image
	mask-border-source
	box-shadow
	text-shadow
	filter
	backdrop-filter
	scrollbar-color
	content
	fill
	stroke
`)

// mixBits are the bits of the longhands of mixing in Computed.MixesCurrent, by their place in
// longhands, zero for the others; mixesInherited those of the inherited ones, and
// mixesColour that of color.
//
//nolint:gochecknoglobals // derived from the properties
var mixBits, mixesInherited, mixesColour = func() ([]uint32, uint32, uint32) {
	bits := make([]uint32, len(properties.Order))
	inherited := uint32(0)
	for i, name := range mixing {
		at := properties.Index[name]
		bits[at] = 1 << i
		if properties.Known[name].Inherited {
			inherited |= bits[at]
		}
	}

	return bits, inherited, bits[colorIndex]
}()

// noteMixed notes whether l, just settled, read the element's colour in an expression.
func (x *ctx) noteMixed(l *longhand) {
	bit := mixBits[l.at]
	x.c.MixesCurrent &^= bit
	if x.asked {
		x.c.MixesCurrent |= bit
		x.asked = false
	}
}

// frame is a keyframe's declarations, over the custom properties the element shows where
// its animations set them, moving, and over what of its font they are worked out under
// (keyframefont.go).
type frame struct {
	decls  []*rules.Declaration
	moving bool
	font   []override
}

// over is p, for f's declarations on n.
func (f *frame) over(n *dom.Node, p probing) probing {
	if f.moving {
		p.customs = &dom.Data(n).Style.Customs
	}
	if len(f.font) > 0 {
		p.over = func(*dom.Node) []override { return f.font }
	}

	return p
}

// tint is a colour an element shows, now, in place of the one its style has, own.
type tint struct {
	now, own color.Color
}

// composing has the pictures composed until the function it gives is called take the colour
// of the element's own style. The table of composed pictures is the program's, and small: a
// new one at each frame of a fade would push out those of other elements.
func (x *ctx) composing() func() {
	shown, asked := x.c.Color, x.asked
	if x.tint != nil {
		x.c.Color = x.tint.own
	}

	return func() { x.c.Color, x.asked = shown, asked }
}

// mixedIn is n's style with the declarations of f over its own, nil for none, worked out
// where the element's colour is c, or its own by its parent's now for a nil c. What it
// inherits is what its parent shows.
func (t *Transitions) mixedIn(n *dom.Node, f *frame, c *color.Color) *computed.Computed {
	t.mixed++
	p := probing{
		off:   t.off,
		env:   &t.env,
		vars:  &t.vars,
		shown: true,
	}
	if c != nil {
		p.tint = &tint{now: *c, own: dom.Data(n).Style.Color}
	}
	if f != nil {
		return t.probeWith(n, f.decls, f.over(n, p))
	}

	p.customs = &dom.Data(n).Style.Customs
	p.over = func(on *dom.Node) []override { return t.standing(on, c) }

	return t.probeWith(n, nil, p)
}

// standing is what the animations and the transitions of n set on its style now, its colour
// being c, nil for its own.
func (t *Transitions) standing(n *dom.Node, c *color.Color) []override {
	over := slices.Clone(t.overrides(n))
	for i, o := range over {
		if o.custom == "" && o.index >= 0 {
			over[i].src = t.endIn(n, o.index, o.src, o.ofSrc, c)
			over[i].to = t.endIn(n, o.index, o.to, o.ofTo, c)
		}
	}
	a := t.nodes[n]
	if a == nil {
		return over
	}
	for i, r := range a.runs {
		if longhands[i].prop.anim.kind != painted {
			over = append(over, r.override(i))
		}
	}

	return over
}

// endIn is end, the style of the keyframe f for the longhand at index on n, worked out again
// in the colour c where the longhand reads the colour in an expression there: end itself where
// it does not, and for a nil f or c.
func (t *Transitions) endIn(n *dom.Node, index int, end *computed.Computed, f *frame,
	c *color.Color) *computed.Computed {
	if end == nil || f == nil || c == nil || end.MixesCurrent&mixBits[index] == 0 {
		return end
	}

	return t.mixedIn(n, f, c)
}

// mixAgain has a's shown style show, in its colour now, what n's style has of the element's
// colour in an expression.
func (t *Transitions) mixAgain(n *dom.Node, a *nodeAnim) {
	mixed := a.shown.MixesCurrent &^ mixesColour
	if mixed == 0 || a.shown.Color == dom.Data(n).Style.Color {
		return
	}

	again := t.mixedIn(n, nil, &a.shown.Color)
	for i, bit := range mixBits {
		if mixed&bit != 0 {
			longhands[i].prop.inherit(a.shown, again)
		}
	}
	// a line under the text is of its fill, which may be one of them
	followCurrent(a.shown, a.shown.Color)
}
