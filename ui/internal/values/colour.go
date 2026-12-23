package values

import "math"

// Color is a colour in sRGB, each channel 0 to 1, as the computed style
// holds it; the language writes it as rgb() text.
type Color struct {
	R, G, B, A float64
}

func clamp01(v float64) float64 { return min(max(v, 0), 1) }

// Space is a colour space a colour function writes its channels in.
type Space uint8

const (
	SRGB Space = iota
	SRGBLinear
	DisplayP3
	DisplayP3Linear
	A98
	ProPhoto
	Rec2020
	XYZD50
	XYZD65
	Lab
	LCH
	Oklab
	Oklch
	HSL
	HWB
)

// SpaceInfo is how a space's channels read: each one's name in a
// relative colour, what 100% stands for (0 for a hue), and its kind, as
// color-mix() carries a missing channel to the analogous one of another
// space.
type SpaceInfo struct {
	Names [3]string
	Pct   [3]float64
	Kind  [3]ChannelKind
}

type ChannelKind uint8

const (
	ChanRed ChannelKind = iota + 1
	ChanGreen
	ChanBlue
	ChanLightness
	ChanColorfulness
	ChanHue
	ChanOpposingA
	ChanOpposingB
)

// rgb() and rgba() write their channels from 0 to 255, where color()'s
// sRGB is 0 to 1.
const RGBScale = 255

// Colour is a colour in a space: its channels, alpha, and the components
// written none, missing to color-mix().
type Colour struct {
	Space   Space
	Ch      [3]float64
	Alpha   float64
	Missing [4]bool
}

func (c Colour) Polar() int {
	switch c.Space {
	case LCH, Oklch:
		return 2
	case HSL, HWB:
		return 0
	case SRGB, SRGBLinear, DisplayP3, DisplayP3Linear, A98, ProPhoto, Rec2020,
		XYZD50, XYZD65,
		Lab, Oklab:
	}
	return -1
}

// ChannelScale is how many times the space's own its function writes the
// channels: rgb()'s 0–255.
func ChannelScale(sp Space) float64 {
	if sp == SRGB {
		return RGBScale
	}
	return 1
}

// ClampGamut clamps the channels of rgb(), which writes only colours of
// sRGB's gamut, where color(srgb) writes any.
func (c *Colour) ClampGamut() {
	for i := range c.Ch {
		c.Ch[i] = clamp01(c.Ch[i])
	}
}

// ClampChannels clamps what the space's function clamps when it reads
// its channels, and turns a hue into 0–360.
func (c *Colour) ClampChannels() {
	switch c.Space {
	case Lab:
		c.Ch[0] = min(max(c.Ch[0], 0), 100)
	case LCH:
		c.Ch[0] = min(max(c.Ch[0], 0), 100)
		c.Ch[1] = max(c.Ch[1], 0)
	case Oklab:
		c.Ch[0] = clamp01(c.Ch[0])
	case Oklch:
		c.Ch[0] = clamp01(c.Ch[0])
		c.Ch[1] = max(c.Ch[1], 0)
	case HSL:
		c.Ch[1] = max(c.Ch[1], 0)
	case SRGB, SRGBLinear, DisplayP3, DisplayP3Linear, A98, ProPhoto, Rec2020,
		XYZD50, XYZD65,
		HWB:
	}
	if c.Polar() >= 0 {
		c.Ch[c.Polar()] = normalHue(c.Ch[c.Polar()])
	}
}

// normalHue is h in 0-360; an infinite hue, or one a math function left
// NaN, is 0, as CSS reads it.
func normalHue(h float64) float64 {
	if math.IsInf(h, 0) || math.IsNaN(h) {
		return 0
	}
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	return h
}

// NotNaN is v, 0 where a math function made it NaN, as a colour's
// channel takes it.
func NotNaN(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return v
}

