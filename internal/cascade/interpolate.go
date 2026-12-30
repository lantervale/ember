package cascade

import (
	"math"
	"slices"
	"unique"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

// animKind is how a longhand takes part in transitions and animations.
// Every longhand of props declares one; the zero value is none declared.
type animKind uint8

const (
	undeclared animKind = iota
	// still takes no part: a keyframe drops it with a warning, a
	// transition never runs on it.
	still
	// discrete flips halfway through an interval; no transition runs on it.
	discrete
	// interpolated moves between two values on Style, where layout and
	// inheritance read it.
	interpolated
	// painted moves between two values in Shown alone, repainted.
	painted
)

// anim is how a longhand animates. lerp writes its value at t between a's
// and b's into dst, and reports false where the two don't interpolate:
// it then flips halfway, and no transition runs between them. equal
// compares the two values. add writes into dst a's value with b's added
// to it, or accumulated, as animation-composition has them, and reports
// false where they don't add up: b's then replaces a's. current is the
// CurrentColorFields bit of a colour that may be currentColor.
type anim struct {
	kind    animKind
	lerp    func(dst, a, b *computed.Computed, t float32) bool
	equal   func(a, b *computed.Computed) bool
	add     func(dst, a, b *computed.Computed, accumulate bool) bool
	current computed.CurrentColorFields
	// hold keeps the value in c to the range of the longhand, which lerp and add may
	// leave: nil where there is none, or where they stay within it.
	hold func(c *computed.Computed)
	// layer writes into dst the value at t between a's and b's, laid on under's as c says, for
	// a colour, which is mixed before it is laid; false for one that has a value to flip. nil
	// for the longhands whose ends are laid each on its own.
	layer func(dst, under, a, b *computed.Computed, t float32, c composite) bool
}

// held has every longhand of over keep to its range in c, once the last of them is laid
// on: an animation takes the value under it whole, as Chrome does.
func held(c *computed.Computed, over []override) {
	for _, o := range over {
		if o.index >= 0 {
			longhands[o.index].prop.held(c)
		}
	}
}

// held keeps the value of the longhand in c to its range.
func (p *engineProp) held(c *computed.Computed) {
	if p.anim.hold != nil {
		p.anim.hold(c)
	}
}

// moves reports whether the longhand interpolates.
func (a anim) moves() bool { return a.kind == interpolated || a.kind == painted }

// blend writes into dst the longhand's value at t between a's and b's:
// interpolated where they interpolate, else a's before halfway and b's
// from there on.
func (p *engineProp) blend(dst, a, b *computed.Computed, t float32) {
	if p.anim.lerp != nil && p.anim.lerp(dst, a, b, t) {
		return
	}
	if t >= 0.5 {
		p.inherit(dst, b)
		return
	}
	p.inherit(dst, a)
}

// interp is how two values of one type interpolate: lerp's false where
// they don't. A nil lerp flips halfway. add sums or accumulates two,
// false where they don't add up; nil where none do. hold keeps a value to the
// property's range, nil where it has none to keep to.
type interp[T any] struct {
	lerp  func(a, b T, t float32) (T, bool)
	equal func(a, b T) bool
	add   func(a, b T, accumulate bool) (T, bool)
	hold  func(v T) T
}

// within is v kept to the range of h: what a rule's calculation past it
// computes to.
func (h interp[T]) within(v T) T {
	if h.hold == nil {
		return v
	}
	return h.hold(v)
}

// kept is lerp, the value kept to its range: for one of a list, which nothing holds
// afterwards.
func (h interp[T]) kept(a, b T, t float32) (T, bool) {
	v, ok := h.lerp(a, b, t)

	return h.within(v), ok
}

// holds keeps the field get reads to the range of h, nil where it has none.
func (h interp[T]) holds(get func(*computed.Computed) *T) func(c *computed.Computed) {
	if h.hold == nil {
		return nil
	}

	return func(c *computed.Computed) {
		*get(c) = h.hold(*get(c))
	}
}

// flips is the interpolation of a value that flips halfway.
func flips[T any]() interp[T] { return interp[T]{} }

// on is h for the field get reads.
func (h interp[T]) on(get func(*computed.Computed) *T) anim {
	if h.lerp == nil {
		return anim{kind: discrete}
	}
	return anim{
		kind: interpolated,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			v, ok := h.lerp(*get(a), *get(b), t)
			if ok {
				*get(dst) = v
			}
			return ok
		},
		equal: func(a, b *computed.Computed) bool { return h.equal(*get(a), *get(b)) },
		add:   h.adds(get),
		hold:  h.holds(get),
	}
}

func (h interp[T]) adds(get func(*computed.Computed) *T) func(dst, a, b *computed.Computed, accumulate bool) bool {
	if h.add == nil {
		return nil
	}
	return func(dst, a, b *computed.Computed, accumulate bool) bool {
		v, ok := h.add(*get(a), *get(b), accumulate)
		if ok {
			*get(dst) = v
		}
		return ok
	}
}

func same[T comparable](a, b T) bool { return a == b }

func lerpf(a, b, t float32) float32 { return a + (b-a)*t }

func clampf(v, lo, hi float32) float32 { return min(max(v, lo), hi) }

// numbers interpolates numbers, held to [lo, hi].
func numbers(lo, hi float32) interp[float32] {
	return interp[float32]{
		lerp:  func(a, b, t float32) (float32, bool) { return lerpf(a, b, t), true },
		equal: same[float32],
		add:   func(a, b float32, _ bool) (float32, bool) { return a + b, true },
		hold:  func(v float32) float32 { return clampf(v, lo, hi) },
	}
}

// integers interpolates as numbers rounded to the nearest, halves up,
// from lo.
func integers(lo int) interp[int] {
	return interp[int]{
		lerp: func(a, b int, t float32) (int, bool) {
			v := int(math.Floor(float64(lerpf(float32(a), float32(b), t)) + 0.5))
			return max(v, lo), true
		},
		equal: same[int],
		add:   func(a, b int, _ bool) (int, bool) { return max(a+b, lo), true },
	}
}

