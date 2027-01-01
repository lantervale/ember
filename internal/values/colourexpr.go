package values

import (
	"math"

	"github.com/lantervale/ember/internal/blend"
)

// alphaName is the name a relative colour binds its origin's alpha to.
const alphaName = "alpha"

// Expr is a colour as specified: read once from what is written, with
// nothing of the element, and worked out on the element by Eval. The element
// gives what currentcolor stands for, its used scheme, and the units of a
// channel's math; a colour that needs none of them is read as its colour
// (Plain), so the tree holds only what waits for the element.
type Expr interface {
	Eval(e Env) Colour
	// Fixed reports whether Eval gives one colour whatever the element.
	Fixed() bool
}

// Env is what the element gives a colour: Cur is what currentcolor
// stands for when HasCur, black where it is not known yet; Units works
// out a channel's math with the element's font-relative units, nil where
// nothing is known yet, which leaves such a channel 0; Dark is the
// element's used scheme.
type Env struct {
	Cur    Color
	HasCur bool
	Units  ElementUnits
	Dark   bool
	// Asked, where set, is set to true once the colour reads Cur.
	Asked *bool
}

// ElementUnits works a Dim out in the element's units: the ctx of the
// element is one, held as it is, so working a colour out allocates
// nothing for it.
type ElementUnits interface {
	Absolute(d Dim) Dim
}

// UnitsFunc is a function as ElementUnits, for the callers that have one.
type UnitsFunc func(Dim) Dim

func (f UnitsFunc) Absolute(d Dim) Dim { return f(d) }

// Plain is a colour that needs nothing of the element.
type Plain struct {
	// Name is the CSS name the colour was given by, "" for none.
	Name string
	C    Colour
}

func (p Plain) Eval(Env) Colour { return p.C }
func (Plain) Fixed() bool       { return true }

// Current is currentcolor within a colour function.
type Current struct{}

func (Current) Eval(e Env) Colour {
	if e.Asked != nil {
		*e.Asked = true
	}
	if !e.HasCur {
		return Colour{Alpha: 1}
	}

	return Colour{Ch: [3]float64{e.Cur.R, e.Cur.G, e.Cur.B}, Alpha: e.Cur.A}
}

func (Current) Fixed() bool { return false }

// System is a system colour, in the light scheme and in the dark one, under the
// name it was asked by: several names are of one colour.
type System struct {
	Name        string
	Light, Dark Color
}

func (s System) Eval(e Env) Colour {
	c := s.Light
	if e.Dark {
		c = s.Dark
	}

	return Colour{Ch: [3]float64{c.R, c.G, c.B}, Alpha: c.A}
}

func (System) Fixed() bool { return false }

// LightDark is light-dark(): one colour for each scheme.
type LightDark struct{ Light, Dark Expr }

func (l LightDark) Eval(e Env) Colour {
	if e.Dark {
		return l.Dark.Eval(e)
	}

	return l.Light.Eval(e)
}

func (LightDark) Fixed() bool { return false }

// ChannelForm is how a channel of a colour function is written.
type ChannelForm uint8

const (
	// ChannelNumber is a number as the function reads it, a percentage
	// worked out.
	ChannelNumber ChannelForm = iota
	ChannelNone
	// ChannelNamed is a channel of the origin colour, by its name.
	ChannelNamed
	// ChannelMath is math making a number.
	ChannelMath
	// ChannelMathPct is math making a percentage of Pct.
	ChannelMathPct
	// ChannelMathAngle is math making a hue's angle.
	ChannelMathAngle
)

// Channel is one channel of a colour function, or its alpha.
type Channel struct {
	Form   ChannelForm
	Number float64 // ChannelNumber
	Name   string  // ChannelNamed
	// math is the math forms' math, the origin's channels named in it
	// bound when the colour is worked out.
	Math Dim
	// pct is what 100% stands for in ChannelMathPct.
	Pct float64
}

// boundOrigin is a relative colour's origin worked out in the function's
// space: each channel's number by its name, alpha among them, and whether
// it is none.
type boundOrigin struct {
	nums  map[string]float64
	nones map[string]bool
}

// on is the channel on the element, within origin (nil without from), and
// whether it is none.
func (ch Channel) on(e Env, origin *boundOrigin) (float64, bool) {
	switch ch.Form {
	case ChannelNumber:
		return ch.Number, false
	case ChannelNone:
		return 0, true
	case ChannelNamed:
		return origin.nums[ch.Name], origin.nones[ch.Name]
	case ChannelMath, ChannelMathPct, ChannelMathAngle:
	}

	d := ch.Math
	if origin != nil {
		d = d.Bind(origin.nums)
	}
	if e.Units != nil {
		d = e.Units.Absolute(d)
	}
	if d.Deferred() {
		return 0, false
	}
	if ch.Form == ChannelMathPct {
		return NotNaN(d.Resolve(100) / 100 * ch.Pct), false
	}
	v, _ := d.Constant()

	return NotNaN(v), false
}

// Fixed reports whether the channel is the same on every element: math
// in the element's units waits for it.
func (ch Channel) Fixed() bool {
	switch ch.Form {
	case ChannelMath, ChannelMathPct, ChannelMathAngle:
		return !ch.Math.Deferred()
	case ChannelNumber, ChannelNone, ChannelNamed:
	}

	return true
}

