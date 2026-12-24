//ember:token-free
package css

import (
	"math"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
)

// The last entries of the table described (ember#882, step 8): a container
// type, the intrinsic sizes, a clip margin, the scrollbar's colours, an
// origin with its depth, visibility, z-index and the border spacing. The
// words of aspect-ratio, contain and the scroll flags are plain.

// describedContainerType is container-type, a flagged family: its kind and its
// scroll-state stored and inherited together, still when animated.
func describedContainerType() describedFlagged[specifiedContainerType, specifiedContainerType] {
	return describedFlagged[specifiedContainerType, specifiedContainerType]{
		resolve: func(_ *ctx, s specifiedContainerType) specifiedContainerType { return s },
		store: func(c *computed.Computed, v specifiedContainerType) {
			c.ContainerType, c.ContainerScrollState = v.Kind, v.ScrollState
		},
		inherit: func(dst, src *computed.Computed) {
			dst.ContainerType, dst.ContainerScrollState = src.ContainerType, src.ContainerScrollState
		},
		anim: anim{kind: discrete},
	}
}

// resolveIntrinsicSize is s on the element.
func (x *ctx) resolveIntrinsicSize(s specifiedIntrinsicSize) computed.IntrinsicSize {
	size := computed.IntrinsicSize{Auto: s.Auto}
	if s.None {
		return size
	}
	size.Fixed = true
	size.Px = x.resolveLength(s.Length).Px

	return size
}

// resolveClipMargin is s on the element.
func (x *ctx) resolveClipMargin(s specifiedClipping) computed.ClipMargin {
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
func (x *ctx) resolveScrollbarColour(s specifiedScrollbarColour) computedScrollbarColour {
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
func describedScrollbarColour() describedFlagged[specifiedScrollbarColour, computedScrollbarColour] {
	return describedFlagged[specifiedScrollbarColour, computedScrollbarColour]{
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
func (x *ctx) resolveOrigin(s specifiedOrigin) computedOrigin {
	o := computedOrigin{at: computed.Size[computed.Length]{Width: x.resolveLength(s.X), Height: x.resolveLength(s.Y)}}
	if s.Depth {
		o.z = x.resolveLength(s.Z).Px
	}

	return o
}

// describedOrigin is transform-origin, a flagged family: the origin and its
// depth stored and inherited together, moving as a pair of lengths and a
// depth (withDepthMoving).
func describedOrigin() describedFlagged[specifiedOrigin, computedOrigin] {
	get := func(c *computed.Computed) *computed.Size[computed.Length] { return &c.TransformOrigin }

	return describedFlagged[specifiedOrigin, computedOrigin]{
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
func describedVisibility() describedFlagged[specifiedVisibility, specifiedVisibility] {
	return describedFlagged[specifiedVisibility, specifiedVisibility]{
		resolve: func(_ *ctx, s specifiedVisibility) specifiedVisibility { return s },
		store: func(c *computed.Computed, v specifiedVisibility) {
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
func (x *ctx) resolveZIndex(s specifiedZIndex) computedZIndex {
	if s.Auto {
		return computedZIndex{auto: true}
	}

	return computedZIndex{n: x.resolveWhole(s.N)}
}

// describedZIndex is z-index, a flagged family: the number and whether it is
// auto stored and inherited together; two numbers move as integers, auto
// at either end flips.
func describedZIndex() describedFlagged[specifiedZIndex, computedZIndex] {
	return describedFlagged[specifiedZIndex, computedZIndex]{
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
func (x *ctx) resolveBorderSpacing(s specifiedBorderSpacing) [2]float32 {
	return [2]float32{x.resolveLength(s[0]).Px, x.resolveLength(s[1]).Px}
}