// weights is font-weight, in quarters towards zero as Chrome keeps it.
//
//nolint:gochecknoglobals // an interpolation, fixed
var weights = interp[float32]{
	lerp:  func(a, b, t float32) (float32, bool) { return lerpf(a, b, t), true },
	equal: same[float32],
	add:   func(a, b float32, _ bool) (float32, bool) { return a + b, true },
	hold: func(v float32) float32 {
		within := clampf(v, 1, 1000)

		return float32(math.Trunc(float64(within)*4) / 4)
	},
}

// counts is column-count: integers from 1, auto (0) flipping.
//
//nolint:gochecknoglobals // an interpolation, fixed
var counts = interp[int]{
	lerp: func(a, b int, t float32) (int, bool) {
		if a == 0 || b == 0 {
			return a, a == b
		}
		return integers(1).lerp(a, b, t)
	},
	equal: same[int],
}

// widths are border, outline and column-rule widths and border-spacing,
// never below none; the computed value snaps them to device pixels
// (finish), as Chrome does.
//
//nolint:gochecknoglobals // an interpolation, fixed
var widths = numbers(0, math.MaxFloat32)

// strokeWidths is -webkit-text-stroke-width, never below none, which flips
// halfway.
//
//nolint:gochecknoglobals // an interpolation, fixed
var strokeWidths = interp[float32]{hold: widths.hold}

//nolint:gochecknoglobals // an interpolation, fixed
var colors = interp[color.Color]{
	lerp:  func(a, b color.Color, t float32) (color.Color, bool) { return mixedColor(a, b, 1-t, t), true },
	equal: same[color.Color],
	add:   func(a, b color.Color, _ bool) (color.Color, bool) { return mixedColor(a, b, 1, 1), true },
	hold:  heldColor,
}

// addColor sums two colours, kept to their range.
func addColor(a, b color.Color) color.Color { return heldColor(mixedColor(a, b, 1, 1)) }

// lerpColor interpolates two colours, kept to their range.
func lerpColor(a, b color.Color, t float32) color.Color {
	return heldColor(mixedColor(a, b, 1-t, t))
}

// mixedColor is ofA of a and ofB of b, in premultiplied sRGB, alpha too, as Chrome mixes
// colours given as hex, rgb() or names. It may leave their range (heldColor).
func mixedColor(a, b color.Color, ofA, ofB float32) color.Color {
	sa, sb := wholeSRGB(a), wholeSRGB(b)
	alpha := a.A*ofA + b.A*ofB
	if alpha == 0 {
		return color.Color{}
	}

	var out [3]float32
	for i := range out {
		out[i] = (sa[i]*a.A*ofA + sb[i]*b.A*ofB) / alpha
	}
	c := color.FromSRGB(out)
	c.A = alpha

	return c
}

// layeredColor is the colour at t between two keyframes' a and b laid on under as c says, as
// Chrome has it: mixed first, then laid on the share of under the two leave.
func layeredColor(under, a, b color.Color, t float32, c composite) color.Color {
	if c[0] == implicit {
		a = color.Color{}
	}
	if c[1] == implicit {
		b = color.Color{}
	}
	mixed := mixedColor(a, b, 1-t, t)
	if a.A == b.A {
		mixed.A = a.A
	}

	return laidColor(under, mixed, c.share(t))
}

// laidColor is c summed with share of under. Two of one alpha keep it, and their channels are
// summed as they are.
func laidColor(under, c color.Color, share float32) color.Color {
	if share == 0 {
		return c
	}
	if c.A != under.A {
		return mixedColor(under, c, share, 1)
	}
	sum := wholeSRGB(c)
	for i, v := range wholeSRGB(under) {
		sum[i] += v * share
	}
	laid := color.FromSRGB(sum)
	laid.A = under.A

	return laid
}

// heldColor is c with its alpha and its channels in their range. What is past an alpha of
// 1 stays in the channels: they are premultiplied by it.
func heldColor(c color.Color) color.Color {
	within := func(v float32) bool { return v >= 0 && v <= 1 }
	switch {
	case c.A <= 0:
		return color.Color{}
	case within(c.R) && within(c.G) && within(c.B) && within(c.A):
		return c
	}

	alpha := min(c.A, 1)
	channels := wholeSRGB(c)
	for i, v := range channels {
		channels[i] = clampf(v*c.A/alpha, 0, 1)
	}
	held := color.FromSRGB(channels)
	held.A = alpha

	return held
}

// wholeSRGB is the channels of c in sRGB, those past their range as they are, which
// Color.SRGB cuts to it.
func wholeSRGB(c color.Color) [3]float32 {
	whole := c.SRGB()
	for i, v := range [3]float32{c.R, c.G, c.B} {
		switch {
		case v < 0:
			whole[i] = v * 12.92
		case v > 1:
			whole[i] = 1.055*float32(math.Pow(float64(v), 1/2.4)) - 0.055
		}
	}

	return whole
}

// lengths interpolates length-percentages by computed value: px and %
// apart, a calc() of min() or max() as a sum of the two scaled; a
// keyword flips unless both are the same one. A fr interpolates with a
// fr.
func lengths(nonNegative bool) interp[computed.Length] {
	how := interp[computed.Length]{
		lerp:  func(a, b computed.Length, t float32) (computed.Length, bool) { return lerpLength(a, b, t, false) },
		equal: same[computed.Length],
		add:   func(a, b computed.Length, _ bool) (computed.Length, bool) { return addLength(a, b) },
	}
	if nonNegative {
		how.hold = computed.Length.NotBelowZero
	}
	return how
}

// addLength sums two lengths of one kind, held to 0 where both are; keywords
// don't add up.
func addLength(a, b computed.Length) (computed.Length, bool) {
	switch {
	case a.Kind != b.Kind:
		return a, false
	case a.Kind == computed.Fr:
		return computed.Length{Kind: computed.Fr, Px: a.Px + b.Px}, true
	case a.Kind != computed.Fixed:
		return a, false
	}
	sum := a.Plus(b)
	sum.Floored = a.Floored || b.Floored

	return sum, true
}

