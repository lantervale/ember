package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

func mixed(m computed.BlendMode, edit func(s *computed.Computed)) func(s *computed.Computed) {
	return func(s *computed.Computed) {
		s.Background = red
		s.BlendMode = m
		if edit != nil {
			edit(s)
		}
	}
}

func TestAMixedElementIsAPictureMixedWithWhatItsGroupDrewUnderIt(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, bg(blue),
		el(10, 10, 100, 100, mixed(computed.BlendMultiply, nil)),
		el(10, 120, 100, 100, bg(blue)))))
	assert.Equal(t,
		"begin, rect, rect, end 0, begin, show(), begin, rect, end 0, mix(1), end 0, show()",
		r.steps(), "the page is the group, split where the element mixes, a stacking context after the flow")
}

func TestAnIsolatedElementIsTheGroupItsChildrenMixWithin(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, bg(blue),
		el(10, 10, 200, 200, func(s *computed.Computed) { s.Isolate, s.Background = true, blue },
			el(10, 10, 100, 100, mixed(computed.BlendScreen, nil))))))
	assert.Equal(t,
		"rect, begin, rect, end 0, begin, show(), begin, rect, end 0, mix(2), end 0, show()",
		r.steps(), "the page drawn straight, the isolated element a picture its child splits")
}

func TestATranslucentGroupIsFadedOnceShown(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil,
		el(10, 10, 200, 200, func(s *computed.Computed) {
			s.Opacity, s.Filters = 0.5, []computed.Filter{{Kind: computed.Grayscale, Amount: 1}}
		}, el(10, 10, 20, 20, bg(red))))))
	assert.Equal(t, "begin, begin, rect, end 0, show(matrix), end 0, show(matrix)", r.steps(),
		"the filtered picture in one faded as a whole")
	require.Len(t, r.effects, 2)
	a, _ := r.effects[1].Uniform("uA")
	assert.Equal(t, geom.Vec4{W: 0.5}, a)
	assert.Equal(t, 1, int(r.ops[2].Color.A), "the content drawn opaque inside it")
}

func TestABackdropFilterShowsTheBackdropFilteredInTheElementsRoundedBox(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, bg(blue),
		el(20, 30, 100, 80, func(s *computed.Computed) {
			s.BackdropFilters = []computed.Filter{{Kind: computed.Blur, Amount: 2}, {Kind: computed.Invert, Amount: 1}}
			pct := computed.Length{Kind: computed.Fixed, Px: 10}
			s.Radius.TopLeft = computed.Size[computed.Length]{Width: pct, Height: pct}
		}))))
	assert.Equal(t, "begin, rect, end 0, begin, show(), crop 20 30 100 80, mask 20, show(mirrored mirrored matrix), "+
		"pop, end 0, show()", r.steps())
	require.Len(t, r.effects, 3)
	sigma, _ := r.effects[0].Uniform("uSigma")
	assert.InDelta(t, 2, sigma, 1e-6)
}

func TestABackdropFilterRunsOverThePartOfTheBackdropUnderItsBoxAlone(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, bg(blue),
		el(20, 30, 100, 1, func(s *computed.Computed) {
			s.BackdropFilters = []computed.Filter{{Kind: computed.Blur, Amount: 20}}
		}))), Scale(2))
	assert.Equal(t, "begin, rect, end 0, begin, show(), crop 20 30 100 1, mask 20, "+
		"show(mirrored mirrored mirrored mirrored mirrored mirrored), pop, end 0, show()",
		r.steps(), "a bar's blur reads inside its box alone: what is under the box is cut out before it")
}

func TestABackdropURLFilterKeepsTheWholeBackdrop(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, bg(blue),
		el(20, 30, 100, 1, func(s *computed.Computed) {
			s.BackdropFilters = []computed.Filter{{Kind: computed.FilterURL, Ref: "#shift"}}
		}))))
	assert.NotContains(t, r.steps(), "crop", "a filter graph may read past the box")
}

