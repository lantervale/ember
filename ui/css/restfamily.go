package css

import (
	"math"
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// The last entries of the table described (ember#882, step 8): a container
// type, the intrinsic sizes, a clip margin, the scrollbar's colours, an
// origin with its depth, visibility, z-index and the border spacing. The
// words of aspect-ratio, contain and the scroll flags are plain.

// specifiedContainerType is container-type as declared: its kind, and whether
// scroll-state is in it.
type specifiedContainerType struct {
	kind        computed.ContainerType
	scrollState bool
}

// readContainerType reads container-type's words, in any order.
func readContainerType(v []Component) (specifiedContainerType, bool) {
	var s specifiedContainerType
	for _, c := range v {
		switch {
		case isWord(c, "size"):
			s.kind = computed.ContainerSize
		case isWord(c, kwInlineSize):
			s.kind = computed.ContainerInlineSize
		case isWord(c, kwScrollState):
			s.scrollState = true
		}
	}

	return s, len(v) > 0
}

// describedContainerType is container-type, a flagged family: its kind and its
// scroll-state stored and inherited together, still when animated.
func describedContainerType() describedFlagged[specifiedContainerType, specifiedContainerType] {
	return describedFlagged[specifiedContainerType, specifiedContainerType]{
		read:    readContainerType,
		resolve: func(_ *ctx, s specifiedContainerType) specifiedContainerType { return s },
		store: func(c *computed.Computed, v specifiedContainerType) {
			c.ContainerType, c.ContainerScrollState = v.kind, v.scrollState
		},
		inherit: func(dst, src *computed.Computed) {
			dst.ContainerType, dst.ContainerScrollState = src.ContainerType, src.ContainerScrollState
		},
		anim: anim{kind: discrete},
	}
}

// specifiedIntrinsicSize is one axis of contain-intrinsic-size as declared:
// auto or not, then none or a length.
type specifiedIntrinsicSize struct {
	auto   bool
	none   bool
	length specifiedLength
}

// readIntrinsicSize reads auto, then none or a length.
func readIntrinsicSize(v []Component) (specifiedIntrinsicSize, bool) {
	var s specifiedIntrinsicSize
	if len(v) > 0 && isWord(v[0], kwAuto) {
		s.auto = true
		v = v[1:]
	}
	if len(v) == 0 {
		return s, false
	}
	if isWord(v[0], kwNone) {
		s.none = true

		return s, true
	}
	length, ok := readLength(v[0])
	s.length = length

	return s, ok
}

// resolveIntrinsicSize is s on the element.
func (x *ctx) resolveIntrinsicSize(s specifiedIntrinsicSize) computed.IntrinsicSize {
	size := computed.IntrinsicSize{Auto: s.auto}
	if s.none {
		return size
	}
	size.Fixed = true
	size.Px = x.resolveLength(s.length).Px

	return size
}

// specifiedClipping is overflow-clip-margin as declared: a visual box, a
// length, or both.
type specifiedClipping struct {
	box    computed.ClipBox
	length specifiedLength
	sized  bool
}

// readClipMargin reads the box and the length of an overflow-clip-margin.
func readClipMargin(v []Component) (specifiedClipping, bool) {
	box, length, err := clipMarginParts(v)
	if err != nil {
		return specifiedClipping{}, false
	}
	var s specifiedClipping
	if box != nil {
		s.box = clipBoxes[strings.ToLower(box.Text)]
	}
	if length == nil {
		return s, true
	}
	s.length, s.sized = readLength(*length)
	if !s.sized {
		return s, false
	}

	return s, true
}

// resolveClipMargin is s on the element.
func (x *ctx) resolveClipMargin(s specifiedClipping) computed.ClipMargin {
	margin := computed.ClipMargin{Box: s.box}
	if s.sized {
		margin.Px = x.resolveLength(s.length).Px
	}

	return margin
}

// specifiedScrollbarColour is scrollbar-color as declared: auto, or the
// thumb's colour then the track's.
type specifiedScrollbarColour struct {
	coloured     bool
	thumb, track specifiedColour
}

// computedScrollbarColour is scrollbar-color computed: whether it colours
// the bar, and the two colours.
type computedScrollbarColour struct {
	coloured     bool
	thumb, track color.Color
}

// readScrollbarColour reads auto, or two colours.
func readScrollbarColour(v []Component) (specifiedScrollbarColour, bool) {
	if len(v) != 2 {
		return specifiedScrollbarColour{}, len(v) == 1
	}
	read := readColourValue(false)
	thumb, okThumb := read(v[0])
	track, okTrack := read(v[1])

	return specifiedScrollbarColour{coloured: true, thumb: thumb, track: track}, okThumb && okTrack
}

// resolveScrollbarColour is s on the element. A bare currentcolor computes
// as the transparent black it did before the split (docs/05-ui/10-missing.md).
func (x *ctx) resolveScrollbarColour(s specifiedScrollbarColour) computedScrollbarColour {
	if !s.coloured {
		return computedScrollbarColour{}
	}

	return computedScrollbarColour{
		coloured: true,
		thumb:    x.resolveScrollbarPart(s.thumb),
		track:    x.resolveScrollbarPart(s.track),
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
		read:    readScrollbarColour,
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

// specifiedOrigin is transform-origin as declared: its x and y, an edge
// word as its percentage, and its z when given.
type specifiedOrigin struct {
	x, y  specifiedLength
	z     specifiedLength
	depth bool
}

// computedOrigin is transform-origin computed: the origin and its depth.
type computedOrigin struct {
	at computed.Size[computed.Length]
	z  float32
}

const kwCollapse = "collapse"

//nolint:gochecknoglobals // the edges' percentages
var originEdges = map[string]float64{kwLeft: 0, kwTop: 0, kwCenter: 50, kwRight: 100, kwBottom: 100}

// originEdge is one value of an origin: an edge word as its percentage,
// else a length.
func originEdge(c Component) (specifiedLength, bool) {
	if c.Kind == Ident {
		percent, ok := originEdges[strings.ToLower(c.Text)]

		return values.NewSize(computed.Fixed, values.Pct(percent)), ok
	}

	return readLength(c)
}

// readOrigin reads one or two values of an origin, a y edge first or an x
// edge second turned round, then its depth.
func readOrigin(v []Component) (specifiedOrigin, bool) {
	v = items(v)
	half := values.NewSize(computed.Fixed, values.Pct(50))
	s := specifiedOrigin{x: half, y: half}
	switch len(v) {
	case 0:
		return s, false
	case 1:
		at, ok := originEdge(v[0])
		if isWord(v[0], kwTop, kwBottom) {
			s.y = at
		} else {
			s.x = at
		}

		return s, ok
	}

	first, second := v[0], v[1]
	if isWord(first, kwTop, kwBottom) || isWord(second, kwLeft, kwRight) {
		first, second = second, first
	}
	var okX, okY bool
	s.x, okX = originEdge(first)
	s.y, okY = originEdge(second)
	if len(v) < 3 {
		return s, okX && okY
	}
	var okZ bool
	s.z, okZ = readLength(v[2])
	s.depth = true

	return s, okX && okY && okZ
}

// resolveOrigin is s on the element.
func (x *ctx) resolveOrigin(s specifiedOrigin) computedOrigin {
	o := computedOrigin{at: computed.Size[computed.Length]{Width: x.resolveLength(s.x), Height: x.resolveLength(s.y)}}
	if s.depth {
		o.z = x.resolveLength(s.z).Px
	}

	return o
}

// describedOrigin is transform-origin, a flagged family: the origin and its
// depth stored and inherited together, moving as a pair of lengths and a
// depth (withDepthMoving).
func describedOrigin() describedFlagged[specifiedOrigin, computedOrigin] {
	get := func(c *computed.Computed) *computed.Size[computed.Length] { return &c.TransformOrigin }

	return describedFlagged[specifiedOrigin, computedOrigin]{
		read:    readOrigin,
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

// specifiedVisibility is visibility as declared: visible, hidden, or collapse.
type specifiedVisibility struct {
	visible, collapse bool
}

// readVisibility reads visibility's word.
func readVisibility(c Component) (specifiedVisibility, bool) {
	s := specifiedVisibility{visible: isWord(c, kwVisible), collapse: isWord(c, kwCollapse)}

	return s, s.visible || s.collapse || isWord(c, kwHidden)
}

// describedVisibility is visibility, a flagged family: whether the element
// shows and whether it collapses, stored and inherited together, moving as
// visibility does.
func describedVisibility() describedFlagged[specifiedVisibility, specifiedVisibility] {
	return describedFlagged[specifiedVisibility, specifiedVisibility]{
		read:    one(readVisibility),
		resolve: func(_ *ctx, s specifiedVisibility) specifiedVisibility { return s },
		store: func(c *computed.Computed, v specifiedVisibility) {
			c.Visible, c.Collapse = v.visible, v.collapse
		},
		inherit: func(dst, src *computed.Computed) {
			dst.Visible, dst.Collapse = src.Visible, src.Collapse
		},
		anim: visibility.on(func(c *computed.Computed) *bool { return &c.Visible }),
	}
}

// specifiedZIndex is z-index as declared: auto, or a whole number.
type specifiedZIndex struct {
	auto bool
	n    specifiedWhole
}

// computedZIndex is z-index computed.
type computedZIndex struct {
	auto bool
	n    int
}

// readZIndex reads auto or a whole number.
func readZIndex(c Component) (specifiedZIndex, bool) {
	if isWord(c, kwAuto) {
		return specifiedZIndex{auto: true}, true
	}
	n, ok := readWhole(c)

	return specifiedZIndex{n: n}, ok
}

// resolveZIndex is s on the element, its math rounded.
func (x *ctx) resolveZIndex(s specifiedZIndex) computedZIndex {
	if s.auto {
		return computedZIndex{auto: true}
	}

	return computedZIndex{n: x.resolveWhole(s.n)}
}

// describedZIndex is z-index, a flagged family: the number and whether it is
// auto stored and inherited together; two numbers move as integers, auto
// at either end flips.
func describedZIndex() describedFlagged[specifiedZIndex, computedZIndex] {
	return describedFlagged[specifiedZIndex, computedZIndex]{
		read:    one(readZIndex),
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

// specifiedBorderSpacing is border-spacing as declared: one length for both axes,
// or the horizontal then the vertical.
type specifiedBorderSpacing [2]specifiedLength

// readBorderSpacing reads one or two lengths.
func readBorderSpacing(v []Component) (specifiedBorderSpacing, bool) {
	v = items(v)
	if len(v) == 0 {
		return specifiedBorderSpacing{}, false
	}
	horizontal, ok := readLength(v[0])
	s := specifiedBorderSpacing{horizontal, horizontal}
	if len(v) < 2 {
		return s, ok
	}
	var okVertical bool
	s[1], okVertical = readLength(v[1])

	return s, ok && okVertical
}

// resolveBorderSpacing is s on the element, in pixels.
func (x *ctx) resolveBorderSpacing(s specifiedBorderSpacing) [2]float32 {
	return [2]float32{x.resolveLength(s[0]).Px, x.resolveLength(s[1]).Px}
}

// alwaysWord reads whether a flag's one word is the one given.
func alwaysWord(word string) func(v []Component) bool {
	return func(v []Component) bool { return isWord(v[0], word) }
}
