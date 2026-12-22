package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

type pictures map[string]geom.Vec2

func (p pictures) ImageSize(url string) (geom.Vec2, bool) {
	s, ok := p[url]
	return s, ok
}

func img(src string, edit func(*computed.Computed)) *dom.Node {
	n := el(dom.Img, func(st *computed.Computed) {
		st.Display = computed.InlineBlock
		if edit != nil {
			edit(st)
		}
	})
	n.SetAttr("src", src)
	return n
}

func layImages(root *dom.Node) map[*dom.Node]geom.Vec2 {
	tr := Layout(root, geom.V2(400, 300), ahemFonts{}, Images(pictures{"tile.png": geom.V2(40, 20)}))
	out := map[*dom.Node]geom.Vec2{}
	root.Walk(func(n *dom.Node) bool {
		if b := tr.Of[n]; b != nil {
			out[n] = b.Size
		}
		return true
	})
	return out
}

func TestAnImageTakesItsNaturalSize(t *testing.T) {
	i := img("tile.png", nil)
	assert.Equal(t, geom.V2(40, 20), layImages(el(dom.P, block, i))[i])
}

func TestOneSideKeepsTheAspectRatio(t *testing.T) {
	w := img("tile.png", func(st *computed.Computed) { st.Size.Width = computed.Px(80) })
	h := img("tile.png", func(st *computed.Computed) { st.Size.Height = computed.Px(10) })
	sizes := layImages(el(dom.P, block, w, h))
	assert.Equal(t, geom.V2(80, 40), sizes[w])
	assert.Equal(t, geom.V2(20, 10), sizes[h])
}

func TestBothSidesStretchIt(t *testing.T) {
	i := img("tile.png", func(st *computed.Computed) {
		st.Size = computed.Size[computed.Length]{Width: computed.Px(30), Height: computed.Px(30)}
	})
	assert.Equal(t, geom.V2(30, 30), layImages(el(dom.P, block, i))[i])
	flat := img("tile.png", func(st *computed.Computed) {
		st.Size = computed.Size[computed.Length]{Width: computed.Px(60), Height: computed.Px(10)}
	})
	assert.Equal(t, geom.V2(60, 10), layImages(el(dom.P, block, flat))[flat],
		"the height given wins over the picture's ratio")
}

func TestMaxWidthScalesItDown(t *testing.T) {
	i := img("tile.png", func(st *computed.Computed) { st.MaxSize.Width = computed.Px(20) })
	assert.Equal(t, geom.V2(20, 10), layImages(el(dom.P, block, i))[i])
}

func TestAMissingImageIsSizedAsChromesBrokenImage(t *testing.T) {
	bare := img("nope.png", nil)
	assert.Equal(t, geom.V2(brokenIcon, brokenIcon), layImages(el(dom.P, block, bare))[bare], "its icon alone")
	named := img("nope.png", nil)
	named.SetAttr("alt", "door")
	got := layImages(el(dom.P, block, named))[named]
	assert.Equal(t, float32(brokenIcon+ahemFonts{}.Advance(styleOf(named).Font, "door")),
		got.X, "its icon and its alt text")
	assert.GreaterOrEqual(t, got.Y, float32(brokenIcon))
	empty := img("nope.png", nil)
	empty.SetAttr("alt", "")
	assert.Equal(t, geom.V2(0, 0), layImages(el(dom.P, block, empty))[empty], "an empty alt shows nothing")
	sized := img("nope.png", func(st *computed.Computed) {
		st.Size.Width, st.Size.Height = computed.Px(60),
			computed.Px(40)
	})
	assert.Equal(t, geom.V2(60, 40), layImages(el(dom.P, block, sized))[sized], "a size it's given holds")
}

