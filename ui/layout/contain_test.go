package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestASizeContainerIsSizedAsIfEmpty(t *testing.T) {
	filler := func() *dom.Node {
		return el(dom.Div, func(st *computed.Computed) { st.Display = computed.Block; st.Size = sizeOf(120, 30) })
	}
	for _, c := range []struct {
		name string
		box  func(*computed.Computed)
		want geom.Vec2
	}{
		{"an inline-size flex item", func(st *computed.Computed) { st.ContainerType = computed.ContainerInlineSize },
			geom.V2(0, 30)},
		{"a size flex item", func(st *computed.Computed) { st.ContainerType = computed.ContainerSize }, geom.V2(0, 0)},
		{"padded, within its min-width", func(st *computed.Computed) {
			st.ContainerType = computed.ContainerSize
			st.Padding = computed.All(computed.Px(4))
			st.MinSize.Width = computed.Px(20)
		}, geom.V2(20, 8)},
		{"sized by its own height", func(st *computed.Computed) {
			st.ContainerType = computed.ContainerSize
			st.Size.Height = computed.Px(12)
		}, geom.V2(0, 12)},
		{"no container", func(*computed.Computed) {}, geom.V2(120, 30)},
	} {
		t.Run(c.name, func(t *testing.T) {
			item := el(dom.Div, func(st *computed.Computed) { st.Display = computed.Block; c.box(st) }, filler())
			row := el(dom.Div, func(st *computed.Computed) {
				st.Display = computed.FlexDisplay
				st.AlignItems = computed.AlignFlexStart
			}, item)
			tr := lay(el(dom.Div, block, row), 400)
			assert.Equal(t, c.want, tr.Of[item].Size)
		})
	}
}

func TestAnInlineSizeContainerInFlowIsAsWideAsItsRoom(t *testing.T) {
	inline := func(st *computed.Computed) {
		st.Display = computed.Block
		st.ContainerType = computed.ContainerInlineSize
	}
	item := el(dom.Div, inline,
		el(dom.Div, func(st *computed.Computed) { st.Display = computed.Block; st.Size = sizeOf(500, 30) }))
	tr := lay(el(dom.Div, block, item), 400)
	assert.Equal(t, geom.V2(400, 30), tr.Of[item].Size, "its content overflows it")
}

func sizeOf(w, h float32) computed.Size[computed.Length] {
	return computed.Size[computed.Length]{Width: computed.Px(w), Height: computed.Px(h)}
}

func TestContainSizeSizesTheBoxByItsIntrinsicSize(t *testing.T) {
	intrinsic := func(w, h float32) computed.Size[computed.IntrinsicSize] {
		return computed.Size[computed.IntrinsicSize]{
			Width:  computed.IntrinsicSize{Fixed: true, Px: w},
			Height: computed.IntrinsicSize{Fixed: true, Px: h},
		}
	}
	filler := func() *dom.Node {
		return el(dom.Div, func(st *computed.Computed) { st.Display = computed.Block; st.Size = sizeOf(120, 30) })
	}
	for _, c := range []struct {
		name string
		box  func(*computed.Computed)
		want geom.Vec2
	}{
		{"size, as if empty", func(st *computed.Computed) { st.Contain = computed.ContainSize }, geom.V2(0, 0)},
		{"inline-size, as wide as if empty", func(st *computed.Computed) { st.Contain = computed.ContainInlineSize },
			geom.V2(0, 30)},
		{"size with an intrinsic size", func(st *computed.Computed) {
			st.Contain = computed.ContainSize
			st.ContainIntrinsic = intrinsic(50, 20)
		}, geom.V2(50, 20)},
		{"padded, the intrinsic size inside", func(st *computed.Computed) {
			st.Contain = computed.ContainSize
			st.ContainIntrinsic = intrinsic(50, 20)
			st.Padding = computed.All(computed.Px(4))
		}, geom.V2(58, 28)},
		{"auto with a length", func(st *computed.Computed) {
			st.Contain = computed.ContainSize
			st.ContainIntrinsic = intrinsic(50, 20)
			st.ContainIntrinsic.Width.Auto = true
		}, geom.V2(50, 20)},
		{"inline-size, its width alone intrinsic", func(st *computed.Computed) {
			st.Contain = computed.ContainInlineSize
			st.ContainIntrinsic = intrinsic(50, 20)
		}, geom.V2(50, 30)},
		{"no containment, the intrinsic size unread", func(st *computed.Computed) {
			st.ContainIntrinsic = intrinsic(50, 20)
		}, geom.V2(120, 30)},
	} {
		t.Run(c.name, func(t *testing.T) {
			item := el(dom.Div, func(st *computed.Computed) { st.Display = computed.Block; c.box(st) }, filler())
			row := el(dom.Div, func(st *computed.Computed) {
				st.Display = computed.FlexDisplay
				st.AlignItems = computed.AlignFlexStart
			}, item)
			tr := lay(el(dom.Div, block, row), 400)
			assert.Equal(t, c.want, tr.Of[item].Size)
		})
	}
}