// What the top layer holds mixes with the page, whatever its element is in: that one is no
// group for it. What a top layer element holds still mixes in it alone.
func TestATopLayerElementMixesWithThePageRoundItsHolders(t *testing.T) {
	faint := func(s *computed.Computed) { s.Opacity = 0.5 }

	onTop := func(s *computed.Computed) { s.Overlay = computed.WordAuto }
	popover := el(0, 0, 10, 10, mixed(computed.BlendPlusLighter, onTop))
	holder := el(0, 0, 50, 50, faint, popover)
	tr := tree(el(0, 0, 100, 100, nil, holder))
	inked(tr)
	assert.False(t, holder.Group)
	assert.True(t, tr.Grouped, "the page")

	popover.Style.BlendMode = computed.BlendNormal
	Reink(tr, []*box.Box{popover})
	assert.False(t, tr.Grouped, "once it mixes no more")

	inside := el(0, 0, 5, 5, mixed(computed.BlendDarken, nil))
	popover = el(0, 0, 10, 10, faint, inside)
	popover.Style.Overlay = computed.WordAuto
	tr = tree(el(0, 0, 100, 100, nil, popover))
	inked(tr)
	assert.True(t, popover.Group)
	assert.False(t, tr.Grouped)
}

func TestPaintGroupsFollowWhereTheyMixAndFilter(t *testing.T) {
	isolate := func(s *computed.Computed) { s.Isolate = true }
	child := el(0, 0, 10, 10, mixed(computed.BlendDarken, nil))
	iso := el(0, 0, 50, 50, isolate, child)
	root := el(0, 0, 100, 100, nil, iso)
	tr := tree(root)
	inked(tr)
	assert.True(t, iso.Group, "the isolated parent")
	assert.False(t, root.Group)
	assert.False(t, tr.Grouped)

	back := el(0, 0, 10, 10, func(s *computed.Computed) { s.BackdropFilters = []computed.Filter{{Kind: computed.Blur}} })
	positioned := el(0, 0, 50, 50, func(s *computed.Computed) { s.Position, s.ZAuto = computed.Relative, false }, back)
	tr = tree(el(0, 0, 100, 100, nil, positioned))
	inked(tr)
	assert.False(t, positioned.Group, "a stacking context is no backdrop root")
	assert.True(t, tr.Grouped, "the backdrop reaches the page")
}

func TestABackgroundsMixedLayersAreDrawnAsOnePicture(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, func(s *computed.Computed) {
		s.Background = blue
		s.BackgroundImages = []computed.Image{{Gradient: &computed.Gradient{}}, {Gradient: &computed.Gradient{}}}
		s.BackgroundBlends = []computed.BlendMode{computed.BlendNormal, computed.BlendScreen}
	}))))
	assert.Equal(t, "push 10, begin, rect, end 0, begin, show(), begin, end 0, mix(2), end 0, show(), pop", r.steps(),
		"the colour, the bottom layer screened over it, the top one drawn straight, inside the box's clip")
}

func TestAWideBackdropBlurStepsFurtherEachPass(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, bg(blue),
		el(20, 30, 100, 80, func(s *computed.Computed) {
			s.BackdropFilters = []computed.Filter{{Kind: computed.Blur, Amount: 50}}
		}))), Scale(2))
	var steps []geom.Vec2
	for _, e := range r.effects {
		step, _ := e.Uniform("uStep")
		along, ok := step.(geom.Vec2)
		require.True(t, ok)
		steps = append(steps, along)
	}
	assert.Equal(t, []geom.Vec2{{X: 1}, {X: 4}, {X: 16}, {Y: 1}, {Y: 4}, {Y: 16}}, steps,
		"a blur of 100 pixels in three passes each way")
	require.Len(t, r.effects, 6)
	edges, _ := r.effects[2].Uniform("uEdges")
	assert.NotNil(t, edges, "every pass reads inside the box")
}