func TestAGridKeepsAPicturesSizeButWhereToldToStretch(t *testing.T) {
	grid := func(edit func(*computed.Computed), kids ...*dom.Node) *dom.Node {
		return el(dom.Div, func(st *computed.Computed) {
			st.Display = computed.GridDisplay
			st.Size = computed.Size[computed.Length]{Width: computed.Px(200), Height: computed.Px(100)}
			if edit != nil {
				edit(st)
			}
		}, kids...)
	}
	kept := img("tile.png", nil)
	wide := img("tile.png", func(st *computed.Computed) { st.JustifySelf = computed.AlignStretch })
	sizes := layImages(el(dom.Div, block, grid(nil, kept), grid(nil, wide)))
	assert.Equal(t, geom.V2(40, 20), sizes[kept], "normal is start for a replaced box")
	assert.Equal(t, geom.V2(200, 100), sizes[wide], "stretched across, its ratio gives its height")
}

func TestAPictureOfAPercentageWidthGivesWayToAShrunkBox(t *testing.T) {
	i := img("tile.png", func(st *computed.Computed) {
		st.Display = computed.Block
		st.Size.Width = computed.Length{Kind: computed.Fixed, Percent: 100, IsPercent: true}
	})
	f := el(dom.Div, func(st *computed.Computed) { st.Display = computed.Block; st.Float = computed.FloatLeft }, i,
		text("HH"))
	sizes := layImages(el(dom.Div, width(30), f))
	assert.Equal(t, geom.V2(30, 15), sizes[i], "the float is as wide as its room, not the picture's")
	assert.Equal(t, float32(30), sizes[f].X)
}

func TestAnImageInAFlexRow(t *testing.T) {
	i := img("tile.png", func(st *computed.Computed) { st.Size.Height = computed.Px(30) })
	row := el(dom.Div,
		func(st *computed.Computed) { st.Display = computed.FlexDisplay; st.AlignItems = computed.AlignStart }, i)
	assert.Equal(t, geom.V2(60, 30), layImages(el(dom.Div, block, row))[i])
}

func TestAPictureOfAFullWidthFillsItsAutoGridTrack(t *testing.T) {
	full := func() *dom.Node {
		return img("tile.png", func(st *computed.Computed) {
			st.Size.Width = computed.Length{Kind: computed.Fixed, Percent: 100, IsPercent: true}
		})
	}
	grid := func(edit func(*computed.Computed), kid *dom.Node) *dom.Node {
		return el(dom.Div, func(st *computed.Computed) {
			st.Display = computed.InlineGrid
			st.Size.Width = computed.Px(30)
			if edit != nil {
				edit(st)
			}
		}, kid)
	}
	stretched, started := full(), full()
	sizes := layImages(el(dom.Div, block, grid(nil, stretched),
		grid(func(st *computed.Computed) { st.JustifyContent = computed.AlignStart }, started)))
	assert.Equal(t, geom.V2(30, 15), sizes[stretched], "its track stretched to the grid's width")
	assert.Equal(t, geom.V2(30, 15), sizes[started], "its track as wide as the grid, the picture no wider")
}

func TestAPictureIsSizedInItsOwnWritingMode(t *testing.T) {
	across := img("tile.png", func(st *computed.Computed) { st.Mode = computed.VerticalRL })
	upright := img("tile.png", nil)
	sizes := layImages(el(dom.Div, block, el(dom.P, block, across),
		el(dom.P, func(st *computed.Computed) { st.Display, st.Mode = computed.Block, computed.VerticalRL }, upright)))
	assert.Equal(t, geom.V2(40, 20), sizes[across])
	assert.Equal(t, geom.V2(40, 20), sizes[upright])
}

func TestAPositionedPictureTransfersItsMinAndMaxSizesThroughItsRatio(t *testing.T) {
	positioned := func(edit func(*computed.Computed)) *dom.Node {
		return img("tile.png", func(st *computed.Computed) {
			st.Position = computed.Absolute
			edit(st)
		})
	}
	short := positioned(func(st *computed.Computed) { st.MaxSize.Height = computed.Px(10) })
	tall := positioned(func(st *computed.Computed) { st.MinSize.Height = computed.Px(40) })
	sizes := layImages(el(dom.P, block, short, tall))
	assert.Equal(t, geom.V2(20, 10), sizes[short])
	assert.Equal(t, geom.V2(80, 40), sizes[tall])
}