// MixPercents gives each colour left without a percentage an equal share
// of what the given ones leave of 100%, none below 0.
func MixPercents(pcts []float64, given []bool) []float64 {
	sum := 0.0
	missing := 0
	for i, pct := range pcts {
		if given[i] {
			sum += pct
		} else {
			missing++
		}
	}
	if missing == 0 {
		return pcts
	}
	share := max(100-sum, 0) / float64(missing)
	out := make([]float64, len(pcts))
	for i, pct := range pcts {
		out[i] = pct
		if !given[i] {
			out[i] = share
		}
	}
	return out
}

// MixColours mixes cols in sp, each by its percentage of their sum: the
// colours in turn into what the ones before make. A sum under 100% leaves
// the mix that much transparent.
func MixColours(cols []Colour, pcts []float64, sp Space, method int) Colour {
	sum := 0.0
	for _, pct := range pcts {
		sum += pct
	}
	if sum == 0 {
		return Colour{Space: sp}
	}
	out := cols[0].To(sp)
	weight := pcts[0]
	for i := 1; i < len(cols); i++ {
		weight += pcts[i]
		if weight == 0 {
			continue
		}
		t := pcts[i] / weight
		out = MixPair(out, cols[i], t, sp, method)
	}
	out.Alpha *= min(sum, 100) / 100
	return out
}

// MixPair mixes a and b in sp, t of the way from a to b.
func MixPair(a, b Colour, t float64, sp Space, method int) Colour {
	a, b = a.To(sp), b.To(sp)
	for i := range 4 {
		switch {
		case a.Missing[i] && !b.Missing[i]:
			a.Set(i, b.Get(i))
			a.Missing[i] = false
		case b.Missing[i] && !a.Missing[i]:
			b.Set(i, a.Get(i))
			b.Missing[i] = false
		}
	}
	out := Colour{Space: sp}
	out.Missing = a.Missing
	out.Alpha = a.Alpha*(1-t) + b.Alpha*t
	hue := a.Polar()
	if hue >= 0 && !a.Missing[hue] {
		a.Ch[hue], b.Ch[hue] = fixHues(normalHue(a.Ch[hue]), normalHue(b.Ch[hue]), method)
	}
	for i := range 3 {
		if i == hue {
			out.Ch[i] = a.Ch[i]*(1-t) + b.Ch[i]*t
			continue
		}
		out.Ch[i] = a.Ch[i]*a.Alpha*(1-t) + b.Ch[i]*b.Alpha*t
		if out.Alpha != 0 {
			out.Ch[i] /= out.Alpha
		}
	}
	if hue >= 0 {
		out.Ch[hue] = normalHue(out.Ch[hue])
	}
	return out
}

// The ways round the hue circle a mix takes, in the order the language
// names them.
const (
	HueShorter = iota
	HueLonger
	HueIncreasing
	HueDecreasing
)

func fixHues(h1, h2 float64, method int) (float64, float64) {
	d := h2 - h1
	switch method {
	case HueShorter:
		if d > 180 {
			h1 += 360
		} else if d < -180 {
			h2 += 360
		}
	case HueLonger:
		if d > 0 && d < 180 {
			h1 += 360
		} else if d > -180 && d <= 0 {
			h2 += 360
		}
	case HueIncreasing:
		if d < 0 {
			h2 += 360
		}
	case HueDecreasing:
		if d > 0 {
			h1 += 360
		}
	}
	return h1, h2
}

func (c *Colour) Get(i int) float64 {
	if i == 3 {
		return c.Alpha
	}
	return c.Ch[i]
}

func (c *Colour) Set(i int, v float64) {
	if i == 3 {
		c.Alpha = v
		return
	}
	c.Ch[i] = v
}

// To is c in sp, its missing components carried to the analogous ones of
// sp, and a hue made missing where the colour has none.
func (c Colour) To(sp Space) Colour {
	if c.Space == sp {
		return c
	}
	src := c
	for i := range 3 {
		if src.Missing[i] {
			src.Ch[i] = 0
		}
	}
	out := Colour{Space: sp, Alpha: c.Alpha, Ch: converted(src, sp)}
	out.Missing[3] = c.Missing[3]
	gone := missingKinds(c)
	for j, k := range Spaces[sp].Kind {
		out.Missing[j] = k != 0 && gone[k] || gone[ChanAll]
	}
	switch {
	case sp == HWB && gone[ChanColorfulness] && gone[ChanLightness]:
		out.Missing[1], out.Missing[2] = true, true
	case (sp == Lab || sp == Oklab) && gone[ChanColorfulness] && gone[ChanHue]:
		out.Missing[1], out.Missing[2] = true, true
	}
	if h := out.Polar(); h >= 0 && out.powerless() {
		out.Missing[h] = true
	}
	return out
}