// Function is a colour function, rgb() to oklch() and color(): its
// channels in Space, written Scale times the space's own, relative to an
// origin colour after from or not; the legacy form with commas too.
type Function struct {
	Space    Space
	Scale    float64
	Origin   Expr
	Channels [3]Channel
	Alpha    *Channel
}

func (f Function) Eval(e Env) Colour {
	col := Colour{Space: f.Space, Alpha: 1}
	var origin *boundOrigin
	if f.Origin != nil {
		origin = f.bound(f.Origin.Eval(e))
		col.Alpha, col.Missing[3] = origin.nums[alphaName], origin.nones[alphaName]
	}
	for i, ch := range f.Channels {
		v, none := ch.on(e, origin)
		col.Ch[i], col.Missing[i] = v/f.Scale, none
	}
	if f.Alpha != nil {
		v, none := f.Alpha.on(e, origin)
		col.Alpha, col.Missing[3] = v, none
	}

	col.Alpha = clamp01(col.Alpha)
	col.ClampChannels()
	if f.Scale == RGBScale && f.Origin == nil {
		col.ClampGamut() // a relative Colour keeps what its origin's gamut gives
	}

	return col
}

// bound is o, the origin colour, in f's space: its channels by name,
// scaled as f writes them, none and NaN as 0, and alpha as it is.
func (f Function) bound(o Colour) *boundOrigin {
	o = o.To(f.Space)
	names := map[string]float64{alphaName: o.Alpha}
	nones := map[string]bool{alphaName: o.Missing[3]}
	for i, n := range Spaces[f.Space].Names {
		v := o.Ch[i]
		if o.Missing[i] || math.IsNaN(v) {
			v = 0
		}
		names[n] = v * f.Scale
		nones[n] = o.Missing[i]
	}

	return &boundOrigin{nums: names, nones: nones}
}

func (f Function) Fixed() bool {
	if f.Origin != nil && !f.Origin.Fixed() {
		return false
	}
	for _, ch := range f.Channels {
		if !ch.Fixed() {
			return false
		}
	}

	return f.Alpha == nil || f.Alpha.Fixed()
}

// WithAlpha is alpha(): a colour with its alpha replaced, alpha in the new
// one naming the colour's own.
type WithAlpha struct {
	Origin Expr
	Alpha  Channel
}

func (a WithAlpha) Eval(e Env) Colour {
	col := a.Origin.Eval(e)
	origin := &boundOrigin{
		nums:  map[string]float64{alphaName: col.Alpha},
		nones: map[string]bool{alphaName: col.Missing[3]},
	}

	v, none := a.Alpha.on(e, origin)
	col.Alpha, col.Missing[3] = clamp01(v), none

	return col
}

func (a WithAlpha) Fixed() bool { return a.Origin.Fixed() && a.Alpha.Fixed() }

// Mix is color-mix(): colours mixed in Space by the hue Method, each by
// its percentage, the ones left out given their share.
type Mix struct {
	Space  Space
	Method int
	Parts  []Expr
	Pcts   []float64
}

func (m Mix) Eval(e Env) Colour {
	cols := make([]Colour, len(m.Parts))
	for i, p := range m.Parts {
		cols[i] = p.Eval(e)
	}

	return MixColours(cols, m.Pcts, m.Space, m.Method)
}

func (m Mix) Fixed() bool { return allFixed(m.Parts) }

// Contrast is contrast-color(): white or black, whichever contrasts
// more with the colour.
type Contrast struct{ Of Expr }

func (c Contrast) Eval(e Env) Colour {
	lum := Luminance(c.Of.Eval(e).SRGB())
	againstWhite := 1.05 / (lum + 0.05)
	againstBlack := (lum + 0.05) / 0.05

	out := Colour{Space: SRGB, Alpha: 1}
	if againstWhite >= againstBlack {
		out.Ch = [3]float64{1, 1, 1}
	}

	return out
}

func (c Contrast) Fixed() bool { return c.Of.Fixed() }

// Layers is color-layers(): colours blended in sRGB by mode, the first
// on top, as background layers are.
type Layers struct {
	Mode  blend.Mode
	Parts []Expr
}

func (l Layers) Eval(e Env) Colour {
	var under [4]float32
	for i := len(l.Parts) - 1; i >= 0; i-- {
		over := Premultiplied(l.Parts[i].Eval(e).SRGB())
		under = blend.Pixel(over, under, l.Mode)
	}

	return Straight(under)
}

func (l Layers) Fixed() bool { return allFixed(l.Parts) }

func allFixed(parts []Expr) bool {
	for _, p := range parts {
		if !p.Fixed() {
			return false
		}
	}

	return true
}

// SideOfScheme is the expression e stands for in a scheme: the side of
// light-dark() that scheme picks, through nested ones; e itself otherwise.
func SideOfScheme(e Expr, dark bool) Expr {
	for {
		pair, isPair := e.(LightDark)
		if !isPair {
			return e
		}
		e = pair.Light
		if dark {
			e = pair.Dark
		}
	}
}
