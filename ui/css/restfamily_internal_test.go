package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/internal/values"
)

func TestTheLastEntriesAreReadThenResolved(t *testing.T) {
	x := &ctx{c: computed.Blank(), parent: computed.Blank(), em: 10, rem: 16}

	ct, ok := readContainerType(items(componentsOf("inline-size scroll-state")))
	require.True(t, ok)
	assert.Equal(t, values.ContainerType{Kind: computed.ContainerInlineSize, ScrollState: true}, ct)

	is, ok := readIntrinsicSize(items(componentsOf("auto 2em")))
	require.True(t, ok)
	assert.Equal(t, computed.IntrinsicSize{Auto: true, Fixed: true, Px: 20}, x.resolveIntrinsicSize(is))
	is, _ = readIntrinsicSize(items(componentsOf("none")))
	assert.Equal(t, computed.IntrinsicSize{}, x.resolveIntrinsicSize(is))

	cm, ok := readClipMargin(items(componentsOf("content-box 1em")))
	require.True(t, ok)
	assert.Equal(t, computed.ClipMargin{Box: computed.ClipFromContent, Px: 10}, x.resolveClipMargin(cm))
	cm, _ = readClipMargin(items(componentsOf("5px")))
	assert.Equal(t, computed.ClipMargin{Px: 5}, x.resolveClipMargin(cm))

	x.c.Color = hex("#abc")
	sc, ok := readScrollbarColour(items(componentsOf("currentcolor red")))
	require.True(t, ok)
	assert.Equal(t, computedScrollbarColour{coloured: true, track: hex("#f00")}, x.resolveScrollbarColour(sc),
		"a bare currentcolor is the transparent black it was, a gap the missing page keeps")
	sc, _ = readScrollbarColour(items(componentsOf("auto")))
	assert.Equal(t, computedScrollbarColour{}, x.resolveScrollbarColour(sc))

	o, ok := readOrigin(items(componentsOf("bottom 1em 2px")))
	require.True(t, ok)
	got := x.resolveOrigin(o)
	assert.Equal(t, computed.Px(10), got.at.Width, "a length before a y edge is the x")
	assert.Equal(t, computed.Length{Kind: computed.Fixed, Percent: 100, IsPercent: true}, got.at.Height)
	assert.InDelta(t, 2, got.z, 1e-6)
	o, _ = readOrigin(items(componentsOf("top")))
	got = x.resolveOrigin(o)
	assert.Equal(t, computed.Length{Kind: computed.Fixed, Percent: 50, IsPercent: true}, got.at.Width)
	assert.Equal(t, computed.Length{Kind: computed.Fixed, Percent: 0, IsPercent: true}, got.at.Height)
	assert.Zero(t, got.z)

	vis, ok := readVisibility(component(t, "visibility: Collapse"))
	require.True(t, ok)
	assert.Equal(t, values.Visibility{Collapse: true}, vis)
	_, ok = readVisibility(items(componentsOf("shown"))[0])
	assert.False(t, ok)

	z, ok := readZIndex(component(t, "z-index: calc(1.5 * 3)"))
	require.True(t, ok)
	assert.Equal(t, computedZIndex{n: 5}, x.resolveZIndex(z), "halves up")
	z, _ = readZIndex(component(t, "z-index: auto"))
	assert.Equal(t, computedZIndex{auto: true}, x.resolveZIndex(z))

	sp, ok := readBorderSpacing(items(componentsOf("1em")))
	require.True(t, ok)
	assert.Equal(t, [2]float32{10, 10}, x.resolveBorderSpacing(sp), "one length for both")
	sp, _ = readBorderSpacing(items(componentsOf("2px 0.5em")))
	assert.Equal(t, [2]float32{2, 5}, x.resolveBorderSpacing(sp))
}

func TestTheLastEntriesReadOnceAtParse(t *testing.T) {
	texts := []string{"aspect-ratio: auto 16 / 9", "contain: layout paint", "contain-intrinsic-width: auto 10px",
		"contain-intrinsic-height: none", "container-type: size", "overflow-clip-margin: padding-box 2px",
		"scroll-behavior: smooth", "scroll-snap-stop: always", "scrollbar-color: red blue",
		"transform-origin: left 10px 5px", "visibility: hidden", "z-index: 3", "border-spacing: 2px 4px"}
	for _, text := range texts {
		d := declaration(t, text)
		value, read := d.Specified()
		assert.True(t, read, text)
		assert.NotNil(t, value, text)
	}
}