// ChanAll stands, among missingKinds, for all three channels none.
const ChanAll = ChanOpposingB + 1

// missingKinds are the kinds of c's channels left none, as Chrome carries
// them into another space: hwb()'s whiteness and blackness both none as
// a saturation and a lightness, lab()'s a and b both none as a chroma
// and a hue, all three none as ChanAll.
func missingKinds(c Colour) [ChanAll + 1]bool {
	var gone [ChanAll + 1]bool
	if c.Missing[0] && c.Missing[1] && c.Missing[2] {
		gone[ChanAll] = true
	}
	for i, k := range Spaces[c.Space].Kind {
		if c.Missing[i] && k != 0 {
			gone[k] = true
		}
	}
	if gone[ChanColorfulness] {
		gone[ChanHue] = true // no chroma, no hue
	}
	switch {
	case c.Space == HWB && c.Missing[1] && c.Missing[2]:
		gone[ChanColorfulness], gone[ChanLightness] = true, true
	case gone[ChanOpposingA] && gone[ChanOpposingB]:
		gone[ChanColorfulness], gone[ChanHue] = true, true
	}
	return gone
}

// converted is c's channels in sp: lab() and lch(), and oklab() and
// oklch(), into each other directly, any other through XYZ.
func converted(c Colour, sp Space) [3]float64 {
	switch {
	case c.Space == Lab && sp == LCH, c.Space == Oklab && sp == Oklch:
		return labToPolar(c.Ch)
	case c.Space == LCH && sp == Lab, c.Space == Oklch && sp == Oklab:
		return polarToLab(c.Ch)
	}
	return fromXYZ(sp, c.xyz())
}

// powerless reports whether the colour, in a polar space, is grey, its
// hue meaning nothing.
func (c Colour) powerless() bool {
	const eps = 1e-6
	switch c.Space {
	case LCH:
		return c.Ch[1] <= 0.0015*150/100
	case Oklch:
		return c.Ch[1] <= 0.000004
	case HSL:
		return math.Abs(c.Ch[1]) <= eps
	case HWB:
		return c.Ch[1]+c.Ch[2] >= 100-eps
	case SRGB, SRGBLinear, DisplayP3, DisplayP3Linear, A98, ProPhoto, Rec2020,
		XYZD50, XYZD65,
		Lab, Oklab:
	}
	return false
}

// SRGB is c in sRGB, clipped to its gamut.
func (c Colour) SRGB() Color {
	s := c.To(SRGB)
	if c.Space == SRGB {
		for i := range 3 {
			if s.Missing[i] {
				s.Ch[i] = 0
			}
		}
	}
	return Color{clamp01(s.Ch[0]), clamp01(s.Ch[1]), clamp01(s.Ch[2]), clamp01(s.Alpha)}
}

type mat3 [3][3]float64

func (m mat3) apply(v [3]float64) [3]float64 {
	var out [3]float64
	for i := range 3 {
		out[i] = m[i][0]*v[0] + m[i][1]*v[1] + m[i][2]*v[2]
	}
	return out
}

