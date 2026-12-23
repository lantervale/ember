package css

import (
	"math"

	"github.com/lantervale/ember/internal/blend"
)

// colourExpr is a colour as specified: read once from what is written, with
// nothing of the element, and worked out on the element by eval. The element
// gives what currentcolor stands for, its used scheme, and the units of a
// channel's math; a colour that needs none of them is read as its colour
// (plainExpr), so the tree holds only what waits for the element.
type colourExpr interface {
	eval(e colourEnv) colour
	// fixed reports whether eval gives one colour whatever the element.
	fixed() bool
}

// colourEnv is what the element gives a colour: cur is what currentcolor
// stands for when hasCur, black where it is not known yet; units works
// out a channel's math with the element's font-relative units, nil where
// nothing is known yet, which leaves such a channel 0; dark is the
// element's used scheme.
type colourEnv struct {
	cur    Color
	hasCur bool
	units  elementUnits
	dark   bool
}

// elementUnits works a Dim out in the element's units: the ctx of the
// element is one, held as it is, so working a colour out allocates
// nothing for it.
type elementUnits interface {
	absolute(d Dim) Dim
}

// unitsFunc is a function as elementUnits, for the callers that have one.
type unitsFunc func(Dim) Dim

func (f unitsFunc) absolute(d Dim) Dim { return f(d) }

// plainExpr is a colour that needs nothing of the element.
type plainExpr struct{ c colour }

func (p plainExpr) eval(colourEnv) colour { return p.c }
func (plainExpr) fixed() bool             { return true }

// currentExpr is currentcolor within a colour function.
type currentExpr struct{}

func (currentExpr) eval(e colourEnv) colour {
	if !e.hasCur {
		return colour{alpha: 1}
	}

	return colour{ch: [3]float64{e.cur.R, e.cur.G, e.cur.B}, alpha: e.cur.A}
}

func (currentExpr) fixed() bool { return false }

// systemExpr is a system colour, in the light scheme and in the dark one.
type systemExpr struct{ light, dark Color }

func (s systemExpr) eval(e colourEnv) colour {
	c := s.light
	if e.dark {
		c = s.dark
	}

	return colour{ch: [3]float64{c.R, c.G, c.B}, alpha: c.A}
}

func (systemExpr) fixed() bool { return false }

// lightDarkExpr is light-dark(): one colour for each scheme.
type lightDarkExpr struct{ light, dark colourExpr }

func (l lightDarkExpr) eval(e colourEnv) colour {
	if e.dark {
		return l.dark.eval(e)
	}

	return l.light.eval(e)
}

func (lightDarkExpr) fixed() bool { return false }

// channelForm is how a channel of a colour function is written.
type channelForm uint8

const (
	// channelNumber is a number as the function reads it, a percentage
	// worked out.
	channelNumber channelForm = iota
	channelNone
	// channelNamed is a channel of the origin colour, by its name.
	channelNamed
	// channelMath is math making a number.
	channelMath
	// channelMathPct is math making a percentage of pct.
	channelMathPct
	// channelMathAngle is math making a hue's angle.
	channelMathAngle
)

// channelExpr is one channel of a colour function, or its alpha.
type channelExpr struct {
	form   channelForm
	number float64 // channelNumber
	name   string  // channelNamed
	// math is the math forms' math, the origin's channels named in it
	// bound when the colour is worked out.
	math Dim
	// pct is what 100% stands for in channelMathPct.
	pct float64
}

// boundOrigin is a relative colour's origin worked out in the function's
// space: each channel's number by its name, alpha among them, and whether
// it is none.
type boundOrigin struct {
	names map[string]float64
	nones map[string]bool
}

// on is the channel on the element, within origin (nil without from), and
// whether it is none.
func (ch channelExpr) on(e colourEnv, origin *boundOrigin) (float64, bool) {
	switch ch.form {
	case channelNumber:
		return ch.number, false
	case channelNone:
		return 0, true
	case channelNamed:
		return origin.names[ch.name], origin.nones[ch.name]
	case channelMath, channelMathPct, channelMathAngle:
	}

	d := ch.math
	if origin != nil {
		d = d.Bind(origin.names)
	}
	if e.units != nil {
		d = e.units.absolute(d)
	}
	if d.Deferred() {
		return 0, false
	}
	if ch.form == channelMathPct {
		return notNaN(d.Resolve(100) / 100 * ch.pct), false
	}
	v, _ := d.Constant()

	return notNaN(v), false
}

// fixed reports whether the channel is the same on every element: math
// in the element's units waits for it.
func (ch channelExpr) fixed() bool {
	switch ch.form {
	case channelMath, channelMathPct, channelMathAngle:
		return !ch.math.Deferred()
	case channelNumber, channelNone, channelNamed:
	}

	return true
}

