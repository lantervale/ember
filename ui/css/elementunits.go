package css

import (
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
)

// length is c, a length-percentage or a sizing keyword, on the element: read
// with nothing of it, then resolved in its units.
func (x *ctx) length(c Component) computed.Length {
	s, _ := readLength(c)

	return x.resolveLength(s)
}

// units are what d's relative units stand for on the element.
func (x *ctx) units(d *Dim) *Units {
	u := &x.u
	u.Em, u.Rem = float64(x.em), float64(x.rem)
	u.Random = x
	if d.RelMask() == 0 {
		return u
	}
	if x.env != nil {
		x.env.used |= d.RelMask()
	}
	if x.env != nil && d.RelMask()&viewportUnits != 0 {
		x.env.readViewport(x.node)
		x.perNode = true
	}
	for i := range relUnits {
		if d.RelMask()&(1<<i) != 0 {
			u.Rel[i] = float64(x.unit(i))
		}
	}
	return u
}

// unit is what one of u stands for on the element: a unit of the font in
// the element's own, or its parent's while its font-size is being read
// (lh its parent's line height while its line-height is), a root unit in
// the root's, a viewport unit in the viewport.
func (x *ctx) unit(u relUnit) float32 {
	if u >= unitCqw {
		x.perNode = true
		return x.env.containerUnit(x.node, x.self, u) / 100
	}
	if u >= unitVw {
		w, h := x.env.viewport()
		return [...]float32{w, h, min(w, h), max(w, h)}[u-unitVw] / 100
	}
	st, sized, lined := x.c, x.sized, x.lined
	if u >= unitRex {
		u -= unitRex
		if root := x.env.rootStyle(); root != nil && !x.root {
			st, sized, lined = root, true, true
		}
	}
	if !sized || u == unitLh && !lined {
		st = x.parent
	}
	in := x.env.fontUnits(st.Font)
	switch u {
	case unitEx:
		return in.Ex
	case unitCh:
		return in.Ch
	case unitCap:
		return in.Cap
	case unitIc:
		return in.Ic
	case unitLh, unitRex, unitRch, unitRcap, unitRic, unitRlh, unitVw, unitVh, unitVmin, unitVmax, unitCqw, unitCqh,
		unitCqmin, unitCqmax, relUnits:
	}
	switch lh := st.LineHeight; {
	case lh.Normal:
		return in.Line
	case lh.Factor != 0:
		return lh.Factor * st.Font.Size
	default:
		return lh.Px
	}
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

// absolute is d with the element's font-relative units worked out.
// Absolute is absolute for the colour tree, which works a channel's math
// out in the element's units (values.ElementUnits).
func (x *ctx) Absolute(d Dim) Dim { return x.absolute(d) }

func (x *ctx) absolute(d Dim) Dim {
	return d.Absolute(x.units(&d))
}

// linear is the colour c, currentcolor in it standing for cur.
func linear(c Component, cur color.Color) color.Color {
	return linearWith(c, cur, nil)
}

// linearWith is linear, a channel's math worked out in units when given.
func linearWith(c Component, cur color.Color, units elementUnits) color.Color {
	var s Color
	if c.Kind == Function {
		in := sRGBOf(cur)
		s, _ = colourIn(c, &in, units)
	} else {
		s, _ = parseColor(c)
	}

	return linearOf(colour{Ch: [3]float64{s.R, s.G, s.B}, Alpha: s.A})
}

// fontRelative reports whether a length in unit measures the parent's font.
func fontRelative(unit string) bool {
	switch u, ok := relativeUnits[unit]; {
	case unit == "em":
		return true
	case !ok:
		return false
	default:
		return u == unitEx || u == unitCh || u == unitCap || u == unitIc || u == unitLh
	}
}

// keywordSize is the size of font-size's keyword k, in the default
// monospace font's table where mono is set.
func (x *ctx) keywordSize(k int8, mono bool) float32 {
	if mono {
		return monospaceSizes[k-1]
	}
	return fontSizes[k-1]
}

// monospace reports whether f is drawn in a browser's default monospace
// font: its family is monospace alone, under a browser's sheets.
func (x *ctx) monospace(f *computed.Font) bool {
	return x.env.browser && len(f.Family) == 1 && strings.EqualFold(f.Family[0], "monospace")
}

// monospaced scales the font's size where it goes into or out of a
// browser's default monospace font, from 16px to 13px and back, as
// Chrome's FontBuilder does, but where it is absolute: a keyword's is
// that of its table.
func (x *ctx) monospaced() {
	parent := x.parent.Font
	if x.root {
		parent = x.env.initialStyle().Font
	}
	mono := x.monospace(&x.c.Font)
	if x.c.Font.Absolute || mono == x.monospace(&parent) {
		return
	}
	x.c.OwnText()
	f := &x.c.Font
	switch {
	case f.Keyword > 0:
		f.Size = x.keywordSize(f.Keyword, mono)
	case mono:
		f.Size *= monospaceSizes[3] / fontSizes[3]
	default:
		f.Size *= fontSizes[3] / monospaceSizes[3]
	}
}