// The matrices of CSS Color 4's sample code.
//
//nolint:gochecknoglobals // constants
var (
	srgbToXYZ = mat3{{0.41239079926595934, 0.357584339383878, 0.1804807884018343},
		{0.21263900587151027, 0.715168678767756, 0.07219231536073371},
		{0.01933081871559182, 0.11919477979462598, 0.9505321522496607}}
	xyzToSRGB = mat3{{3.2409699419045226, -1.537383177570094, -0.4986107602930034},
		{-0.9692436362808796, 1.8759675015077202, 0.04155505740717559},
		{0.05563007969699366, -0.20397695888897652, 1.0569715142428786}}
	p3ToXYZ = mat3{{0.4865709486482162, 0.26566769316909306, 0.1982172852343625},
		{0.2289745640697488, 0.6917385218365064, 0.079286914093745},
		{0, 0.04511338185890264, 1.043944368900976}}
	xyzToP3 = mat3{{2.493496911941425, -0.9313836179191239, -0.40271078445071684},
		{-0.8294889695615747, 1.7626640603183463, 0.023624685841943577},
		{0.03584583024378447, -0.07617238926804182, 0.9568845240076872}}
	a98ToXYZ = mat3{{0.5766690429101305, 0.1855582379065463, 0.1882286462349947},
		{0.29734497525053605, 0.6273635662554661, 0.07529145849399788},
		{0.02703136138641234, 0.07068885253582723, 0.9913375368376388}}
	xyzToA98 = mat3{{2.0415879038107465, -0.5650069742788596, -0.34473135077832956},
		{-0.9692436362808795, 1.8759675015077202, 0.04155505740717557},
		{0.013444280632031142, -0.11836239223101838, 1.0151749943912054}}
	proPhotoToXYZD50 = mat3{{0.7977666449006423, 0.13518129740053308, 0.0313477341283922},
		{0.2880748288194013, 0.711835234241873, 0.00008993693872564},
		{0, 0, 0.8251046025104602}}
	xyzD50ToProPhoto = mat3{{1.3457868816471583, -0.25557208737979464, -0.05110186497554526},
		{-0.5446307051249019, 1.5082477428451468, 0.02052744743642139},
		{0, 0, 1.2119675456389452}}
	rec2020ToXYZ = mat3{{0.6369580483012914, 0.14461690358620832, 0.1688809751641721},
		{0.2627002120112671, 0.6779980715188708, 0.05930171646986196},
		{0, 0.028072693049087428, 1.060985057710791}}
	xyzToRec2020 = mat3{{1.7166511879712674, -0.35567078377639233, -0.25336628137365974},
		{-0.6666843518324892, 1.6164812366349395, 0.01576854581391113},
		{0.017639857445310783, -0.042770613257808524, 0.9421031212354738}}
	d65ToD50 = mat3{{1.0479297925449969, 0.022946870601609652, -0.05019226628920524},
		{0.02962780877005599, 0.9904344267538799, -0.017073799063418826},
		{-0.009243040646204504, 0.015055191490298152, 0.7518742814281371}}
	d50ToD65 = mat3{{0.955473421488075, -0.02309845494876471, 0.06325924320057072},
		{-0.0283697093338637, 1.0099953980813041, 0.021041441191917323},
		{0.012314014864481998, -0.020507649298898964, 1.330365926242124}}
	xyzToLMS = mat3{{0.8190224379967030, 0.3619062600528904, -0.1288737815209879},
		{0.0329836539323885, 0.9292868615863434, 0.0361446663506424},
		{0.0481771893596242, 0.2642395317527308, 0.6335478284694309}}
	lmsToOklab = mat3{{0.2104542683093140, 0.7936177747023054, -0.0040720430116193},
		{1.9779985324311684, -2.4285922420485799, 0.4505937096174110},
		{0.0259040424655478, 0.7827717124575296, -0.8086757660831043}}
	oklabToLMS = mat3{{1, 0.3963377773761749, 0.2158037573099136},
		{1, -0.1055613458156586, -0.0638541728258133},
		{1, -0.0894841775298119, -1.2914855480194092}}
	lmsToXYZ = mat3{{1.2268798758459243, -0.5578149944602171, 0.2813910456659647},
		{-0.0405757452148008, 1.1122868032803170, -0.0717110580655164},
		{-0.0763729366746601, -0.4214933324022432, 1.5869240198367816}}
	d50White = [3]float64{0.3457 / 0.3585, 1, (1 - 0.3457 - 0.3585) / 0.3585}
)