func TestAnAspectRatioAloneSetsAPicturesBlockSize(t *testing.T) {
	square := func(st *computed.Computed) { st.AspectRatio = computed.Ratio{W: 1, H: 1} }
	inline := img("tile.png", square)
	positioned := img("tile.png", func(st *computed.Computed) { square(st); st.Position = computed.Absolute })
	vertical := img("tile.png", func(st *computed.Computed) { square(st); st.Mode = computed.VerticalRL })
	sizes := layImages(el(dom.P, block, inline, positioned, vertical))
	assert.Equal(t, geom.V2(40, 40), sizes[inline])
	assert.Equal(t, geom.V2(40, 40), sizes[positioned])
	assert.Equal(t, geom.V2(20, 20), sizes[vertical])
}

func TestAnAutoAspectRatioYieldsToAPicturesNaturalRatio(t *testing.T) {
	auto := func(st *computed.Computed) { st.AspectRatio = computed.Ratio{W: 1, H: 1, Auto: true} }
	natural := img("tile.png", auto)
	positioned := img("tile.png", func(st *computed.Computed) { auto(st); st.Position = computed.Absolute })
	blockWide := img("tile.png", func(st *computed.Computed) {
		auto(st)
		st.Display = computed.Block
		st.Size.Width = computed.Px(100)
	})
	sizes := layImages(el(dom.P, block, natural, positioned, blockWide))
	assert.Equal(t, geom.V2(40, 20), sizes[natural], "the picture's own 2 / 1")
	assert.Equal(t, geom.V2(40, 20), sizes[positioned])
	assert.Equal(t, geom.V2(100, 50), sizes[blockWide], "a block as wide as it is set")
}

func TestAMinimumThroughTheRatioYieldsToTheOtherAxissOwnMaximum(t *testing.T) {
	ratio := func(edit func(st *computed.Computed)) func(st *computed.Computed) {
		return func(st *computed.Computed) {
			st.AspectRatio = computed.Ratio{W: 2, H: 1}
			edit(st)
		}
	}
	capped := img("tile.png", ratio(func(st *computed.Computed) {
		st.MinSize.Width = computed.Px(30)
		st.MaxSize.Height = computed.Px(5)
	}))
	free := img("tile.png", ratio(func(st *computed.Computed) { st.MinSize.Width = computed.Px(60) }))
	sizes := layImages(el(dom.P, block, capped, free))
	assert.Equal(t, geom.V2(30, 5), sizes[capped], "min-width 30 brings min-height 15, held under max-height 5")
	assert.Equal(t, geom.V2(60, 30), sizes[free])
}

// turnedPictures are pictures turned upright by their EXIF orientation.
type turnedPictures struct {
	pictures
	orientations map[string]int
}

func (p turnedPictures) ImageOrientation(url string) int {
	if o, ok := p.orientations[url]; ok {
		return o
	}
	return 1
}

func TestImageOrientationNoneLaysAPictureOutAsStored(t *testing.T) {
	images := turnedPictures{pictures{"photo.jpg": geom.V2(50, 100)}, map[string]int{"photo.jpg": 6}}
	upright := img("photo.jpg", nil)
	stored := img("photo.jpg", func(st *computed.Computed) { st.ImageOrientation = computed.OrientNone })
	root := el(dom.P, block, upright, stored)

	tr := Layout(root, geom.V2(400, 300), ahemFonts{}, Images(images))

	assert.Equal(t, geom.V2(50, 100), tr.Of[upright].Size)
	assert.Equal(t, geom.V2(100, 50), tr.Of[stored].Size)
}