//nolint:gochecknoglobals // interpolations, fixed
var (
	anyLength  = lengths(false)
	sizeLength = lengths(true)
)

func lerpLength(a, b computed.Length, t float32, nonNegative bool) (computed.Length, bool) {
	if a.Kind != b.Kind {
		return a, false
	}
	switch a.Kind {
	case computed.Fixed:
	case computed.Fr:
		return computed.Length{Kind: computed.Fr, Px: max(lerpf(a.Px, b.Px, t), 0)}, true
	case computed.Auto, computed.MinContent, computed.MaxContent, computed.FitContent, computed.None, computed.Stretch:
		return a, a == b
	}
	var none unique.Handle[computed.Calc]
	if a.Calc != none || b.Calc != none {
		l := a.Mix(b, t)
		l.Floored = nonNegative

		return l, true
	}
	l := computed.Length{Kind: computed.Fixed, Px: lerpf(a.Px, b.Px, t), Percent: lerpf(a.Percent, b.Percent, t),
		IsPercent: a.IsPercent || b.IsPercent}
	if nonNegative {
		l = l.NotBelowZero()
	}
	return l, true
}

// pairs interpolates a pair of values both ways or not at all, each kept to
// its range.
func pairs[T any](each interp[T]) interp[computed.Size[T]] {
	return interp[computed.Size[T]]{
		lerp: func(a, b computed.Size[T], t float32) (computed.Size[T], bool) {
			w, okW := each.lerp(a.Width, b.Width, t)
			h, okH := each.lerp(a.Height, b.Height, t)
			return computed.Size[T]{Width: w, Height: h}, okW && okH
		},
		equal: func(a, b computed.Size[T]) bool {
			return each.equal(a.Width, b.Width) && each.equal(a.Height, b.Height)
		},
		add: func(a, b computed.Size[T], accumulate bool) (computed.Size[T], bool) {
			if each.add == nil {
				return a, false
			}
			w, okW := each.add(a.Width, b.Width, accumulate)
			h, okH := each.add(a.Height, b.Height, accumulate)
			return computed.Size[T]{Width: w, Height: h}, okW && okH
		},
		hold: func(v computed.Size[T]) computed.Size[T] {
			return computed.Size[T]{Width: each.within(v.Width), Height: each.within(v.Height)}
		},
	}
}

// sides interpolates the four sides of a value, all or none, each kept to its
// range.
func sides[T any](each interp[T]) interp[computed.Sides[T]] {
	return interp[computed.Sides[T]]{
		lerp: func(a, b computed.Sides[T], t float32) (computed.Sides[T], bool) {
			var out computed.Sides[T]
			ok := true
			for i := range 4 {
				v, k := each.lerp(*a.Side(i), *b.Side(i), t)
				*out.Side(i), ok = v, ok && k
			}
			return out, ok
		},
		equal: func(a, b computed.Sides[T]) bool {
			for i := range 4 {
				if !each.equal(*a.Side(i), *b.Side(i)) {
					return false
				}
			}
			return true
		},
		add: func(a, b computed.Sides[T], accumulate bool) (computed.Sides[T], bool) {
			var out computed.Sides[T]
			ok := each.add != nil
			for i := 0; ok && i < 4; i++ {
				*out.Side(i), ok = each.add(*a.Side(i), *b.Side(i), accumulate)
			}
			return out, ok
		},
		hold: func(v computed.Sides[T]) computed.Sides[T] {
			for i := range 4 {
				*v.Side(i) = each.within(*v.Side(i))
			}
			return v
		},
	}
}

// positions interpolates background, mask and object positions, an
// offset from the end edge first made one from the start.
//
//nolint:gochecknoglobals // an interpolation, fixed
var positions = interp[computed.BackgroundPosition]{
	lerp: func(a, b computed.BackgroundPosition, t float32) (computed.BackgroundPosition, bool) {
		if a == b {
			return a, true
		}
		x, okX := lerpLength(a.X.FromStart(a.FromRight), b.X.FromStart(b.FromRight), t, false)
		y, okY := lerpLength(a.Y.FromStart(a.FromBottom), b.Y.FromStart(b.FromBottom), t, false)
		return computed.BackgroundPosition{X: x, Y: y}, okX && okY
	},
	equal: same[computed.BackgroundPosition],
	add: func(a, b computed.BackgroundPosition, _ bool) (computed.BackgroundPosition, bool) {
		x, okX := addAxis(a.X, a.FromRight, b.X, b.FromRight)
		y, okY := addAxis(a.Y, a.FromBottom, b.Y, b.FromBottom)
		return computed.BackgroundPosition{X: x, Y: y}, okX && okY
	},
}

// addAxis sums two offsets along a position's axis, each made one from
// the start; an axis neither sets (the other one of background-position-x
// or -y) stays unset.
func addAxis(a computed.Length, aFromEnd bool, b computed.Length, bFromEnd bool) (computed.Length, bool) {
	if a.Kind == computed.Auto && b.Kind == computed.Auto {
		return a, true
	}
	return addLength(a.FromStart(aFromEnd), b.FromStart(bFromEnd))
}