func each(v [3]float64, f func(float64) float64) [3]float64 {
	return [3]float64{f(v[0]), f(v[1]), f(v[2])}
}

// transfer is a signed power curve with a linear part near 0.
func signed(v float64, f func(float64) float64) float64 {
	if v < 0 {
		return -f(-v)
	}
	return f(v)
}

func SRGBToLinear(v float64) float64 {
	return signed(v, func(a float64) float64 {
		if a <= 0.04045 {
			return a / 12.92
		}
		return math.Pow((a+0.055)/1.055, 2.4)
	})
}

func linearToSRGB(v float64) float64 {
	return signed(v, func(a float64) float64 {
		if a > 0.0031308 {
			return 1.055*math.Pow(a, 1/2.4) - 0.055
		}
		return 12.92 * a
	})
}

const (
	rec2020Alpha = 1.09929682680944
	rec2020Beta  = 0.018053968510807
	labEpsilon   = 216.0 / 24389
	labKappa     = 24389.0 / 27
)

// xyz is c in XYZ under D65.
func (c Colour) xyz() [3]float64 {
	v := c.Ch
	switch c.Space {
	case SRGB:
		return srgbToXYZ.apply(each(v, SRGBToLinear))
	case SRGBLinear:
		return srgbToXYZ.apply(v)
	case DisplayP3:
		return p3ToXYZ.apply(each(v, SRGBToLinear))
	case DisplayP3Linear:
		return p3ToXYZ.apply(v)
	case A98:
		return a98ToXYZ.apply(each(v, func(x float64) float64 {
			return signed(x, func(a float64) float64 { return math.Pow(a, 563.0/256) })
		}))
	case ProPhoto:
		return d50ToD65.apply(proPhotoToXYZD50.apply(each(v, func(x float64) float64 {
			return signed(x, func(a float64) float64 {
				if a <= 16.0/512 {
					return a / 16
				}
				return math.Pow(a, 1.8)
			})
		})))
	case Rec2020:
		return rec2020ToXYZ.apply(each(v, func(x float64) float64 {
			return signed(x, func(a float64) float64 {
				if a < rec2020Beta*4.5 {
					return a / 4.5
				}
				return math.Pow((a+rec2020Alpha-1)/rec2020Alpha, 1/0.45)
			})
		}))
	case XYZD50:
		return d50ToD65.apply(v)
	case XYZD65:
		return v
	case Lab:
		return d50ToD65.apply(labToXYZD50(v))
	case LCH:
		return d50ToD65.apply(labToXYZD50(polarToLab(v)))
	case Oklab:
		return oklabToXYZ(v)
	case Oklch:
		return oklabToXYZ(polarToLab(v))
	case HSL:
		return Colour{Space: SRGB, Ch: hslToSRGB(v)}.xyz()
	case HWB:
		return Colour{Space: SRGB, Ch: hwbToSRGB(v)}.xyz()
	}
	return v
}

// fromXYZ is v, in XYZ under D65, in sp.
func fromXYZ(sp Space, v [3]float64) [3]float64 {
	switch sp {
	case SRGB:
		return each(xyzToSRGB.apply(v), linearToSRGB)
	case SRGBLinear:
		return xyzToSRGB.apply(v)
	case DisplayP3:
		return each(xyzToP3.apply(v), linearToSRGB)
	case DisplayP3Linear:
		return xyzToP3.apply(v)
	case A98:
		return each(xyzToA98.apply(v), func(x float64) float64 {
			return signed(x, func(a float64) float64 { return math.Pow(a, 256.0/563) })
		})
	case ProPhoto:
		return each(xyzD50ToProPhoto.apply(d65ToD50.apply(v)), func(x float64) float64 {
			return signed(x, func(a float64) float64 {
				if a >= 1.0/512 {
					return math.Pow(a, 1/1.8)
				}
				return 16 * a
			})
		})
	case Rec2020:
		return each(xyzToRec2020.apply(v), func(x float64) float64 {
			return signed(x, func(a float64) float64 {
				if a > rec2020Beta {
					return rec2020Alpha*math.Pow(a, 0.45) - (rec2020Alpha - 1)
				}
				return 4.5 * a
			})
		})
	case XYZD50:
		return d65ToD50.apply(v)
	case XYZD65:
		return v
	case Lab:
		return xyzD50ToLab(d65ToD50.apply(v))
	case LCH:
		return labToPolar(xyzD50ToLab(d65ToD50.apply(v)))
	case Oklab:
		return xyzToOklab(v)
	case Oklch:
		return labToPolar(xyzToOklab(v))
	case HSL:
		return srgbToHSL(fromXYZ(SRGB, v))
	case HWB:
		return srgbToHWB(fromXYZ(SRGB, v))
	}
	return v
}