// Placing what the last entries read computes as reading on the element did.
func TestPlacingTheLastEntriesComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `font-size: 20px; color: #abc; aspect-ratio: auto 4 / 3; contain: size layout;
contain-intrinsic-width: auto 1em; contain-intrinsic-height: 30px; container-type: inline-size scroll-state;
overflow-clip-margin: content-box 0.5em; scroll-behavior: smooth; scroll-snap-stop: always;
scrollbar-color: currentcolor rgb(0 0 255); transform-origin: right 25% 1em; visibility: collapse;
z-index: calc(2 + 2.5); border-spacing: 1em 3px`
	placed := computedOf(t, decls)

	fresh := sheet(t, "p { "+decls+" }")
	for i := range fresh.Rules[0].Declarations() {
		decl := &fresh.Rules[0].Declarations()[i]
		*decl = rules.NewDeclaration(rules.Parts{Name: decl.Name(), Source: decl.Source()})
	}
	p := el(dom.P, "p")
	root := page(p)
	tr := NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, []*Sheet{fresh})
	read := styleOf(p)

	assert.Equal(t, computed.Ratio{W: 4, H: 3, Auto: true}, placed.AspectRatio)
	assert.Equal(t, computed.ContainSize|computed.ContainLayout, placed.Contain)
	assert.Equal(t, computed.IntrinsicSize{Auto: true, Fixed: true, Px: 20}, placed.ContainIntrinsic.Width)
	assert.Equal(t, computed.IntrinsicSize{Fixed: true, Px: 30}, placed.ContainIntrinsic.Height)
	assert.Equal(t, computed.ContainerInlineSize, placed.ContainerType)
	assert.True(t, placed.ContainerScrollState)
	assert.Equal(t, computed.ClipMargin{Box: computed.ClipFromContent, Px: 10}, placed.ClipMargin)
	assert.True(t, placed.Snap.Smooth)
	assert.True(t, placed.Snap.Always)
	assert.True(t, placed.ScrollbarColored)
	assert.Equal(t, color.Color{}, placed.ScrollbarThumb, "currentcolor as it was")
	assert.Equal(t, hex("#00f"), placed.ScrollbarTrack)
	assert.Equal(t, computed.Length{Kind: computed.Fixed, Percent: 100, IsPercent: true}, placed.TransformOrigin.Width)
	assert.Equal(t, computed.Length{Kind: computed.Fixed, Percent: 25, IsPercent: true}, placed.TransformOrigin.Height)
	assert.InDelta(t, 20, placed.TransformOriginZ, 1e-6)
	assert.False(t, placed.Visible)
	assert.True(t, placed.Collapse)
	assert.Equal(t, 5, placed.ZIndex, "4.5 rounds up")
	assert.False(t, placed.ZAuto)
	assert.Equal(t, [2]float32{20, 3}, placed.BorderSpacing)

	assert.Equal(t, read.AspectRatio, placed.AspectRatio)
	assert.Equal(t, read.Contain, placed.Contain)
	assert.Equal(t, read.ContainIntrinsic, placed.ContainIntrinsic)
	assert.Equal(t, read.ContainerType, placed.ContainerType)
	assert.Equal(t, read.ContainerScrollState, placed.ContainerScrollState)
	assert.Equal(t, read.ClipMargin, placed.ClipMargin)
	assert.Equal(t, read.Snap.Smooth, placed.Snap.Smooth)
	assert.Equal(t, read.Snap.Always, placed.Snap.Always)
	assert.Equal(t, read.ScrollbarColored, placed.ScrollbarColored)
	assert.Equal(t, read.ScrollbarThumb, placed.ScrollbarThumb)
	assert.Equal(t, read.ScrollbarTrack, placed.ScrollbarTrack)
	assert.Equal(t, read.TransformOrigin, placed.TransformOrigin)
	assert.Equal(t, read.TransformOriginZ, placed.TransformOriginZ)
	assert.Equal(t, read.Visible, placed.Visible)
	assert.Equal(t, read.Collapse, placed.Collapse)
	assert.Equal(t, read.ZIndex, placed.ZIndex)
	assert.Equal(t, read.ZAuto, placed.ZAuto)
	assert.Equal(t, read.BorderSpacing, placed.BorderSpacing)
}

// The flagged entries inherited by the keyword bring every field along.
func TestTheLastFlaggedEntriesInheritWhole(t *testing.T) {
	t.Parallel()

	src := "#o { color: #f00; container-type: size scroll-state; scrollbar-color: currentcolor blue;" +
		" transform-origin: left top 4px; visibility: collapse; z-index: 7 }\n" +
		"#i { color: #00f; container-type: inherit; scrollbar-color: inherit; transform-origin: inherit;" +
		" visibility: inherit; z-index: inherit }"
	inner := el(dom.P, "p")
	inner.SetAttr("id", "i")
	outer := el(dom.Div, "div")
	outer.SetAttr("id", "o")
	outer.Append(inner)
	root := page(outer)
	tr := NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, []*Sheet{sheet(t, src)})

	style := styleOf(inner)
	assert.Equal(t, computed.ContainerSize, style.ContainerType)
	assert.True(t, style.ContainerScrollState)
	assert.True(t, style.ScrollbarColored)
	assert.Equal(t, color.Color{}, style.ScrollbarThumb, "as the parent computed it")
	assert.Equal(t, hex("#00f"), style.ScrollbarTrack)
	assert.InDelta(t, 4, style.TransformOriginZ, 1e-6)
	assert.True(t, style.Collapse)
	assert.Equal(t, 7, style.ZIndex)
	assert.False(t, style.ZAuto)
}

// scrollbar-color is resolved in the element's scheme as every colour longhand:
// the dark side of light-dark() and the dark system colours under a dark
// scheme, where the old entry read its colours outside the scheme.
func TestScrollbarColoursFollowTheScheme(t *testing.T) {
	t.Parallel()

	src := `p { scrollbar-color: light-dark(red, blue) Canvas }
#d { color-scheme: dark }`
	l, d := el(dom.P, "l"), el(dom.P, "d")
	schemeOf(t, src, false, l, d)

	assert.Equal(t, hex("#f00"), styleOf(l).ScrollbarThumb)
	assert.Equal(t, hex("#fff"), styleOf(l).ScrollbarTrack)
	assert.Equal(t, hex("#00f"), styleOf(d).ScrollbarThumb)
	assert.Equal(t, hex("#121212"), styleOf(d).ScrollbarTrack)
}
