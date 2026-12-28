package cascade

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The sizes of font-size's keywords, Font.Keyword counting from 1: a browser's
// for text in its default monospace font (decision 0259) and for the rest.
//
//nolint:gochecknoglobals // lookup tables
var (
	fontSizes      = [...]float32{9, 10, 13, 16, 18, 24, 32, 48}
	monospaceSizes = [...]float32{9, 10, 12, 13, 16, 20, 26, 39}
)

// Units are what d's relative units stand for on the element.
func (x *ctx) Units(d *values.Dim) *values.Units {
	u := &x.u
	u.Em, u.Rem = float64(x.em), float64(x.rem)
	u.Random = x
	if d.RelMask() == 0 {
		return u
	}
	if x.env != nil {
		x.env.used |= d.RelMask()
	}
	if x.env != nil && d.RelMask()&values.ViewportUnits != 0 {
		x.env.readViewport(x.node)
		x.perNode = true
	}
	for i := range values.RelUnits {
		if d.RelMask()&(1<<i) != 0 {
			u.Rel[i] = float64(x.unit(i))
		}
	}
	return u
}

// unit is what one of u stands for on the element: a unit of the font in
// the element's own, or its parent's while its font-size is being read
// (lh its parent's line height while its line-height is), a root unit in
// the root's, a viewport unit in the viewport, along the element's own lines
// for vi and across them for vb.
func (x *ctx) unit(u values.RelUnit) float32 {
	if u >= values.UnitCqw {
		x.perNode = true
		return x.env.containerUnit(x.node, x.self, u) / 100
	}
	if u >= values.UnitVw {
		w, h := x.env.viewport(x.node)
		inline, block := w, h
		if x.flow.Mode.Vertical() {
			inline, block = h, w
		}
		return [...]float32{w, h, min(w, h), max(w, h), inline, block}[u-values.UnitVw] / 100
	}
	st, sized, lined := x.c, x.sized, x.lined
	if u >= values.UnitRex {
		u -= values.UnitRex
		if root := x.env.rootStyle(); root != nil && !x.root {
			st, sized, lined = root, true, true
		}
	}
	if !sized || u == values.UnitLh && !lined {
		st = x.parent
	}
	in := x.env.fontUnits(st.Font)
	switch u {
	case values.UnitEx:
		return in.Ex
	case values.UnitCh:
		return in.Ch
	case values.UnitCap:
		return in.Cap
	case values.UnitIc:
		return in.Ic
	case values.UnitLh, values.UnitRex, values.UnitRch, values.UnitRcap, values.UnitRic, values.UnitRlh, values.UnitVw,
		values.UnitVh, values.UnitVmin, values.UnitVmax, values.UnitVi, values.UnitVb, values.UnitCqw, values.UnitCqh,
		values.UnitCqmin, values.UnitCqmax, values.RelUnits:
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

// Absolute is absolute for the colour tree, which works a channel's math out in
// the element's units (values.ElementUnits).
func (x *ctx) Absolute(d values.Dim) values.Dim { return x.absolute(d) }

// absolute is d with the element's font-relative units worked out.
func (x *ctx) absolute(d values.Dim) values.Dim {
	return d.Absolute(x.Units(&d))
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

// fontRatio is metric over the size of the element's font.
func (x *ctx) fontRatio(metric computed.FontMetric) float32 {
	size := x.c.Font.Size
	if size <= 0 {
		return 0
	}
	units := x.env.fontUnits(x.c.Font)
	measure := map[computed.FontMetric]float32{
		computed.ExHeight:  units.Ex,
		computed.CapHeight: units.Cap,
		computed.ChWidth:   units.Ch,
		computed.IcWidth:   units.Ic,
		computed.IcHeight:  units.Ic,
	}[metric]

	return measure / size
}