// backgroundSizes interpolates a width and a height, auto with auto; cover
// and contain flip.
//
//nolint:gochecknoglobals // an interpolation, fixed
var backgroundSizes = interp[computed.BackgroundSize]{
	lerp: func(a, b computed.BackgroundSize, t float32) (computed.BackgroundSize, bool) {
		if a.Scale != computed.ScaleNone || b.Scale != computed.ScaleNone {
			return a, a == b
		}
		s, ok := pairs(sizeLength).kept(computed.Size[computed.Length]{Width: a.Width, Height: a.Height},
			computed.Size[computed.Length]{Width: b.Width, Height: b.Height}, t)
		return computed.BackgroundSize{Width: s.Width, Height: s.Height}, ok
	},
	equal: same[computed.BackgroundSize],
	add: func(a, b computed.BackgroundSize, _ bool) (computed.BackgroundSize, bool) {
		if a.Scale != computed.ScaleNone || b.Scale != computed.ScaleNone {
			return a, false
		}
		width, okWidth := addSizeAxis(a.Width, b.Width)
		height, okHeight := addSizeAxis(a.Height, b.Height)

		return computed.BackgroundSize{Width: width, Height: height}, okWidth && okHeight
	},
}

// addSizeAxis sums a background size's width or height: auto with auto
// stays auto, and auto adds to no length.
func addSizeAxis(a, b computed.Length) (computed.Length, bool) {
	if a.Kind == computed.Auto && b.Kind == computed.Auto {
		return a, true
	}

	return addLength(a, b)
}

// repeatable interpolates lists item by item, each repeated to the least
// common multiple of their lengths, as CSS's repeatable lists; nil is
// the list of first alone.
func repeatable[T comparable](each interp[T], first T) interp[[]T] {
	return interp[[]T]{
		lerp: func(a, b []T, t float32) ([]T, bool) {
			if len(a) == 0 {
				a = []T{first}
			}
			if len(b) == 0 {
				b = []T{first}
			}
			out := make([]T, lcm(len(a), len(b)))
			for i := range out {
				v, ok := each.lerp(a[i%len(a)], b[i%len(b)], t)
				if !ok {
					return nil, false
				}
				out[i] = v
			}
			return out, true
		},
		equal: slices.Equal[[]T],
		add:   addRepeatable(each, first),
	}
}

// addRepeatable sums lists as repeatable lists interpolate, item by item
// to the least common multiple of their lengths; nil where each item
// does not add up.
func addRepeatable[T comparable](each interp[T], first T) func(a, b []T, accumulate bool) ([]T, bool) {
	if each.add == nil {
		return nil
	}
	return func(a, b []T, accumulate bool) ([]T, bool) {
		if len(a) == 0 {
			a = []T{first}
		}
		if len(b) == 0 {
			b = []T{first}
		}
		out := make([]T, lcm(len(a), len(b)))
		for i := range out {
			v, ok := each.add(a[i%len(a)], b[i%len(b)], accumulate)
			if !ok {
				return nil, false
			}
			out[i] = v
		}
		return out, true
	}
}

func lcm(a, b int) int {
	x, y := a, b
	for y != 0 {
		x, y = y, x%y
	}
	return a / x * b
}

// shadows interpolates shadow lists shadow by shadow, the shorter padded
// with transparent ones; an inset against an outer one flips.
//
//nolint:gochecknoglobals // an interpolation, fixed
var shadows = interp[[]computed.Shadow]{lerp: lerpShadows, equal: slices.Equal[[]computed.Shadow], add: addShadows}

// addShadows puts b's shadows after a's; accumulated, it sums them shadow
// by shadow, the shorter list padded with transparent ones, an inset
// against an outer one putting them after.
func addShadows(a, b []computed.Shadow, accumulate bool) ([]computed.Shadow, bool) {
	if !accumulate {
		return slices.Concat(a, b), true
	}
	out := make([]computed.Shadow, max(len(a), len(b)))
	for i := range out {
		var x, y computed.Shadow
		switch {
		case i < len(a) && i < len(b):
			x, y = a[i], b[i]
		case i < len(a):
			x, y = a[i], computed.Shadow{Inset: a[i].Inset}
		default:
			x, y = computed.Shadow{Inset: b[i].Inset}, b[i]
		}
		if x.Inset != y.Inset {
			return slices.Concat(a, b), true
		}
		out[i] = computed.Shadow{X: x.X + y.X, Y: x.Y + y.Y, Blur: x.Blur + y.Blur, Spread: x.Spread + y.Spread,
			Color: addColor(x.Color, y.Color), Inset: x.Inset}
	}
	return out, true
}

func lerpShadows(a, b []computed.Shadow, t float32) ([]computed.Shadow, bool) {
	if len(a) == 0 && len(b) == 0 {
		return nil, true
	}
	out := make([]computed.Shadow, max(len(a), len(b)))
	for i := range out {
		var x, y computed.Shadow
		switch {
		case i < len(a) && i < len(b):
			x, y = a[i], b[i]
		case i < len(a):
			x, y = a[i], computed.Shadow{Inset: a[i].Inset}
		default:
			x, y = computed.Shadow{Inset: b[i].Inset}, b[i]
		}
		if x.Inset != y.Inset {
			return a, false
		}
		out[i] = computed.Shadow{
			X: lerpf(x.X, y.X, t), Y: lerpf(x.Y, y.Y, t),
			Blur: max(lerpf(x.Blur, y.Blur, t), 0), Spread: lerpf(x.Spread, y.Spread, t),
			Color: lerpColor(x.Color, y.Color, t), Inset: x.Inset,
			CurrentColor: x.CurrentColor && y.CurrentColor,
		}
	}
	return out, true
}

//nolint:gochecknoglobals // an interpolation, fixed
var transforms = interp[[]computed.TransformOp]{
	lerp: func(a, b []computed.TransformOp, t float32) ([]computed.TransformOp, bool) {
		return lerpTransform(a, b, t), true
	},
	equal: slices.Equal[[]computed.TransformOp],
	add:   addTransforms,
}