func labToXYZD50(lab [3]float64) [3]float64 {
	f1 := (lab[0] + 16) / 116
	f0, f2 := lab[1]/500+f1, f1-lab[2]/200
	inv := func(f float64) float64 {
		if f*f*f > labEpsilon {
			return f * f * f
		}
		return (116*f - 16) / labKappa
	}
	y := lab[0] / labKappa
	if lab[0] > labKappa*labEpsilon {
		y = f1 * f1 * f1
	}
	return [3]float64{inv(f0) * d50White[0], y * d50White[1], inv(f2) * d50White[2]}
}

func xyzD50ToLab(v [3]float64) [3]float64 {
	var f [3]float64
	for i := range 3 {
		x := v[i] / d50White[i]
		if x > labEpsilon {
			f[i] = math.Cbrt(x)
		} else {
			f[i] = (labKappa*x + 16) / 116
		}
	}
	return [3]float64{116*f[1] - 16, 500 * (f[0] - f[1]), 200 * (f[1] - f[2])}
}

func oklabToXYZ(v [3]float64) [3]float64 {
	return lmsToXYZ.apply(each(oklabToLMS.apply(v), func(x float64) float64 { return x * x * x }))
}

func xyzToOklab(v [3]float64) [3]float64 {
	return lmsToOklab.apply(each(xyzToLMS.apply(v), math.Cbrt))
}

func polarToLab(v [3]float64) [3]float64 {
	h := v[2] * math.Pi / 180
	return [3]float64{v[0], v[1] * math.Cos(h), v[1] * math.Sin(h)}
}

func labToPolar(v [3]float64) [3]float64 {
	return [3]float64{v[0], math.Hypot(v[1], v[2]), normalHue(math.Atan2(v[2], v[1]) * 180 / math.Pi)}
}

// hslToSRGB is hsl(), its saturation and lightness 0–100, in sRGB.
func hslToSRGB(v [3]float64) [3]float64 {
	h, s, l := normalHue(v[0]), v[1]/100, v[2]/100
	f := func(n float64) float64 {
		k := math.Mod(n+h/30, 12)
		a := s * min(l, 1-l)
		return l - a*max(-1, min(k-3, 9-k, 1))
	}
	return [3]float64{f(0), f(8), f(4)}
}

func hwbToSRGB(v [3]float64) [3]float64 {
	w, b := v[1]/100, v[2]/100
	if w+b >= 1 {
		g := w / (w + b)
		return [3]float64{g, g, g}
	}
	rgb := hslToSRGB([3]float64{v[0], 100, 50})
	return each(rgb, func(x float64) float64 { return x*(1-w-b) + w })
}

func srgbToHSL(v [3]float64) [3]float64 {
	hsl := srgbHue(v)
	if hsl[1] < 0 {
		hsl[0] += 180
		hsl[1] = -hsl[1]
	}
	return [3]float64{normalHue(hsl[0]), hsl[1] * 100, hsl[2] * 100}
}

// srgbHue is v's hue in degrees, its saturation (negative out of sRGB's
// gamut) and lightness from 0 to 1, as CSS Color 4 works them out before
// hsl() turns a negative saturation around.
func srgbHue(v [3]float64) [3]float64 {
	r, g, b := v[0], v[1], v[2]
	hi, lo := max(r, g, b), min(r, g, b)
	h, s, l := 0.0, 0.0, (hi+lo)/2
	if d := hi - lo; d != 0 {
		if l != 0 && l != 1 {
			s = (hi - l) / min(l, 1-l)
		}
		switch hi {
		case r:
			h = (g - b) / d
			if g < b {
				h += 6
			}
		case g:
			h = (b-r)/d + 2
		default:
			h = (r-g)/d + 4
		}
		h *= 60
	}
	return [3]float64{h, s, l}
}

