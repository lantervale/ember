package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func TestASizeContainerIsSizedAsIfEmpty(t *testing.T) {
	filler := func() *dom.Node {
		return el(dom.Div, func(st *style.Computed) { st.Display = style.Block; st.Size = sizeOf(120, 30) })
	}
	for _, c := range []struct {
		name string
		box  func(*style.Computed)
		want geom.Vec2
	}{
		{"an inline-size flex item", func(st *style.Computed) { st.ContainerType = style.ContainerInlineSize },
			geom.V2(0, 30)},
		{"a size flex item", func(st *style.Computed) { st.ContainerType = style.ContainerSize }, geom.V2(0, 0)},
		{"padded, within its min-width", func(st *style.Computed) {
			st.ContainerType = style.ContainerSize
			st.Padding = style.All(style.Px(4))
			st.MinSize.Width = style.Px(20)
		}, geom.V2(20, 8)},
		{"sized by its own height", func(st *style.Computed) {
			st.ContainerType = style.ContainerSize
			st.Size.Height = style.Px(12)
		}, geom.V2(0, 12)},
		{"no container", func(*style.Computed) {}, geom.V2(120, 30)},
	} {
		t.Run(c.name, func(t *testing.T) {
			item := el(dom.Div, func(st *style.Computed) { st.Display = style.Block; c.box(st) }, filler())
			row := el(dom.Div, func(st *style.Computed) {
				st.Display = style.FlexDisplay
				st.AlignItems = style.AlignFlexStart
			}, item)
			tr := lay(el(dom.Div, block, row), 400)
			assert.Equal(t, c.want, tr.Of[item].Size)
		})
	}
}

func TestAnInlineSizeContainerInFlowIsAsWideAsItsRoom(t *testing.T) {
	inline := func(st *style.Computed) { st.Display = style.Block; st.ContainerType = style.ContainerInlineSize }
	item := el(dom.Div, inline,
		el(dom.Div, func(st *style.Computed) { st.Display = style.Block; st.Size = sizeOf(500, 30) }))
	tr := lay(el(dom.Div, block, item), 400)
	assert.Equal(t, geom.V2(400, 30), tr.Of[item].Size, "its content overflows it")
}

func sizeOf(w, h float32) style.Size[style.Length] {
	return style.Size[style.Length]{Width: style.Px(w), Height: style.Px(h)}
}

func TestContainSizeSizesTheBoxByItsIntrinsicSize(t *testing.T) {
	intrinsic := func(w, h float32) style.Size[style.IntrinsicSize] {
		return style.Size[style.IntrinsicSize]{
			Width:  style.IntrinsicSize{Fixed: true, Px: w},
			Height: style.IntrinsicSize{Fixed: true, Px: h},
		}
	}
	filler := func() *dom.Node {
		return el(dom.Div, func(st *style.Computed) { st.Display = style.Block; st.Size = sizeOf(120, 30) })
	}
	for _, c := range []struct {
		name string
		box  func(*style.Computed)
		want geom.Vec2
	}{
		{"size, as if empty", func(st *style.Computed) { st.Contain = style.ContainSize }, geom.V2(0, 0)},
		{"inline-size, as wide as if empty", func(st *style.Computed) { st.Contain = style.ContainInlineSize },
			geom.V2(0, 30)},
		{"size with an intrinsic size", func(st *style.Computed) {
			st.Contain = style.ContainSize
			st.ContainIntrinsic = intrinsic(50, 20)
		}, geom.V2(50, 20)},
		{"padded, the intrinsic size inside", func(st *style.Computed) {
			st.Contain = style.ContainSize
			st.ContainIntrinsic = intrinsic(50, 20)
			st.Padding = style.All(style.Px(4))
		}, geom.V2(58, 28)},
		{"auto with a length", func(st *style.Computed) {
			st.Contain = style.ContainSize
			st.ContainIntrinsic = intrinsic(50, 20)
			st.ContainIntrinsic.Width.Auto = true
		}, geom.V2(50, 20)},
		{"inline-size, its width alone intrinsic", func(st *style.Computed) {
			st.Contain = style.ContainInlineSize
			st.ContainIntrinsic = intrinsic(50, 20)
		}, geom.V2(50, 30)},
		{"no containment, the intrinsic size unread", func(st *style.Computed) {
			st.ContainIntrinsic = intrinsic(50, 20)
		}, geom.V2(120, 30)},
	} {
		t.Run(c.name, func(t *testing.T) {
			item := el(dom.Div, func(st *style.Computed) { st.Display = style.Block; c.box(st) }, filler())
			row := el(dom.Div, func(st *style.Computed) {
				st.Display = style.FlexDisplay
				st.AlignItems = style.AlignFlexStart
			}, item)
			tr := lay(el(dom.Div, block, row), 400)
			assert.Equal(t, c.want, tr.Of[item].Size)
		})
	}
}