// translations interpolate translate's lengths, none as 0px 0px, and add
// up either way.
//
//nolint:gochecknoglobals // an interpolation, fixed
var translations = interp[computed.Translation]{
	lerp: func(a, b computed.Translation, t float32) (computed.Translation, bool) {
		if !a.Set && !b.Set {
			return a, true
		}
		a, b = translation(a), translation(b)
		x, okX := lerpLength(a.X, b.X, t, false)
		y, okY := lerpLength(a.Y, b.Y, t, false)
		z := lerpf(a.Z, b.Z, t)
		return computed.Translation{X: x, Y: y, Z: z, Set: true}, okX && okY
	},
	equal: same[computed.Translation],
	add: func(a, b computed.Translation, _ bool) (computed.Translation, bool) {
		switch {
		case !a.Set:
			return b, true
		case !b.Set:
			return a, true
		}
		x, okX := addLength(a.X, b.X)
		y, okY := addLength(a.Y, b.Y)
		return computed.Translation{X: x, Y: y, Z: a.Z + b.Z, Set: true}, okX && okY
	},
}

func translation(t computed.Translation) computed.Translation {
	if t.Set {
		return t
	}
	return computed.Translation{X: computed.Px(0), Y: computed.Px(0), Set: true}
}

// rotations interpolate rotate's angle about one axis, none as 0deg, and
// turn between two axes by the shortest way (rotate3d.go); added, they
// sum about one axis and follow each other about two.
//
//nolint:gochecknoglobals // an interpolation, fixed
var rotations = interp[computed.Rotation]{
	lerp:  lerpRotation,
	equal: same[computed.Rotation],
	add:   addRotation,
}

// scalings interpolate scale's factors, none as 1 1; added or accumulated
// they multiply, as Chrome has them.
//
//nolint:gochecknoglobals // an interpolation, fixed
var scalings = interp[computed.Scaling]{
	lerp: func(a, b computed.Scaling, t float32) (computed.Scaling, bool) {
		if !a.Set && !b.Set {
			return a, true
		}
		a, b = scaling(a), scaling(b)
		x := lerpf(a.X, b.X, t)
		y := lerpf(a.Y, b.Y, t)
		z := lerpf(a.Z, b.Z, t)
		return computed.Scaling{X: x, Y: y, Z: z, Set: true}, true
	},
	equal: same[computed.Scaling],
	add: func(a, b computed.Scaling, _ bool) (computed.Scaling, bool) {
		if !a.Set && !b.Set {
			return a, true
		}
		a, b = scaling(a), scaling(b)
		return computed.Scaling{X: a.X * b.X, Y: a.Y * b.Y, Z: a.Z * b.Z, Set: true}, true
	},
}

func scaling(s computed.Scaling) computed.Scaling {
	if s.Set {
		return s
	}
	return computed.Scaling{X: 1, Y: 1, Z: 1, Set: true}
}

// addTransforms puts b's functions after a's; accumulated, two lists of
// the same functions sum function by function (scales by how far each is
// from one), as Chrome does, and others are put after too.
func addTransforms(a, b []computed.TransformOp, accumulate bool) ([]computed.TransformOp, bool) {
	if !accumulate || !sameKinds(a, b) {
		return slices.Concat(a, b), true
	}
	out := make([]computed.TransformOp, len(a))
	for i := range a {
		out[i] = accumulateOp(a[i], b[i])
	}
	return out, true
}

func accumulateOp(a, b computed.TransformOp) computed.TransformOp {
	switch a.Kind {
	case computed.Translate:
		return computed.TransformOp{Kind: computed.Translate, X: a.X.Plus(b.X), Y: a.Y.Plus(b.Y), Depth: a.Depth + b.Depth}
	case computed.ScaleOp:
		factors := [6]float32{a.A[0] + b.A[0] - 1, a.A[1] + b.A[1] - 1}
		return computed.TransformOp{Kind: computed.ScaleOp, A: factors, Depth: a.Depth + b.Depth}
	case computed.Rotate:
		turn, _ := addRotation(turnOfOp(a), turnOfOp(b), true)
		return computed.TransformOp{Kind: computed.Rotate, A: [6]float32{turn.Deg * math.Pi / 180}, Axis: turn.Axis}
	case computed.Matrix3D:
		ma, _ := a.Matrix4(geom.Vec2{}, true)
		mb, _ := b.Matrix4(geom.Vec2{}, true)
		return matrix3DOp(ma.Times(mb))
	case computed.Perspective:
		return b
	case computed.Matrix:
		x, y := decompose(a.A), decompose(b.A)
		return computed.TransformOp{Kind: computed.Matrix, A: recompose(decomposed{
			tx: x.tx + y.tx, ty: x.ty + y.ty, angle: x.angle + y.angle, sx: x.sx + y.sx - 1, sy: x.sy + y.sy - 1,
			k: x.k + y.k,
		})}
	case computed.Skew:
		// angle by angle, as below
	}
	out := computed.TransformOp{Kind: a.Kind}
	for i := range out.A {
		out.A[i] = a.A[i] + b.A[i]
	}
	return out
}

// lineHeights interpolates a number with a number and a length with a
// length; normal, or one against the other, flips.
//
//nolint:gochecknoglobals // an interpolation, fixed
var lineHeights = interp[computed.LineHeight]{
	lerp: func(a, b computed.LineHeight, t float32) (computed.LineHeight, bool) {
		switch {
		case a.Normal || b.Normal:
			return a, a == b
		case a.Factor != 0 && b.Factor != 0:
			return computed.LineHeight{Factor: lerpf(a.Factor, b.Factor, t)}, true
		case a.Factor == 0 && b.Factor == 0:
			return computed.LineHeight{Px: lerpf(a.Px, b.Px, t)}, true
		}
		return a, false
	},
	add: func(a, b computed.LineHeight, _ bool) (computed.LineHeight, bool) {
		alike := !a.Normal && !b.Normal && (a.Factor != 0) == (b.Factor != 0)

		return computed.LineHeight{Factor: a.Factor + b.Factor, Px: a.Px + b.Px}, alike
	},
	equal: same[computed.LineHeight],
	hold: func(v computed.LineHeight) computed.LineHeight {
		v.Factor = max(v.Factor, 0)
		v.Px = max(v.Px, 0)

		return v
	},
}