// srgbToHWB is v in hwb(): its hue as sRGB gives it, never turned around
// for a colour out of sRGB's gamut, as Chrome works it out.
func srgbToHWB(v [3]float64) [3]float64 {
	h := normalHue(srgbHue(v)[0])
	return [3]float64{h, min(v[0], v[1], v[2]) * 100, (1 - max(v[0], v[1], v[2])) * 100}
}

//nolint:gochecknoglobals // the colour spaces' table
var (
	rgbInfo = SpaceInfo{Names: [3]string{"r", "g", "b"}, Pct: [3]float64{1, 1, 1},
		Kind: [3]ChannelKind{ChanRed, ChanGreen, ChanBlue}}
	xyzInfo = SpaceInfo{Names: [3]string{"x", "y", "z"}, Pct: [3]float64{1, 1, 1},
		Kind: [3]ChannelKind{ChanRed, ChanGreen, ChanBlue}}
	// Spaces are the spaces' channels, by space.
	Spaces = [...]SpaceInfo{
		SRGB: rgbInfo, SRGBLinear: rgbInfo, DisplayP3: rgbInfo, DisplayP3Linear: rgbInfo,
		A98:      rgbInfo,
		ProPhoto: rgbInfo, Rec2020: rgbInfo, XYZD50: xyzInfo, XYZD65: xyzInfo,
		Lab: {Names: [3]string{"l", "a", "b"}, Pct: [3]float64{100, 125, 125},
			Kind: [3]ChannelKind{ChanLightness, ChanOpposingA, ChanOpposingB}},
		LCH: {Names: [3]string{"l", "c", "h"}, Pct: [3]float64{100, 150, 0},
			Kind: [3]ChannelKind{ChanLightness, ChanColorfulness, ChanHue}},
		Oklab: {Names: [3]string{"l", "a", "b"}, Pct: [3]float64{1, 0.4, 0.4},
			Kind: [3]ChannelKind{ChanLightness, ChanOpposingA, ChanOpposingB}},
		Oklch: {Names: [3]string{"l", "c", "h"}, Pct: [3]float64{1, 0.4, 0},
			Kind: [3]ChannelKind{ChanLightness, ChanColorfulness, ChanHue}},
		HSL: {Names: [3]string{"h", "s", "l"}, Pct: [3]float64{0, 100, 100},
			Kind: [3]ChannelKind{ChanHue, ChanColorfulness, ChanLightness}},
		HWB: {Names: [3]string{"h", "w", "b"}, Pct: [3]float64{0, 100, 100},
			Kind: [3]ChannelKind{ChanHue, 0, 0}},
	}
)

// Luminance is c's relative Luminance as WCAG measures it, its channels
// held to sRGB's gamut.
func Luminance(c Color) float64 {
	r := SRGBToLinear(min(max(c.R, 0), 1))
	g := SRGBToLinear(min(max(c.G, 0), 1))
	b := SRGBToLinear(min(max(c.B, 0), 1))
	return 0.2126*r + 0.7152*g + 0.0722*b
}

// Premultiplied is c with its channels times its alpha.
func Premultiplied(c Color) [4]float32 {
	a := float32(c.A)
	return [4]float32{float32(c.R) * a, float32(c.G) * a, float32(c.B) * a, a}
}

// Straight is a premultiplied colour as an sRGB colour of its own.
func Straight(px [4]float32) Colour {
	a := float64(px[3])
	col := Colour{Space: SRGB, Alpha: min(max(a, 0), 1)}
	if a <= 0 {
		return col
	}
	for i := range 3 {
		col.Ch[i] = min(max(float64(px[i])/a, 0), 1)
	}
	return col
}