func TestASizeContainedGridKeepsItsExplicitTracks(t *testing.T) {
	px := func(v float32) []style.TrackRepeat {
		return []style.TrackRepeat{{Count: 1, Tracks: []style.Track{{Min: style.Px(v), Max: style.Px(v)}}}}
	}
	grid := el(dom.Div, func(st *style.Computed) {
		st.Display = style.GridDisplay
		st.Contain = style.ContainSize
		st.Columns = []style.TrackRepeat{{Count: 2, Tracks: []style.Track{{Min: style.Px(40), Max: style.Px(40)}}}}
		st.Rows = px(50)
		st.Gap = style.Size[style.Length]{Width: style.Px(10), Height: style.Px(5)}
	}, el(dom.Div, func(st *style.Computed) { st.Display = style.Block; st.Size = sizeOf(500, 500) }))
	row := el(dom.Div, func(st *style.Computed) {
		st.Display = style.FlexDisplay
		st.AlignItems = style.AlignFlexStart
	}, grid)

	tr := lay(el(dom.Div, block, row), 400)

	assert.Equal(t, geom.V2(90, 50), tr.Of[grid].Size)
}

func TestASizeContainedImageKeepsItsAttributesRatio(t *testing.T) {
	img := el(dom.Img, func(st *style.Computed) {
		st.Display = style.InlineBlock
		st.Contain = style.ContainSize
		st.Size.Width = style.Px(100)
	})
	img.SetAttr("width", "60")
	img.SetAttr("height", "30")

	tr := lay(el(dom.Div, block, img), 400)

	assert.Equal(t, geom.V2(100, 50), tr.Of[img].Size)
}

func TestAnEmptyGridsTracksFillAndFitAsWithoutItems(t *testing.T) {
	tracks := func(count int, px ...float32) []style.TrackRepeat {
		var list []style.Track
		for _, v := range px {
			list = append(list, style.Track{Min: style.Px(v), Max: style.Px(v)})
		}
		return []style.TrackRepeat{{Count: count, Tracks: list}}
	}
	fixed := tracks(1, 50)

	assert.InDelta(t, 0, emptyTracks(tracks(style.AutoFit, 20, 20), style.Px(10), false), 0)
	assert.InDelta(t, 40, emptyTracks(tracks(style.AutoFill, 20, 20), style.Px(0), false), 0)
	assert.InDelta(t, 110, emptyTracks(append(append(fixed, tracks(style.AutoFit, 20)...), fixed...),
		style.Px(10), false), 0)

	between := []style.TrackRepeat{{Count: 1, Tracks: []style.Track{{Min: style.Px(50), Max: style.Px(100)}}}}
	assert.InDelta(t, 100, emptyTracks(between, style.Px(0), false), 0)
	assert.InDelta(t, 50, emptyTracks(between, style.Px(0), true), 0)
}

func TestContentVisibilityHiddenSizesTheBoxAsContainSizeDoes(t *testing.T) {
	child := el(dom.Div, func(st *style.Computed) { st.Display = style.Block; st.Size = sizeOf(120, 30) })
	item := el(dom.Div, func(st *style.Computed) {
		st.Display = style.Block
		st.ContentVisibility = style.ContentHidden
		st.ContainIntrinsic.Height = style.IntrinsicSize{Fixed: true, Px: 20}
	}, child)
	row := el(dom.Div, func(st *style.Computed) {
		st.Display = style.FlexDisplay
		st.AlignItems = style.AlignFlexStart
	}, item)

	tr := lay(el(dom.Div, block, row), 400)

	assert.Equal(t, geom.V2(0, 20), tr.Of[item].Size)
	assert.Equal(t, geom.V2(120, 30), tr.Of[child].Size, "its contents laid out, for scripts that read them")
}