// tabSizes interpolate numbers with numbers and lengths with lengths, never
// below zero.
//
//nolint:gochecknoglobals // an interpolation, fixed
var tabSizes = interp[computed.TabSize]{
	lerp: func(a, b computed.TabSize, t float32) (computed.TabSize, bool) {
		if a.Length != b.Length {
			return a, false
		}
		moved := computed.TabSize{Spaces: lerpf(a.Spaces, b.Spaces, t), Px: lerpf(a.Px, b.Px, t), Length: a.Length}

		return moved, true
	},
	add: func(a, b computed.TabSize, _ bool) (computed.TabSize, bool) {
		sum := computed.TabSize{Spaces: a.Spaces + b.Spaces, Px: a.Px + b.Px, Length: a.Length}

		return sum, a.Length == b.Length
	},
	equal: same[computed.TabSize],
	hold:  heldTabSize,
}

// heldTabSize is v, never below zero.
func heldTabSize(v computed.TabSize) computed.TabSize {
	v.Spaces = max(v.Spaces, 0)
	v.Px = max(v.Px, 0)

	return v
}

//nolint:gochecknoglobals // an interpolation, fixed
var textSpacings = interp[computed.Spacing]{
	lerp: func(a, b computed.Spacing, t float32) (computed.Spacing, bool) {
		return computed.Spacing{Px: lerpf(a.Px, b.Px, t), Percent: lerpf(a.Percent, b.Percent, t)}, true
	},
	equal: same[computed.Spacing],
	add: func(a, b computed.Spacing, _ bool) (computed.Spacing, bool) {
		return computed.Spacing{Px: a.Px + b.Px, Percent: a.Percent + b.Percent}, true
	},
}

// spacings is border-spacing.
//
//nolint:gochecknoglobals // an interpolation, fixed
var spacings = interp[[2]float32]{
	lerp: func(a, b [2]float32, t float32) ([2]float32, bool) {
		x, _ := widths.lerp(a[0], b[0], t)
		y, _ := widths.lerp(a[1], b[1], t)
		return [2]float32{x, y}, true
	},
	equal: same[[2]float32],
	hold: func(v [2]float32) [2]float32 {
		return [2]float32{widths.within(v[0]), widths.within(v[1])}
	},
}

// imageSlices interpolates border-image-slice side by side, a number with
// a number and a percentage with a percentage; a number against a
// percentage flips.
//
//nolint:gochecknoglobals // an interpolation, fixed
var imageSlices = sides(interp[computed.ImageSlice]{
	lerp: func(a, b computed.ImageSlice, t float32) (computed.ImageSlice, bool) {
		if a.Pct != b.Pct {
			return a, false
		}
		v, ok := numbers(0, math.MaxFloat32).kept(a.V, b.V, t)
		return computed.ImageSlice{V: v, Pct: a.Pct}, ok
	},
	equal: same[computed.ImageSlice],
	add: func(a, b computed.ImageSlice, _ bool) (computed.ImageSlice, bool) {
		if a.Pct != b.Pct {
			return a, false
		}
		return computed.ImageSlice{V: a.V + b.V, Pct: a.Pct}, true
	},
})

// imageWidths interpolates border-image-width side by side, a number with
// a number, and lengths, percentages and their mixes with one another,
// their points and their percents each; auto flips.
//
//nolint:gochecknoglobals // an interpolation, fixed
var imageWidths = sides(interp[computed.ImageWidth]{
	lerp: func(a, b computed.ImageWidth, t float32) (computed.ImageWidth, bool) {
		if mixes(a, b) {
			px := lerpf(a.Points(), b.Points(), t)
			pct := lerpf(a.Percent(), b.Percent(), t)
			return computed.ImageWidth{Kind: computed.WidthMixed, V: px, Pct: pct}, true
		}
		if a.Kind != b.Kind || a.Kind == computed.WidthAuto {
			return a, a == b
		}
		return computed.ImageWidth{Kind: a.Kind, V: lerpf(a.V, b.V, t)}, true
	},
	equal: same[computed.ImageWidth],
	add: func(a, b computed.ImageWidth, _ bool) (computed.ImageWidth, bool) {
		if mixes(a, b) {
			px := a.Points() + b.Points()
			pct := a.Percent() + b.Percent()
			return computed.ImageWidth{Kind: computed.WidthMixed, V: px, Pct: pct}, true
		}
		if a.Kind != b.Kind || a.Kind == computed.WidthAuto {
			return a, false
		}
		return computed.ImageWidth{Kind: a.Kind, V: a.V + b.V}, true
	},
	hold: func(v computed.ImageWidth) computed.ImageWidth {
		if v.Kind != computed.WidthMixed {
			v.V = max(v.V, 0)
		}
		return v
	},
})

// mixes reports whether a and b interpolate into a length and a
// percentage together: both sized, and not two of one kind, which keep
// it.
func mixes(a, b computed.ImageWidth) bool {
	if !sized(a) || !sized(b) {
		return false
	}
	return a.Kind != b.Kind || a.Kind == computed.WidthMixed
}

// sized reports whether w is a length, a percentage or both.
func sized(w computed.ImageWidth) bool {
	return w.Kind == computed.WidthLength || w.Kind == computed.WidthPercent || w.Kind == computed.WidthMixed
}

