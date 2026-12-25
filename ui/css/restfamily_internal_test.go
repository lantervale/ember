package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

func TestTheLastEntriesAreReadThenResolved(t *testing.T) {
	ct, ok := readContainerType(items(componentsOf("inline-size scroll-state")))
	require.True(t, ok)
	assert.Equal(t, values.ContainerType{Kind: computed.ContainerInlineSize, ScrollState: true}, ct)

	sized := resolvedOn(
		t,
		cascade.Element{},
		"font-size: 10px; contain-intrinsic-width: auto 2em; contain-intrinsic-height: none",
	)
	assert.Equal(t, computed.IntrinsicSize{Auto: true, Fixed: true, Px: 20}, sized.ContainIntrinsic.Width)
	assert.Equal(t, computed.IntrinsicSize{}, sized.ContainIntrinsic.Height)

	boxed := resolvedOn(t, cascade.Element{}, "font-size: 10px; overflow-clip-margin: content-box 1em")
	assert.Equal(t, computed.ClipMargin{Box: computed.ClipFromContent, Px: 10}, boxed.ClipMargin)
	assert.Equal(t, computed.ClipMargin{Px: 5}, resolvedOn(t, cascade.Element{}, "overflow-clip-margin: 5px").ClipMargin)

	bar := resolvedOn(t, cascade.Element{}, "color: #abc; scrollbar-color: currentcolor red")
	assert.True(t, bar.ScrollbarColored)
	assert.Equal(t, hex("#f00"), bar.ScrollbarTrack)
	assert.Equal(t, color.Color{}, bar.ScrollbarThumb,
		"a bare currentcolor is the transparent black it was, a gap the missing page keeps")
	assert.False(t, resolvedOn(t, cascade.Element{}, "scrollbar-color: auto").ScrollbarColored)

	corner := resolvedOn(t, cascade.Element{}, "font-size: 10px; transform-origin: bottom 1em 2px")
	assert.Equal(t, computed.Px(10), corner.TransformOrigin.Width, "a length before a y edge is the x")
	assert.Equal(t, percent(100), corner.TransformOrigin.Height)
	assert.InDelta(t, 2, corner.TransformOriginZ, 1e-6)
	top := resolvedOn(t, cascade.Element{}, "transform-origin: top")
	assert.Equal(t, percent(50), top.TransformOrigin.Width)
	assert.Equal(t, percent(0), top.TransformOrigin.Height)
	assert.Zero(t, top.TransformOriginZ)

	vis, ok := readVisibility(component(t, "visibility: Collapse"))
	require.True(t, ok)
	assert.Equal(t, values.Visibility{Collapse: true}, vis)
	_, ok = readVisibility(items(componentsOf("shown"))[0])
	assert.False(t, ok)

	above := resolvedOn(t, cascade.Element{}, "z-index: calc(1.5 * 3)")
	assert.Equal(t, 5, above.ZIndex, "halves up")
	assert.False(t, above.ZAuto)
	assert.True(t, resolvedOn(t, cascade.Element{}, "z-index: auto").ZAuto)

	one := resolvedOn(t, cascade.Element{}, "font-size: 10px; border-spacing: 1em")
	assert.Equal(t, [2]float32{10, 10}, one.BorderSpacing, "one length for both")
	two := resolvedOn(t, cascade.Element{}, "font-size: 10px; border-spacing: 2px 0.5em")
	assert.Equal(t, [2]float32{2, 5}, two.BorderSpacing)
}

func percent(of float32) computed.Length {
	return computed.Length{Kind: computed.Fixed, Percent: of, IsPercent: true}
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
	placed := resolvedOn(t, cascade.Element{}, decls)

	fresh := sheet(t, "p { "+decls+" }")
	for i := range fresh.Rules[0].Declarations() {
		decl := &fresh.Rules[0].Declarations()[i]
		*decl = readOnTheElement(decl)
	}
	p := el(dom.P, "p")
	root := page(p)
	tr := cascade.NewTransitions()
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
	tr := cascade.NewTransitions()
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