// functionExpr is a colour function, rgb() to oklch() and color(): its
// channels in sp, written scale times the space's own, relative to an
// origin colour after from or not; the legacy form with commas too.
type functionExpr struct {
	sp       space
	scale    float64
	origin   colourExpr
	channels [3]channelExpr
	alpha    *channelExpr
}

func (f functionExpr) eval(e colourEnv) colour {
	col := colour{sp: f.sp, alpha: 1}
	var origin *boundOrigin
	if f.origin != nil {
		origin = f.bound(f.origin.eval(e))
		col.alpha, col.missing[3] = origin.names[kwAlpha], origin.nones[kwAlpha]
	}
	for i, ch := range f.channels {
		v, none := ch.on(e, origin)
		col.ch[i], col.missing[i] = v/f.scale, none
	}
	if f.alpha != nil {
		v, none := f.alpha.on(e, origin)
		col.alpha, col.missing[3] = v, none
	}

	col.alpha = clamp01(col.alpha)
	col.clampChannels()
	if f.scale == rgbScale && f.origin == nil {
		col.clampGamut() // a relative colour keeps what its origin's gamut gives
	}

	return col
}

// bound is o, the origin colour, in f's space: its channels by name,
// scaled as f writes them, none and NaN as 0, and alpha as it is.
func (f functionExpr) bound(o colour) *boundOrigin {
	o = o.to(f.sp)
	names := map[string]float64{kwAlpha: o.alpha}
	nones := map[string]bool{kwAlpha: o.missing[3]}
	for i, n := range spaces[f.sp].names {
		v := o.ch[i]
		if o.missing[i] || math.IsNaN(v) {
			v = 0
		}
		names[n] = v * f.scale
		nones[n] = o.missing[i]
	}

	return &boundOrigin{names: names, nones: nones}
}

func (f functionExpr) fixed() bool {
	if f.origin != nil && !f.origin.fixed() {
		return false
	}
	for _, ch := range f.channels {
		if !ch.fixed() {
			return false
		}
	}

	return f.alpha == nil || f.alpha.fixed()
}

// alphaExpr is alpha(): a colour with its alpha replaced, alpha in the new
// one naming the colour's own.
type alphaExpr struct {
	origin colourExpr
	alpha  channelExpr
}

func (a alphaExpr) eval(e colourEnv) colour {
	col := a.origin.eval(e)
	origin := &boundOrigin{
		names: map[string]float64{kwAlpha: col.alpha},
		nones: map[string]bool{kwAlpha: col.missing[3]},
	}

	v, none := a.alpha.on(e, origin)
	col.alpha, col.missing[3] = clamp01(v), none

	return col
}

func (a alphaExpr) fixed() bool { return a.origin.fixed() && a.alpha.fixed() }

// mixExpr is color-mix(): colours mixed in sp by the hue method, each by
// its percentage, the ones left out given their share.
type mixExpr struct {
	sp     space
	method int
	parts  []colourExpr
	pcts   []float64
}

func (m mixExpr) eval(e colourEnv) colour {
	cols := make([]colour, len(m.parts))
	for i, p := range m.parts {
		cols[i] = p.eval(e)
	}

	return mixColours(cols, m.pcts, m.sp, m.method)
}

func (m mixExpr) fixed() bool { return allFixed(m.parts) }

// contrastExpr is contrast-color(): white or black, whichever contrasts
// more with the colour.
type contrastExpr struct{ of colourExpr }

func (c contrastExpr) eval(e colourEnv) colour {
	lum := luminance(c.of.eval(e).sRGB())
	againstWhite := 1.05 / (lum + 0.05)
	againstBlack := (lum + 0.05) / 0.05

	out := colour{sp: spaceSRGB, alpha: 1}
	if againstWhite >= againstBlack {
		out.ch = [3]float64{1, 1, 1}
	}

	return out
}

func (c contrastExpr) fixed() bool { return c.of.fixed() }

// layersExpr is color-layers(): colours blended in sRGB by mode, the first
// on top, as background layers are.
type layersExpr struct {
	mode  blend.Mode
	parts []colourExpr
}

func (l layersExpr) eval(e colourEnv) colour {
	var under [4]float32
	for i := len(l.parts) - 1; i >= 0; i-- {
		over := premultiplied(l.parts[i].eval(e).sRGB())
		under = blend.Pixel(over, under, l.mode)
	}

	return straight(under)
}

func (l layersExpr) fixed() bool { return allFixed(l.parts) }

func allFixed(parts []colourExpr) bool {
	for _, p := range parts {
		if !p.fixed() {
			return false
		}
	}

	return true
}