// trackLists interpolates grid-template-columns and -rows: two lists of
// the same repeats of as many tracks, track by track (lerpTrack); their
// line names flip halfway. Where a track is a size and the other's a
// minmax(), the whole list steps halfway, the transition running; a list
// with a repeat(auto-fill) or repeat(auto-fit) doesn't interpolate. Two
// lists of the same repeats add up track by track too.
//
//nolint:gochecknoglobals // an interpolation, fixed
var trackLists = interp[[]computed.TrackRepeat]{
	lerp: func(a, b []computed.TrackRepeat, t float32) ([]computed.TrackRepeat, bool) {
		if repeatsAuto(a) || repeatsAuto(b) {
			return a, false
		}
		names := a
		if t >= 0.5 {
			names = b
		}
		out, ok := pairTrackLists(a, b, names, func(x, y computed.Track) (computed.Track, bool) {
			return lerpTrack(x, y, t)
		})
		if ok || !sameRepeats(a, b) {
			return out, ok
		}
		if t < 0.5 {
			return a, true
		}
		return b, true
	},
	add: func(a, b []computed.TrackRepeat, _ bool) ([]computed.TrackRepeat, bool) {
		return pairTrackLists(a, b, b, addTrack)
	},
	equal: func(a, b []computed.TrackRepeat) bool {
		return slices.EqualFunc(a, b, func(x, y computed.TrackRepeat) bool {
			return x.Count == y.Count && slices.Equal(x.Tracks, y.Tracks) &&
				slices.EqualFunc(x.Names, y.Names, slices.Equal[[]string]) &&
				slices.Equal(x.Before, y.Before) && slices.Equal(x.After, y.After)
		})
	},
}

// repeatsAuto reports whether the list has a repeat(auto-fill) or a
// repeat(auto-fit).
func repeatsAuto(list []computed.TrackRepeat) bool {
	return slices.ContainsFunc(list, func(r computed.TrackRepeat) bool { return r.Count < 0 })
}

// sameRepeats reports whether a and b have the same repeats of as many
// tracks, whatever the tracks.
func sameRepeats(a, b []computed.TrackRepeat) bool {
	return slices.EqualFunc(a, b, func(x, y computed.TrackRepeat) bool {
		return x.Count == y.Count && len(x.Tracks) == len(y.Tracks)
	})
}

// pairTrackLists combines a's tracks with b's, one by one, the line
// names names has: false where the two lists have not the same repeats
// of as many tracks, or where two tracks don't combine.
func pairTrackLists(
	a, b, names []computed.TrackRepeat,
	combine func(x, y computed.Track) (computed.Track, bool),
) ([]computed.TrackRepeat, bool) {
	if len(a) != len(b) || len(a) == 0 {
		return a, false
	}
	out := make([]computed.TrackRepeat, len(a))
	for i := range a {
		x, y := a[i], b[i]
		if x.Count != y.Count || len(x.Tracks) != len(y.Tracks) {
			return a, false
		}
		out[i] = computed.TrackRepeat{
			Count:    x.Count,
			Repeated: x.Repeated,
			Tracks:   make([]computed.Track, len(x.Tracks)),
			Names:    names[i].Names,
			Before:   names[i].Before,
			After:    names[i].After,
		}
		for k := range x.Tracks {
			track, ok := combine(x.Tracks[k], y.Tracks[k])
			if !ok {
				return a, false
			}
			out[i].Tracks[k] = track
		}
	}
	return out, true
}

// lerpTrack interpolates two tracks of one kind, two sizes or two
// minmax(), as Chrome does: each breadth by lerpBreadth. A size and a
// minmax() don't interpolate.
func lerpTrack(a, b computed.Track, t float32) (computed.Track, bool) {
	if isMinmax(a) != isMinmax(b) {
		return a, false
	}
	lo := lerpBreadth(a.Min, b.Min, t)
	hi := lerpBreadth(a.Max, b.Max, t)
	return computed.Track{Min: lo, Max: hi}, true
}

// addTrack adds two tracks of one kind breadth by breadth (addBreadth);
// a size and a minmax() don't add up.
func addTrack(a, b computed.Track) (computed.Track, bool) {
	if isMinmax(a) != isMinmax(b) {
		return a, false
	}
	lo := addBreadth(a.Min, b.Min)
	hi := addBreadth(a.Max, b.Max)
	return computed.Track{Min: lo, Max: hi}, true
}

// addBreadth is b added to a, as Chrome adds two track breadths: lengths
// and percentages together, flexible ones together, fit-content() by its
// limit; b alone where the two don't add up, a keyword's place.
func addBreadth(a, b computed.Length) computed.Length {
	if a.Kind == computed.FitContent && b.Kind == computed.FitContent {
		a.Kind = computed.Fixed
		b.Kind = computed.Fixed
		limit, _ := addLength(a, b)
		limit.Kind = computed.FitContent
		return limit
	}
	if sum, ok := addLength(a, b); ok {
		return sum
	}
	return b
}

// isMinmax reports whether the track is a minmax(): a size is its own
// minimum and maximum.
func isMinmax(track computed.Track) bool { return track.Min != track.Max }

// lerpBreadth interpolates two breadths of a track: lengths and
// percentages together, flexible ones together, fit-content() by its
// limit. Two others flip halfway, alone, the rest of the list moving.
func lerpBreadth(a, b computed.Length, t float32) computed.Length {
	if a.Kind == computed.FitContent && b.Kind == computed.FitContent {
		return lerpFitContent(a, b, t)
	}
	if l, ok := lerpLength(a, b, t, true); ok {
		return l
	}
	if t < 0.5 {
		return a
	}
	return b
}

// lerpFitContent interpolates the limits of two fit-content().
func lerpFitContent(a, b computed.Length, t float32) computed.Length {
	a.Kind = computed.Fixed
	b.Kind = computed.Fixed
	limit, _ := lerpLength(a, b, t, true)
	limit.Kind = computed.FitContent
	return limit
}

// visibility flips as CSS has it: visible all along the interval while
// one end is.
//
//nolint:gochecknoglobals // an interpolation, fixed
var visibility = interp[bool]{
	lerp: func(a, b bool, t float32) (bool, bool) {
		switch {
		case a == b, t <= 0:
			return a, true
		case t >= 1:
			return b, true
		}
		return true, true
	},
	equal: same[bool],
}