func TestASizeContainedGridKeepsItsExplicitTracks(t *testing.T) {
	px := func(v float32) []computed.TrackRepeat {
		return []computed.TrackRepeat{{Count: 1, Tracks: []computed.Track{{Min: computed.Px(v), Max: computed.Px(v)}}}}
	}
	grid := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.GridDisplay
		st.Contain = computed.ContainSize
		st.Columns = []computed.TrackRepeat{{Count: 2, Tracks: []computed.Track{{Min: computed.Px(40),
			Max: computed.Px(40)}}}}
		st.Rows = px(50)
		st.Gap = computed.Size[computed.Length]{Width: computed.Px(10), Height: computed.Px(5)}
	}, el(dom.Div, func(st *computed.Computed) { st.Display = computed.Block; st.Size = sizeOf(500, 500) }))
	row := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.FlexDisplay
		st.AlignItems = computed.AlignFlexStart
	}, grid)

	tr := lay(el(dom.Div, block, row), 400)

	assert.Equal(t, geom.V2(90, 50), tr.Of[grid].Size)
}

func TestASizeContainedImageKeepsItsAttributesRatio(t *testing.T) {
	img := el(dom.Img, func(st *computed.Computed) {
		st.Display = computed.InlineBlock
		st.Contain = computed.ContainSize
		st.Size.Width = computed.Px(100)
	})
	img.SetAttr("width", "60")
	img.SetAttr("height", "30")

	tr := lay(el(dom.Div, block, img), 400)

	assert.Equal(t, geom.V2(100, 50), tr.Of[img].Size)
}

func TestAnEmptyGridsTracksFillAndFitAsWithoutItems(t *testing.T) {
	tracks := func(count int, px ...float32) []computed.TrackRepeat {
		var list []computed.Track
		for _, v := range px {
			list = append(list, computed.Track{Min: computed.Px(v), Max: computed.Px(v)})
		}
		return []computed.TrackRepeat{{Count: count, Tracks: list}}
	}
	fixed := tracks(1, 50)

	assert.InDelta(t, 0, emptyTracks(tracks(computed.AutoFit, 20, 20), computed.Px(10), false), 0)
	assert.InDelta(t, 40, emptyTracks(tracks(computed.AutoFill, 20, 20), computed.Px(0), false), 0)
	assert.InDelta(t, 110, emptyTracks(append(append(fixed, tracks(computed.AutoFit, 20)...), fixed...),
		computed.Px(10), false), 0)

	between := []computed.TrackRepeat{{Count: 1, Tracks: []computed.Track{{Min: computed.Px(50), Max: computed.Px(100)}}}}
	assert.InDelta(t, 100, emptyTracks(between, computed.Px(0), false), 0)
	assert.InDelta(t, 50, emptyTracks(between, computed.Px(0), true), 0)
}

func TestContentVisibilityHiddenSizesTheBoxAsContainSizeDoes(t *testing.T) {
	child := el(dom.Div, func(st *computed.Computed) { st.Display = computed.Block; st.Size = sizeOf(120, 30) })
	item := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.Block
		st.ContentVisibility = computed.ContentHidden
		st.ContainIntrinsic.Height = computed.IntrinsicSize{Fixed: true, Px: 20}
	}, child)
	row := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.FlexDisplay
		st.AlignItems = computed.AlignFlexStart
	}, item)

	tr := lay(el(dom.Div, block, row), 400)

	assert.Equal(t, geom.V2(0, 20), tr.Of[item].Size)
	assert.Equal(t, geom.V2(120, 30), tr.Of[child].Size, "its contents laid out, for scripts that read them")
}
