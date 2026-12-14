package css

import (
	"math"
	"slices"
	"unique"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/style"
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
// CurrentColorFields bit of a colour that may be currentColor. text writes
// its value as getComputedStyle reads it while it moves (moving.go).
type anim struct {
	kind    animKind
	lerp    func(dst, a, b *style.Computed, t float32) bool
	equal   func(a, b *style.Computed) bool
	add     func(dst, a, b *style.Computed, accumulate bool) bool
	current style.CurrentColorFields
	text    func(s *style.Computed) string
}

// moves reports whether the longhand interpolates.
func (a anim) moves() bool { return a.kind == interpolated || a.kind == painted }

// blend writes into dst the longhand's value at t between a's and b's:
// interpolated where they interpolate, else a's before halfway and b's
// from there on.
func (p *prop) blend(dst, a, b *style.Computed, t float32) {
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
// false where they don't add up; nil where none do.
type interp[T any] struct {
	lerp  func(a, b T, t float32) (T, bool)
	equal func(a, b T) bool
	add   func(a, b T, accumulate bool) (T, bool)
}

// flips is the interpolation of a value that flips halfway.
func flips[T any]() interp[T] { return interp[T]{} }

// on is h for the field get reads.
func (h interp[T]) on(get func(*style.Computed) *T) anim {
	if h.lerp == nil {
		return anim{kind: discrete, text: textOf(get)}
	}
	return anim{
		kind: interpolated,
		text: textOf(get),
		lerp: func(dst, a, b *style.Computed, t float32) bool {
			v, ok := h.lerp(*get(a), *get(b), t)
			if ok {
				*get(dst) = v
			}
			return ok
		},
		equal: func(a, b *style.Computed) bool { return h.equal(*get(a), *get(b)) },
		add:   h.adds(get),
	}
}

func (h interp[T]) adds(get func(*style.Computed) *T) func(dst, a, b *style.Computed, accumulate bool) bool {
	if h.add == nil {
		return nil
	}
	return func(dst, a, b *style.Computed, accumulate bool) bool {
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

// numbers interpolates numbers, clamped to [lo, hi] as CSS does past the
// ends of an easing.
func numbers(lo, hi float32) interp[float32] {
	return interp[float32]{
		lerp:  func(a, b, t float32) (float32, bool) { return clampf(lerpf(a, b, t), lo, hi), true },
		equal: same[float32],
		add:   func(a, b float32, _ bool) (float32, bool) { return clampf(a+b, lo, hi), true },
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
	lerp: func(a, b, t float32) (float32, bool) {
		return float32(math.Trunc(float64(clampf(lerpf(a, b, t), 1, 1000))*4) / 4), true
	},
	equal: same[float32],
	add:   func(a, b float32, _ bool) (float32, bool) { return clampf(a+b, 1, 1000), true },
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

//nolint:gochecknoglobals // an interpolation, fixed
var colors = interp[color.Color]{
	lerp:  func(a, b color.Color, t float32) (color.Color, bool) { return lerpColor(a, b, t), true },
	equal: same[color.Color],
	add:   func(a, b color.Color, _ bool) (color.Color, bool) { return addColor(a, b), true },
}

// addColor sums two colours in premultiplied sRGB, alpha too, each
// channel kept to its range.
func addColor(a, b color.Color) color.Color {
	sa, sb := a.SRGB(), b.SRGB()
	alpha := clampf(a.A+b.A, 0, 1)
	var out [3]float32
	if alpha > 0 {
		for i := range out {
			out[i] = clampf((sa[i]*a.A+sb[i]*b.A)/alpha, 0, 1)
		}
	}
	c := color.FromSRGB(out)
	c.A = alpha
	return c
}

// lerpColor interpolates in premultiplied sRGB, as Chrome does for
// colours given as hex, rgb() or names.
func lerpColor(a, b color.Color, t float32) color.Color {
	sa, sb := a.SRGB(), b.SRGB()
	alpha := clampf(lerpf(a.A, b.A, t), 0, 1)
	var out [3]float32
	if alpha > 0 {
		for i := range out {
			out[i] = clampf(lerpf(sa[i]*a.A, sb[i]*b.A, t)/alpha, 0, 1)
		}
	}
	c := color.FromSRGB(out)
	c.A = alpha
	return c
}

// lengths interpolates length-percentages by computed value: px and %
// apart, a calc() of min() or max() as a sum of the two scaled; a
// keyword flips unless both are the same one. A fr interpolates with a
// fr.
func lengths(nonNegative bool) interp[style.Length] {
	return interp[style.Length]{
		lerp:  func(a, b style.Length, t float32) (style.Length, bool) { return lerpLength(a, b, t, nonNegative) },
		equal: same[style.Length],
		add:   func(a, b style.Length, _ bool) (style.Length, bool) { return addLength(a, b) },
	}
}

// addLength sums two lengths of one kind; keywords don't add up.
func addLength(a, b style.Length) (style.Length, bool) {
	switch {
	case a.Kind != b.Kind:
		return a, false
	case a.Kind == style.Fr:
		return style.Length{Kind: style.Fr, Px: a.Px + b.Px}, true
	case a.Kind != style.Fixed:
		return a, false
	}
	return a.Plus(b), true
}

//nolint:gochecknoglobals // interpolations, fixed
var (
	anyLength  = lengths(false)
	sizeLength = lengths(true)
)

func lerpLength(a, b style.Length, t float32, nonNegative bool) (style.Length, bool) {
	if a.Kind != b.Kind {
		return a, false
	}
	switch a.Kind {
	case style.Fixed:
	case style.Fr:
		return style.Length{Kind: style.Fr, Px: max(lerpf(a.Px, b.Px, t), 0)}, true
	case style.Auto, style.MinContent, style.MaxContent, style.FitContent, style.None, style.Stretch:
		return a, a == b
	}
	var none unique.Handle[style.Calc]
	if a.Calc != none || b.Calc != none {
		return a.Mix(b, t), true
	}
	l := style.Length{Kind: style.Fixed, Px: lerpf(a.Px, b.Px, t), Percent: lerpf(a.Percent, b.Percent, t),
		IsPercent: a.IsPercent || b.IsPercent}
	if nonNegative {
		switch {
		case !l.IsPercent:
			l.Px = max(l.Px, 0)
		case l.Px == 0:
			l.Percent = max(l.Percent, 0)
		}
	}
	return l, true
}

// pairs interpolates a pair of values both ways or not at all.
func pairs[T any](each interp[T]) interp[style.Size[T]] {
	return interp[style.Size[T]]{
		lerp: func(a, b style.Size[T], t float32) (style.Size[T], bool) {
			w, okW := each.lerp(a.Width, b.Width, t)
			h, okH := each.lerp(a.Height, b.Height, t)
			return style.Size[T]{Width: w, Height: h}, okW && okH
		},
		equal: func(a, b style.Size[T]) bool { return each.equal(a.Width, b.Width) && each.equal(a.Height, b.Height) },
		add: func(a, b style.Size[T], accumulate bool) (style.Size[T], bool) {
			if each.add == nil {
				return a, false
			}
			w, okW := each.add(a.Width, b.Width, accumulate)
			h, okH := each.add(a.Height, b.Height, accumulate)
			return style.Size[T]{Width: w, Height: h}, okW && okH
		},
	}
}

// sides interpolates the four sides of a value, all or none.
func sides[T any](each interp[T]) interp[style.Sides[T]] {
	return interp[style.Sides[T]]{
		lerp: func(a, b style.Sides[T], t float32) (style.Sides[T], bool) {
			var out style.Sides[T]
			ok := true
			for i := range 4 {
				v, k := each.lerp(*sideOf(&a, i), *sideOf(&b, i), t)
				*sideOf(&out, i), ok = v, ok && k
			}
			return out, ok
		},
		equal: func(a, b style.Sides[T]) bool {
			for i := range 4 {
				if !each.equal(*sideOf(&a, i), *sideOf(&b, i)) {
					return false
				}
			}
			return true
		},
		add: func(a, b style.Sides[T], accumulate bool) (style.Sides[T], bool) {
			var out style.Sides[T]
			ok := each.add != nil
			for i := 0; ok && i < 4; i++ {
				*sideOf(&out, i), ok = each.add(*sideOf(&a, i), *sideOf(&b, i), accumulate)
			}
			return out, ok
		},
	}
}

// fromStart is a position's offset from its start edge: one from the end
// is calc(100% - offset), as Chrome computes it.
func fromStart(l style.Length, fromEnd bool) style.Length {
	if !fromEnd {
		return l
	}
	from := style.Percent(100).Less(l)
	from.IsPercent = true
	return from
}

// positions interpolates background, mask and object positions, an
// offset from the end edge first made one from the start.
//
//nolint:gochecknoglobals // an interpolation, fixed
var positions = interp[style.BackgroundPosition]{
	lerp: func(a, b style.BackgroundPosition, t float32) (style.BackgroundPosition, bool) {
		if a == b {
			return a, true
		}
		x, okX := lerpLength(fromStart(a.X, a.FromRight), fromStart(b.X, b.FromRight), t, false)
		y, okY := lerpLength(fromStart(a.Y, a.FromBottom), fromStart(b.Y, b.FromBottom), t, false)
		return style.BackgroundPosition{X: x, Y: y}, okX && okY
	},
	equal: same[style.BackgroundPosition],
	add: func(a, b style.BackgroundPosition, _ bool) (style.BackgroundPosition, bool) {
		x, okX := addAxis(a.X, a.FromRight, b.X, b.FromRight)
		y, okY := addAxis(a.Y, a.FromBottom, b.Y, b.FromBottom)
		return style.BackgroundPosition{X: x, Y: y}, okX && okY
	},
}

// addAxis sums two offsets along a position's axis, each made one from
// the start; an axis neither sets (the other one of background-position-x
// or -y) stays unset.
func addAxis(a style.Length, aFromEnd bool, b style.Length, bFromEnd bool) (style.Length, bool) {
	if a.Kind == style.Auto && b.Kind == style.Auto {
		return a, true
	}
	return addLength(fromStart(a, aFromEnd), fromStart(b, bFromEnd))
}

// backgroundSizes interpolates a width and a height, auto with auto; cover
// and contain flip.
//
//nolint:gochecknoglobals // an interpolation, fixed
var backgroundSizes = interp[style.BackgroundSize]{
	lerp: func(a, b style.BackgroundSize, t float32) (style.BackgroundSize, bool) {
		if a.Scale != style.ScaleNone || b.Scale != style.ScaleNone {
			return a, a == b
		}
		s, ok := pairs(sizeLength).lerp(style.Size[style.Length]{Width: a.Width, Height: a.Height},
			style.Size[style.Length]{Width: b.Width, Height: b.Height}, t)
		return style.BackgroundSize{Width: s.Width, Height: s.Height}, ok
	},
	equal: same[style.BackgroundSize],
	add: func(a, b style.BackgroundSize, _ bool) (style.BackgroundSize, bool) {
		if a.Scale != style.ScaleNone || b.Scale != style.ScaleNone {
			return a, false
		}
		width, okWidth := addSizeAxis(a.Width, b.Width)
		height, okHeight := addSizeAxis(a.Height, b.Height)

		return style.BackgroundSize{Width: width, Height: height}, okWidth && okHeight
	},
}

// addSizeAxis sums a background size's width or height: auto with auto
// stays auto, and auto adds to no length.
func addSizeAxis(a, b style.Length) (style.Length, bool) {
	if a.Kind == style.Auto && b.Kind == style.Auto {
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
var shadows = interp[[]style.Shadow]{lerp: lerpShadows, equal: slices.Equal[[]style.Shadow], add: addShadows}

// addShadows puts b's shadows after a's; accumulated, it sums them shadow
// by shadow, the shorter list padded with transparent ones, an inset
// against an outer one putting them after.
func addShadows(a, b []style.Shadow, accumulate bool) ([]style.Shadow, bool) {
	if !accumulate {
		return slices.Concat(a, b), true
	}
	out := make([]style.Shadow, max(len(a), len(b)))
	for i := range out {
		var x, y style.Shadow
		switch {
		case i < len(a) && i < len(b):
			x, y = a[i], b[i]
		case i < len(a):
			x, y = a[i], style.Shadow{Inset: a[i].Inset}
		default:
			x, y = style.Shadow{Inset: b[i].Inset}, b[i]
		}
		if x.Inset != y.Inset {
			return slices.Concat(a, b), true
		}
		out[i] = style.Shadow{X: x.X + y.X, Y: x.Y + y.Y, Blur: x.Blur + y.Blur, Spread: x.Spread + y.Spread,
			Color: addColor(x.Color, y.Color), Inset: x.Inset}
	}
	return out, true
}

func lerpShadows(a, b []style.Shadow, t float32) ([]style.Shadow, bool) {
	if len(a) == 0 && len(b) == 0 {
		return nil, true
	}
	out := make([]style.Shadow, max(len(a), len(b)))
	for i := range out {
		var x, y style.Shadow
		switch {
		case i < len(a) && i < len(b):
			x, y = a[i], b[i]
		case i < len(a):
			x, y = a[i], style.Shadow{Inset: a[i].Inset}
		default:
			x, y = style.Shadow{Inset: b[i].Inset}, b[i]
		}
		if x.Inset != y.Inset {
			return a, false
		}
		out[i] = style.Shadow{
			X: lerpf(x.X, y.X, t), Y: lerpf(x.Y, y.Y, t),
			Blur: max(lerpf(x.Blur, y.Blur, t), 0), Spread: lerpf(x.Spread, y.Spread, t),
			Color: lerpColor(x.Color, y.Color, t), Inset: x.Inset,
		}
	}
	return out, true
}

//nolint:gochecknoglobals // an interpolation, fixed
var transforms = interp[[]style.TransformOp]{
	lerp: func(a, b []style.TransformOp, t float32) ([]style.TransformOp, bool) {
		return lerpTransform(a, b, t), true
	},
	equal: slices.Equal[[]style.TransformOp],
	add:   addTransforms,
}

// translations interpolate translate's lengths, none as 0px 0px, and add
// up either way.
//
//nolint:gochecknoglobals // an interpolation, fixed
var translations = interp[style.Translation]{
	lerp: func(a, b style.Translation, t float32) (style.Translation, bool) {
		if !a.Set && !b.Set {
			return a, true
		}
		a, b = translation(a), translation(b)
		x, okX := lerpLength(a.X, b.X, t, false)
		y, okY := lerpLength(a.Y, b.Y, t, false)
		z := lerpf(a.Z, b.Z, t)
		return style.Translation{X: x, Y: y, Z: z, Set: true}, okX && okY
	},
	equal: same[style.Translation],
	add: func(a, b style.Translation, _ bool) (style.Translation, bool) {
		switch {
		case !a.Set:
			return b, true
		case !b.Set:
			return a, true
		}
		x, okX := addLength(a.X, b.X)
		y, okY := addLength(a.Y, b.Y)
		return style.Translation{X: x, Y: y, Z: a.Z + b.Z, Set: true}, okX && okY
	},
}

func translation(t style.Translation) style.Translation {
	if t.Set {
		return t
	}
	return style.Translation{X: style.Px(0), Y: style.Px(0), Set: true}
}

// rotations interpolate rotate's angle about one axis, none as 0deg, and
// turn between two axes by the shortest way (rotate3d.go); added, they
// sum about one axis and follow each other about two.
//
//nolint:gochecknoglobals // an interpolation, fixed
var rotations = interp[style.Rotation]{
	lerp:  lerpRotation,
	equal: same[style.Rotation],
	add:   addRotation,
}

// scalings interpolate scale's factors, none as 1 1; added or accumulated
// they multiply, as Chrome has them.
//
//nolint:gochecknoglobals // an interpolation, fixed
var scalings = interp[style.Scaling]{
	lerp: func(a, b style.Scaling, t float32) (style.Scaling, bool) {
		if !a.Set && !b.Set {
			return a, true
		}
		a, b = scaling(a), scaling(b)
		x := lerpf(a.X, b.X, t)
		y := lerpf(a.Y, b.Y, t)
		z := lerpf(a.Z, b.Z, t)
		return style.Scaling{X: x, Y: y, Z: z, Set: true}, true
	},
	equal: same[style.Scaling],
	add: func(a, b style.Scaling, _ bool) (style.Scaling, bool) {
		if !a.Set && !b.Set {
			return a, true
		}
		a, b = scaling(a), scaling(b)
		return style.Scaling{X: a.X * b.X, Y: a.Y * b.Y, Z: a.Z * b.Z, Set: true}, true
	},
}

func scaling(s style.Scaling) style.Scaling {
	if s.Set {
		return s
	}
	return style.Scaling{X: 1, Y: 1, Z: 1, Set: true}
}

// addTransforms puts b's functions after a's; accumulated, two lists of
// the same functions sum function by function (scales by how far each is
// from one), as Chrome does, and others are put after too.
func addTransforms(a, b []style.TransformOp, accumulate bool) ([]style.TransformOp, bool) {
	if !accumulate || !sameKinds(a, b) {
		return slices.Concat(a, b), true
	}
	out := make([]style.TransformOp, len(a))
	for i := range a {
		out[i] = accumulateOp(a[i], b[i])
	}
	return out, true
}

func accumulateOp(a, b style.TransformOp) style.TransformOp {
	switch a.Kind {
	case style.Translate:
		return style.TransformOp{Kind: style.Translate, X: a.X.Plus(b.X), Y: a.Y.Plus(b.Y), Depth: a.Depth + b.Depth}
	case style.ScaleOp:
		factors := [6]float32{a.A[0] + b.A[0] - 1, a.A[1] + b.A[1] - 1}
		return style.TransformOp{Kind: style.ScaleOp, A: factors, Depth: a.Depth + b.Depth}
	case style.Rotate:
		turn, _ := addRotation(turnOfOp(a), turnOfOp(b), true)
		return style.TransformOp{Kind: style.Rotate, A: [6]float32{turn.Deg * math.Pi / 180}, Axis: turn.Axis}
	case style.Matrix3D:
		ma, _ := a.Matrix4(geom.Vec2{}, true)
		mb, _ := b.Matrix4(geom.Vec2{}, true)
		return matrix3DOp(ma.Times(mb))
	case style.Perspective:
		return b
	case style.Matrix:
		x, y := decompose(a.A), decompose(b.A)
		return style.TransformOp{Kind: style.Matrix, A: recompose(decomposed{
			tx: x.tx + y.tx, ty: x.ty + y.ty, angle: x.angle + y.angle, sx: x.sx + y.sx - 1, sy: x.sy + y.sy - 1,
			k: x.k + y.k,
		})}
	case style.Skew:
		// angle by angle, as below
	}
	out := style.TransformOp{Kind: a.Kind}
	for i := range out.A {
		out.A[i] = a.A[i] + b.A[i]
	}
	return out
}

// lineHeights interpolates a number with a number and a length with a
// length; normal, or one against the other, flips.
//
//nolint:gochecknoglobals // an interpolation, fixed
var lineHeights = interp[style.LineHeight]{
	lerp: func(a, b style.LineHeight, t float32) (style.LineHeight, bool) {
		switch {
		case a.Normal || b.Normal:
			return a, a == b
		case a.Factor != 0 && b.Factor != 0:
			return style.LineHeight{Factor: max(lerpf(a.Factor, b.Factor, t), 0)}, true
		case a.Factor == 0 && b.Factor == 0:
			return style.LineHeight{Px: max(lerpf(a.Px, b.Px, t), 0)}, true
		}
		return a, false
	},
	equal: same[style.LineHeight],
}

// tabSizes interpolate numbers with numbers and lengths with lengths.
//
//nolint:gochecknoglobals // an interpolation, fixed
var tabSizes = interp[style.TabSize]{
	lerp: func(a, b style.TabSize, t float32) (style.TabSize, bool) {
		if a.Length != b.Length {
			return a, false
		}
		return style.TabSize{Spaces: lerpf(a.Spaces, b.Spaces, t), Px: lerpf(a.Px, b.Px, t), Length: a.Length}, true
	},
	equal: same[style.TabSize],
}

//nolint:gochecknoglobals // an interpolation, fixed
var textSpacings = interp[style.Spacing]{
	lerp: func(a, b style.Spacing, t float32) (style.Spacing, bool) {
		return style.Spacing{Px: lerpf(a.Px, b.Px, t), Percent: lerpf(a.Percent, b.Percent, t)}, true
	},
	equal: same[style.Spacing],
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
}

// imageSlices interpolates border-image-slice side by side, a number with
// a number and a percentage with a percentage; a number against a
// percentage flips.
//
//nolint:gochecknoglobals // an interpolation, fixed
var imageSlices = sides(interp[style.ImageSlice]{
	lerp: func(a, b style.ImageSlice, t float32) (style.ImageSlice, bool) {
		if a.Pct != b.Pct {
			return a, false
		}
		v, ok := numbers(0, math.MaxFloat32).lerp(a.V, b.V, t)
		return style.ImageSlice{V: v, Pct: a.Pct}, ok
	},
	equal: same[style.ImageSlice],
	add: func(a, b style.ImageSlice, _ bool) (style.ImageSlice, bool) {
		if a.Pct != b.Pct {
			return a, false
		}
		return style.ImageSlice{V: a.V + b.V, Pct: a.Pct}, true
	},
})

// imageWidths interpolates border-image-width side by side, a number with
// a number, and lengths, percentages and their mixes with one another,
// their points and their percents each; auto flips.
//
//nolint:gochecknoglobals // an interpolation, fixed
var imageWidths = sides(interp[style.ImageWidth]{
	lerp: func(a, b style.ImageWidth, t float32) (style.ImageWidth, bool) {
		if mixes(a, b) {
			px := lerpf(a.Points(), b.Points(), t)
			pct := lerpf(a.Percent(), b.Percent(), t)
			return style.ImageWidth{Kind: style.WidthMixed, V: px, Pct: pct}, true
		}
		if a.Kind != b.Kind || a.Kind == style.WidthAuto {
			return a, a == b
		}
		return style.ImageWidth{Kind: a.Kind, V: max(lerpf(a.V, b.V, t), 0)}, true
	},
	equal: same[style.ImageWidth],
	add: func(a, b style.ImageWidth, _ bool) (style.ImageWidth, bool) {
		if mixes(a, b) {
			px := a.Points() + b.Points()
			pct := a.Percent() + b.Percent()
			return style.ImageWidth{Kind: style.WidthMixed, V: px, Pct: pct}, true
		}
		if a.Kind != b.Kind || a.Kind == style.WidthAuto {
			return a, false
		}
		return style.ImageWidth{Kind: a.Kind, V: a.V + b.V}, true
	},
})

// mixes reports whether a and b interpolate into a length and a
// percentage together: both sized, and not two of one kind, which keep
// it.
func mixes(a, b style.ImageWidth) bool {
	if !sized(a) || !sized(b) {
		return false
	}
	return a.Kind != b.Kind || a.Kind == style.WidthMixed
}

// sized reports whether w is a length, a percentage or both.
func sized(w style.ImageWidth) bool {
	return w.Kind == style.WidthLength || w.Kind == style.WidthPercent || w.Kind == style.WidthMixed
}

// trackLists interpolates grid-template-columns and -rows: two lists of
// the same repeats of as many tracks, track by track (lerpTrack); their
// line names flip halfway. Where a track is a size and the other's a
// minmax(), the whole list steps halfway, the transition running; a list
// with a repeat(auto-fill) or repeat(auto-fit) doesn't interpolate. Two
// lists of the same repeats add up track by track too.
//
//nolint:gochecknoglobals // an interpolation, fixed
var trackLists = interp[[]style.TrackRepeat]{
	lerp: func(a, b []style.TrackRepeat, t float32) ([]style.TrackRepeat, bool) {
		if repeatsAuto(a) || repeatsAuto(b) {
			return a, false
		}
		names := a
		if t >= 0.5 {
			names = b
		}
		out, ok := pairTrackLists(a, b, names, func(x, y style.Track) (style.Track, bool) {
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
	add: func(a, b []style.TrackRepeat, _ bool) ([]style.TrackRepeat, bool) {
		return pairTrackLists(a, b, b, addTrack)
	},
	equal: func(a, b []style.TrackRepeat) bool {
		return slices.EqualFunc(a, b, func(x, y style.TrackRepeat) bool {
			return x.Count == y.Count && slices.Equal(x.Tracks, y.Tracks) &&
				slices.EqualFunc(x.Names, y.Names, slices.Equal[[]string]) &&
				slices.Equal(x.Before, y.Before) && slices.Equal(x.After, y.After)
		})
	},
}

// repeatsAuto reports whether the list has a repeat(auto-fill) or a
// repeat(auto-fit).
func repeatsAuto(list []style.TrackRepeat) bool {
	return slices.ContainsFunc(list, func(r style.TrackRepeat) bool { return r.Count < 0 })
}

// sameRepeats reports whether a and b have the same repeats of as many
// tracks, whatever the tracks.
func sameRepeats(a, b []style.TrackRepeat) bool {
	return slices.EqualFunc(a, b, func(x, y style.TrackRepeat) bool {
		return x.Count == y.Count && len(x.Tracks) == len(y.Tracks)
	})
}

// pairTrackLists combines a's tracks with b's, one by one, the line
// names names has: false where the two lists have not the same repeats
// of as many tracks, or where two tracks don't combine.
func pairTrackLists(
	a, b, names []style.TrackRepeat,
	combine func(x, y style.Track) (style.Track, bool),
) ([]style.TrackRepeat, bool) {
	if len(a) != len(b) || len(a) == 0 {
		return a, false
	}
	out := make([]style.TrackRepeat, len(a))
	for i := range a {
		x, y := a[i], b[i]
		if x.Count != y.Count || len(x.Tracks) != len(y.Tracks) {
			return a, false
		}
		out[i] = style.TrackRepeat{
			Count:    x.Count,
			Repeated: x.Repeated,
			Tracks:   make([]style.Track, len(x.Tracks)),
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
func lerpTrack(a, b style.Track, t float32) (style.Track, bool) {
	if isMinmax(a) != isMinmax(b) {
		return a, false
	}
	lo := lerpBreadth(a.Min, b.Min, t)
	hi := lerpBreadth(a.Max, b.Max, t)
	return style.Track{Min: lo, Max: hi}, true
}

// addTrack adds two tracks of one kind breadth by breadth (addBreadth);
// a size and a minmax() don't add up.
func addTrack(a, b style.Track) (style.Track, bool) {
	if isMinmax(a) != isMinmax(b) {
		return a, false
	}
	lo := addBreadth(a.Min, b.Min)
	hi := addBreadth(a.Max, b.Max)
	return style.Track{Min: lo, Max: hi}, true
}

// addBreadth is b added to a, as Chrome adds two track breadths: lengths
// and percentages together, flexible ones together, fit-content() by its
// limit; b alone where the two don't add up, a keyword's place.
func addBreadth(a, b style.Length) style.Length {
	if a.Kind == style.FitContent && b.Kind == style.FitContent {
		a.Kind = style.Fixed
		b.Kind = style.Fixed
		limit, _ := addLength(a, b)
		limit.Kind = style.FitContent
		return limit
	}
	if sum, ok := addLength(a, b); ok {
		return sum
	}
	return b
}

// isMinmax reports whether the track is a minmax(): a size is its own
// minimum and maximum.
func isMinmax(track style.Track) bool { return track.Min != track.Max }

// lerpBreadth interpolates two breadths of a track: lengths and
// percentages together, flexible ones together, fit-content() by its
// limit. Two others flip halfway, alone, the rest of the list moving.
func lerpBreadth(a, b style.Length, t float32) style.Length {
	if a.Kind == style.FitContent && b.Kind == style.FitContent {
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
func lerpFitContent(a, b style.Length, t float32) style.Length {
	a.Kind = style.Fixed
	b.Kind = style.Fixed
	limit, _ := lerpLength(a, b, t, true)
	limit.Kind = style.FitContent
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
var clipPaths = interp[style.ClipPath]{
	lerp: func(a, b style.ClipPath, t float32) (style.ClipPath, bool) {
		switch {
		case a.Shape == style.ShapePath && b.Shape == style.ShapePath:
			return lerpPathShape(a, b, t)
		case a.Shape == style.ShapeShape && b.Shape == style.ShapeShape:
			return lerpShapeFunction(a, b, t)
		case a.Shape == style.ShapePath && b.Shape == style.ShapeShape:
			return lerpShapeFunction(pathAsShape(a, b), b, t)
		case a.Shape == style.ShapeShape && b.Shape == style.ShapePath:
			return lerpShapeFunction(a, pathAsShape(b, a), t)
		case a.Ref != "" || b.Ref != "":
			return a, false
		case hasRadiusKeyword(&a) || hasRadiusKeyword(&b):
			return a, false
		case !shapesAlike(&a, &b):
			return a, false
		case a.Shape == style.ShapeNone:
			return a, true
		}
		return lerpClip(&a, &b, t), true
	},
	equal: func(a, b style.ClipPath) bool { return a.Equal(&b) },
	add:   addClip,
}

func shapesAlike(a, b *style.ClipPath) bool {
	if a.Shape != b.Shape || a.Box != b.Box || a.EvenOdd != b.EvenOdd {
		return false
	}
	switch a.Shape {
	case style.ShapeCircle, style.ShapeEllipse:
		for i := range a.Radius {
			if a.Radius[i].Side != b.Radius[i].Side {
				return false
			}
		}
	case style.ShapePolygon:
		return len(a.Points) == len(b.Points)
	case style.ShapeNone, style.ShapePath, style.ShapeShape:
		return a.Equal(b)
	case style.ShapeInset:
	}
	return true
}

// filters interpolates filter lists function by function when one list
// starts with the other's functions, the shorter, or none, taking the
// neutral value of each it lacks (decision 0118); other lists flip.
//
//nolint:gochecknoglobals // an interpolation, fixed
var filters = interp[[]style.Filter]{lerp: lerpFilters, equal: slices.Equal[[]style.Filter], add: addFilters}

// addFilters puts b's functions after a's; accumulated, two lists of the
// same functions sum function by function (from each's neutral value),
// and others are put after too.
func addFilters(a, b []style.Filter, accumulate bool) ([]style.Filter, bool) {
	if !accumulate || !sameFilterKinds(a, b) || slices.ContainsFunc(a, isFilterURL) {
		return slices.Concat(a, b), true
	}
	out := make([]style.Filter, len(a))
	for i := range a {
		x, y := a[i], b[i]
		out[i] = style.Filter{Kind: x.Kind, Amount: x.Amount + y.Amount - neutralFilter(x.Kind).Amount}
		if x.Kind == style.DropShadow {
			out[i].Shadow = style.Shadow{X: x.Shadow.X + y.Shadow.X, Y: x.Shadow.Y + y.Shadow.Y,
				Blur: x.Shadow.Blur + y.Shadow.Blur, Color: addColor(x.Shadow.Color, y.Shadow.Color)}
		}
	}
	return out, true
}

func isFilterURL(f style.Filter) bool { return f.Kind == style.FilterURL }

func sameFilterKinds(a, b []style.Filter) bool {
	return slices.EqualFunc(a, b, func(x, y style.Filter) bool { return x.Kind == y.Kind })
}

func lerpFilters(a, b []style.Filter, t float32) ([]style.Filter, bool) {
	n := max(len(a), len(b))
	if n == 0 {
		return nil, true
	}
	out := make([]style.Filter, n)
	for i := range n {
		var x, y style.Filter
		switch {
		case i < len(a) && i < len(b):
			x, y = a[i], b[i]
		case i < len(a):
			x, y = a[i], neutralFilter(a[i].Kind)
		default:
			x, y = neutralFilter(b[i].Kind), b[i]
		}
		if x.Kind != y.Kind || x.Kind == style.FilterURL && x.Ref != y.Ref {
			return a, false
		}
		out[i] = style.Filter{Ref: x.Ref, Kind: x.Kind, Amount: lerpf(x.Amount, y.Amount, t)}
		if x.Kind == style.DropShadow {
			out[i].Shadow = style.Shadow{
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
func clampedFilter(f style.Filter) style.Filter {
	switch f.Kind {
	case style.Grayscale, style.Invert, style.OpacityFilter, style.Sepia:
		f.Amount = min(max(f.Amount, 0), 1)
	case style.Brightness, style.Contrast, style.Saturate, style.Blur:
		f.Amount = max(f.Amount, 0)
	case style.DropShadow:
		f.Shadow.Blur = max(f.Shadow.Blur, 0)
	case style.HueRotate, style.FilterURL:
	}
	return f
}

// neutralFilter is the function of kind that changes nothing.
func neutralFilter(kind style.FilterKind) style.Filter {
	switch kind {
	case style.Brightness, style.Contrast, style.OpacityFilter, style.Saturate:
		return style.Filter{Kind: kind, Amount: 1}
	case style.Blur, style.Grayscale, style.HueRotate, style.Invert, style.Sepia, style.DropShadow, style.FilterURL:
	}
	return style.Filter{Kind: kind}
}