// clipPaths interpolates two basic shapes alike, as Chrome does
// (decision 0119): the same function in the same box and fill rule,
// circles and ellipses of the same radius keywords, polygons of as many
// points; any other two flip.
//
//nolint:gochecknoglobals // an interpolation, fixed
var clipPaths = interp[computed.ClipPath]{
	lerp: func(a, b computed.ClipPath, t float32) (computed.ClipPath, bool) {
		switch {
		case a.Shape == computed.ShapePath && b.Shape == computed.ShapePath:
			return lerpPathShape(a, b, t)
		case a.Shape == computed.ShapeShape && b.Shape == computed.ShapeShape:
			return lerpShapeFunction(a, b, t)
		case a.Shape == computed.ShapePath && b.Shape == computed.ShapeShape:
			return lerpShapeFunction(pathAsShape(a, b), b, t)
		case a.Shape == computed.ShapeShape && b.Shape == computed.ShapePath:
			return lerpShapeFunction(a, pathAsShape(b, a), t)
		case a.Ref != "" || b.Ref != "":
			return a, false
		case hasRadiusKeyword(&a) || hasRadiusKeyword(&b):
			return a, false
		case !shapesAlike(&a, &b):
			return a, false
		case a.Shape == computed.ShapeNone:
			return a, true
		}
		return lerpClip(&a, &b, t), true
	},
	equal: func(a, b computed.ClipPath) bool { return a.Equal(&b) },
	add:   addClip,
}

func shapesAlike(a, b *computed.ClipPath) bool {
	if a.Shape != b.Shape || a.Box != b.Box || a.EvenOdd != b.EvenOdd {
		return false
	}
	switch a.Shape {
	case computed.ShapeCircle, computed.ShapeEllipse:
		for i := range a.Radius {
			if a.Radius[i].Side != b.Radius[i].Side {
				return false
			}
		}
	case computed.ShapePolygon:
		return len(a.Points) == len(b.Points)
	case computed.ShapeNone, computed.ShapePath, computed.ShapeShape:
		return a.Equal(b)
	case computed.ShapeInset:
	}
	return true
}

// filters interpolates filter lists function by function when one list
// starts with the other's functions, the shorter, or none, taking the
// neutral value of each it lacks (decision 0118); other lists flip.
//
//nolint:gochecknoglobals // an interpolation, fixed
var filters = interp[[]computed.Filter]{lerp: lerpFilters, equal: slices.Equal[[]computed.Filter], add: addFilters}

// addFilters puts b's functions after a's; accumulated, two lists of the
// same functions sum function by function (from each's neutral value),
// and others are put after too.
func addFilters(a, b []computed.Filter, accumulate bool) ([]computed.Filter, bool) {
	if !accumulate || !sameFilterKinds(a, b) || slices.ContainsFunc(a, isFilterURL) {
		return slices.Concat(a, b), true
	}
	out := make([]computed.Filter, len(a))
	for i := range a {
		x, y := a[i], b[i]
		out[i] = computed.Filter{Kind: x.Kind, Amount: x.Amount + y.Amount - neutralFilter(x.Kind).Amount}
		if x.Kind == computed.DropShadow {
			out[i].Shadow = computed.Shadow{X: x.Shadow.X + y.Shadow.X, Y: x.Shadow.Y + y.Shadow.Y,
				Blur: x.Shadow.Blur + y.Shadow.Blur, Color: addColor(x.Shadow.Color, y.Shadow.Color)}
		}
	}
	return out, true
}

func isFilterURL(f computed.Filter) bool { return f.Kind == computed.FilterURL }

func sameFilterKinds(a, b []computed.Filter) bool {
	return slices.EqualFunc(a, b, func(x, y computed.Filter) bool { return x.Kind == y.Kind })
}

func lerpFilters(a, b []computed.Filter, t float32) ([]computed.Filter, bool) {
	n := max(len(a), len(b))
	if n == 0 {
		return nil, true
	}
	out := make([]computed.Filter, n)
	for i := range n {
		var x, y computed.Filter
		switch {
		case i < len(a) && i < len(b):
			x, y = a[i], b[i]
		case i < len(a):
			x, y = a[i], neutralFilter(a[i].Kind)
		default:
			x, y = neutralFilter(b[i].Kind), b[i]
		}
		if x.Kind != y.Kind || x.Kind == computed.FilterURL && x.Ref != y.Ref {
			return a, false
		}
		out[i] = computed.Filter{Ref: x.Ref, Kind: x.Kind, Amount: lerpf(x.Amount, y.Amount, t)}
		if x.Kind == computed.DropShadow {
			out[i].Shadow = computed.Shadow{
				X: lerpf(x.Shadow.X, y.Shadow.X, t), Y: lerpf(x.Shadow.Y, y.Shadow.Y, t),
				Blur: lerpf(x.Shadow.Blur, y.Shadow.Blur, t), Color: lerpColor(x.Shadow.Color, y.Shadow.Color, t),
			}
		}
		out[i] = clampedFilter(out[i])
	}
	return out, true
}

// clampedFilter is f in its function's range, as Chrome keeps a filter
// blended past it (a sum is kept whole, to blend from): a grayscale, an invert, an opacity or a
// sepia between 0 and 1, a brightness, a contrast, a saturate, a blur and
// a shadow's blur no less than 0.
func clampedFilter(f computed.Filter) computed.Filter {
	switch f.Kind {
	case computed.Grayscale, computed.Invert, computed.OpacityFilter, computed.Sepia:
		f.Amount = min(max(f.Amount, 0), 1)
	case computed.Brightness, computed.Contrast, computed.Saturate, computed.Blur:
		f.Amount = max(f.Amount, 0)
	case computed.DropShadow:
		f.Shadow.Blur = max(f.Shadow.Blur, 0)
	case computed.HueRotate, computed.FilterURL:
	}
	return f
}

// neutralFilter is the function of kind that changes nothing.
func neutralFilter(kind computed.FilterKind) computed.Filter {
	switch kind {
	case computed.Brightness, computed.Contrast, computed.OpacityFilter, computed.Saturate:
		return computed.Filter{Kind: kind, Amount: 1}
	case computed.Blur, computed.Grayscale, computed.HueRotate, computed.Invert, computed.Sepia, computed.DropShadow,
		computed.FilterURL:
	}
	return computed.Filter{Kind: kind}
}
