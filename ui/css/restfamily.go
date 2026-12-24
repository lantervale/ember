//ember:token-free
package css

import (
	"math"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The last entries of the table described (ember#882, step 8): a container
// type, the intrinsic sizes, a clip margin, the scrollbar's colours, an
// origin with its depth, visibility, z-index and the border spacing. The
// words of aspect-ratio, contain and the scroll flags are plain.

// describedContainerType is container-type, a flagged family: its kind and its
// scroll-state stored and inherited together, still when animated.
func describedContainerType() describedFlagged[values.ContainerType, values.ContainerType] {
	return describedFlagged[values.ContainerType, values.ContainerType]{
		resolve: func(_ *ctx, s values.ContainerType) values.ContainerType { return s },
		store: func(c *computed.Computed, v values.ContainerType) {
			c.ContainerType, c.ContainerScrollState = v.Kind, v.ScrollState
		},
		inherit: func(dst, src *computed.Computed) {
			dst.ContainerType, dst.ContainerScrollState = src.ContainerType, src.ContainerScrollState
		},
		anim: anim{kind: discrete},
	}
}

// resolveIntrinsicSize is s on the element.
func (x *ctx) resolveIntrinsicSize(s values.IntrinsicSize) computed.IntrinsicSize {
	size := computed.IntrinsicSize{Auto: s.Auto}
	if s.None {
		return size
	}
	size.Fixed = true
	size.Px = x.resolveLength(s.Length).Px

	return size
}

// resolveClipMargin is s on the element.
func (x *ctx) resolveClipMargin(s values.Clipping) computed.ClipMargin {
	margin := computed.ClipMargin{Box: s.Box}
	if s.Sized {
		margin.Px = x.resolveLength(s.Length).Px
	}

	return margin
}

// computedScrollbarColour is scrollbar-color computed: whether it colours
// the bar, and the two colours.
type computedScrollbarColour struct {
	coloured     bool
	thumb, track color.Color
}

// resolveScrollbarColour is s on the element. A bare currentcolor computes
// as the transparent black it did before the split (docs/05-ui/10-missing.md).
func (x *ctx) resolveScrollbarColour(s values.ScrollbarColour) computedScrollbarColour {
	if !s.Coloured {
		return computedScrollbarColour{}
	}

	return computedScrollbarColour{
		coloured: true,
		thumb:    x.resolveScrollbarPart(s.Thumb),
		track:    x.resolveScrollbarPart(s.Track),
	}
}

// resolveScrollbarPart is one of scrollbar-color's colours on the element.
func (x *ctx) resolveScrollbarPart(s specifiedColour) color.Color {
	if s.Kind == colourCurrent {
		return color.Color{}
	}

	return x.resolveColour(s, x.c.Color).c
}

// describedScrollbarColour is scrollbar-color, a flagged family: its flag and
// two colours stored and inherited together, flipping halfway when animated.
func describedScrollbarColour() describedFlagged[values.ScrollbarColour, computedScrollbarColour] {
	return describedFlagged[values.ScrollbarColour, computedScrollbarColour]{
		resolve: (*ctx).resolveScrollbarColour,
		store: func(c *computed.Computed, v computedScrollbarColour) {
			c.ScrollbarColored, c.ScrollbarThumb, c.ScrollbarTrack = v.coloured, v.thumb, v.track
		},
		inherit: func(dst, src *computed.Computed) {
			dst.ScrollbarColored, dst.ScrollbarThumb, dst.ScrollbarTrack =
				src.ScrollbarColored, src.ScrollbarThumb, src.ScrollbarTrack
		},
		anim: anim{kind: discrete},
	}
}

// computedOrigin is transform-origin computed: the origin and its depth.
type computedOrigin struct {
	at computed.Size[computed.Length]
	z  float32
}

const kwCollapse = "collapse"

//nolint:gochecknoglobals // the edges' percentages
var originEdges = map[string]float64{kwLeft: 0, kwTop: 0, kwCenter: 50, kwRight: 100, kwBottom: 100}

// resolveOrigin is s on the element.
func (x *ctx) resolveOrigin(s values.Origin) computedOrigin {
	o := computedOrigin{at: computed.Size[computed.Length]{Width: x.resolveLength(s.X), Height: x.resolveLength(s.Y)}}
	if s.Depth {
		o.z = x.resolveLength(s.Z).Px
	}

	return o
}

// describedOrigin is transform-origin, a flagged family: the origin and its
// depth stored and inherited together, moving as a pair of lengths and a
// depth (withDepthMoving).
func describedOrigin() describedFlagged[values.Origin, computedOrigin] {
	get := func(c *computed.Computed) *computed.Size[computed.Length] { return &c.TransformOrigin }

	return describedFlagged[values.Origin, computedOrigin]{
		resolve: (*ctx).resolveOrigin,
		store: func(c *computed.Computed, v computedOrigin) {
			c.TransformOrigin, c.TransformOriginZ = v.at, v.z
		},
		inherit: func(dst, src *computed.Computed) {
			dst.TransformOrigin, dst.TransformOriginZ = src.TransformOrigin, src.TransformOriginZ
		},
		anim: withDepthMoving(pairs(anyLength).on(get)),
	}
}

// describedVisibility is visibility, a flagged family: whether the element
// shows and whether it collapses, stored and inherited together, moving as
// visibility does.
func describedVisibility() describedFlagged[values.Visibility, values.Visibility] {
	return describedFlagged[values.Visibility, values.Visibility]{
		resolve: func(_ *ctx, s values.Visibility) values.Visibility { return s },
		store: func(c *computed.Computed, v values.Visibility) {
			c.Visible, c.Collapse = v.Visible, v.Collapse
		},
		inherit: func(dst, src *computed.Computed) {
			dst.Visible, dst.Collapse = src.Visible, src.Collapse
		},
		anim: visibility.on(func(c *computed.Computed) *bool { return &c.Visible }),
	}
}

// computedZIndex is z-index computed.
type computedZIndex struct {
	auto bool
	n    int
}

// resolveZIndex is s on the element, its math rounded.
func (x *ctx) resolveZIndex(s values.ZIndex) computedZIndex {
	if s.Auto {
		return computedZIndex{auto: true}
	}

	return computedZIndex{n: x.resolveWhole(s.N)}
}

// describedZIndex is z-index, a flagged family: the number and whether it is
// auto stored and inherited together; two numbers move as integers, auto
// at either end flips.
func describedZIndex() describedFlagged[values.ZIndex, computedZIndex] {
	return describedFlagged[values.ZIndex, computedZIndex]{
		resolve: (*ctx).resolveZIndex,
		store: func(c *computed.Computed, v computedZIndex) {
			c.ZAuto, c.ZIndex = v.auto, v.n
		},
		inherit: func(dst, src *computed.Computed) {
			dst.ZIndex, dst.ZAuto = src.ZIndex, src.ZAuto
		},
		anim: anim{
			kind: interpolated,
			lerp: func(dst, a, b *computed.Computed, t float32) bool {
				if a.ZAuto || b.ZAuto {
					return false
				}
				dst.ZIndex, _ = integers(math.MinInt).lerp(a.ZIndex, b.ZIndex, t)
				dst.ZAuto = false

				return true
			},
			equal: func(a, b *computed.Computed) bool { return a.ZIndex == b.ZIndex && a.ZAuto == b.ZAuto },
		},
	}
}

// resolveBorderSpacing is s on the element, in pixels.
func (x *ctx) resolveBorderSpacing(s values.BorderSpacing) [2]float32 {
	return [2]float32{x.resolveLength(s[0]).Px, x.resolveLength(s[1]).Px}
}

// overflow-clip-margin and contain-intrinsic-size, the engine rows their
// readers' files held.

// clipMarginProp is overflow-clip-margin's engine row: its clip box and
// margin resolved on the element, a flip between two.
func clipMarginProp() engineProp {
	get := func(c *computed.Computed) *computed.ClipMargin { return &c.ClipMargin }

	return describedOn(get, (*ctx).resolveClipMargin, flips[computed.ClipMargin]()).engine()
}

// intrinsicSizes interpolates two lengths both auto or both not; any
// other pair flips halfway.
//
//nolint:gochecknoglobals // an interpolation, fixed
var intrinsicSizes = interp[computed.IntrinsicSize]{
	lerp: func(a, b computed.IntrinsicSize, t float32) (computed.IntrinsicSize, bool) {
		if !a.Fixed || !b.Fixed || a.Auto != b.Auto {
			return a, false
		}
		mixed := a
		mixed.Px = max(lerpf(a.Px, b.Px, t), 0)
		return mixed, true
	},
	equal: same[computed.IntrinsicSize],
	add: func(a, b computed.IntrinsicSize, _ bool) (computed.IntrinsicSize, bool) {
		if !a.Fixed || !b.Fixed || a.Auto != b.Auto {
			return a, false
		}
		sum := a
		sum.Px += b.Px
		return sum, true
	},
}

// containIntrinsicProps are contain-intrinsic-size's two engine rows, one
// an axis, interpolated as intrinsicSizes.
func containIntrinsicProps() map[string]engineProp {
	width := func(c *computed.Computed) *computed.IntrinsicSize { return &c.ContainIntrinsic.Width }
	height := func(c *computed.Computed) *computed.IntrinsicSize { return &c.ContainIntrinsic.Height }

	return map[string]engineProp{
		propContainIntrinsicWidth:  describedOn(width, (*ctx).resolveIntrinsicSize, intrinsicSizes).engine(),
		propContainIntrinsicHeight: describedOn(height, (*ctx).resolveIntrinsicSize, intrinsicSizes).engine(),
	}
}

// withDepthMoving has a, how transform-origin's x and y move, also move the
// origin's z with them.
func withDepthMoving(a anim) anim {
	lerp, equal := a.lerp, a.equal
	a.lerp = func(dst, b, c *computed.Computed, t float32) bool {
		ok := lerp(dst, b, c, t)
		dst.TransformOriginZ = lerpf(b.TransformOriginZ, c.TransformOriginZ, t)

		return ok
	}
	a.equal = func(b, c *computed.Computed) bool {
		return equal(b, c) && b.TransformOriginZ == c.TransformOriginZ
	}

	return a
}

// contentVisibilityProp is content-visibility, which animates discretely:
// a transition runs on it only with transition-behavior: allow-discrete.
func contentVisibilityProp() engineProp {
	get := func(c *computed.Computed) *computed.ContentVisibility { return &c.ContentVisibility }
	how := interp[computed.ContentVisibility]{lerp: lerpContentVisibility, equal: same[computed.ContentVisibility]}

	p := describedKeyword(get).engine()
	p.anim = how.on(get)
	p.anim.kind = discrete
	return p
}

// lerpContentVisibility moves between hidden and another value as
// visibility does, the other value shown strictly between the two ends;
// two values neither of them hidden flip halfway.
func lerpContentVisibility(a, b computed.ContentVisibility, t float32) (computed.ContentVisibility, bool) {
	switch {
	case a == b:
		return a, true
	case a != computed.ContentHidden && b != computed.ContentHidden:
		return a, false
	case t <= 0:
		return a, true
	case t >= 1:
		return b, true
	case a == computed.ContentHidden:
		return b, true
	}
	return a, true
}
