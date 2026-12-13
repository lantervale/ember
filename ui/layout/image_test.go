package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

type pictures map[string]geom.Vec2

func (p pictures) ImageSize(url string) (geom.Vec2, bool) {
	s, ok := p[url]
	return s, ok
}

func img(src string, edit func(*style.Computed)) *dom.Node {
	n := el(dom.Img, func(st *style.Computed) {
		st.Display = style.InlineBlock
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
	w := img("tile.png", func(st *style.Computed) { st.Size.Width = style.Px(80) })
	h := img("tile.png", func(st *style.Computed) { st.Size.Height = style.Px(10) })
	sizes := layImages(el(dom.P, block, w, h))
	assert.Equal(t, geom.V2(80, 40), sizes[w])
	assert.Equal(t, geom.V2(20, 10), sizes[h])
}

func TestBothSidesStretchIt(t *testing.T) {
	i := img("tile.png", func(st *style.Computed) {
		st.Size = style.Size[style.Length]{Width: style.Px(30), Height: style.Px(30)}
	})
	assert.Equal(t, geom.V2(30, 30), layImages(el(dom.P, block, i))[i])
	flat := img("tile.png", func(st *style.Computed) {
		st.Size = style.Size[style.Length]{Width: style.Px(60), Height: style.Px(10)}
	})
	assert.Equal(t, geom.V2(60, 10), layImages(el(dom.P, block, flat))[flat],
		"the height given wins over the picture's ratio")
}

func TestMaxWidthScalesItDown(t *testing.T) {
	i := img("tile.png", func(st *style.Computed) { st.MaxSize.Width = style.Px(20) })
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
	sized := img("nope.png", func(st *style.Computed) { st.Size.Width, st.Size.Height = style.Px(60), style.Px(40) })
	assert.Equal(t, geom.V2(60, 40), layImages(el(dom.P, block, sized))[sized], "a size it's given holds")
}

func TestAGridKeepsAPicturesSizeButWhereToldToStretch(t *testing.T) {
	grid := func(edit func(*style.Computed), kids ...*dom.Node) *dom.Node {
		return el(dom.Div, func(st *style.Computed) {
			st.Display = style.GridDisplay
			st.Size = style.Size[style.Length]{Width: style.Px(200), Height: style.Px(100)}
			if edit != nil {
				edit(st)
			}
		}, kids...)
	}
	kept := img("tile.png", nil)
	wide := img("tile.png", func(st *style.Computed) { st.JustifySelf = style.AlignStretch })
	sizes := layImages(el(dom.Div, block, grid(nil, kept), grid(nil, wide)))
	assert.Equal(t, geom.V2(40, 20), sizes[kept], "normal is start for a replaced box")
	assert.Equal(t, geom.V2(200, 100), sizes[wide], "stretched across, its ratio gives its height")
}

func TestAPictureOfAPercentageWidthGivesWayToAShrunkBox(t *testing.T) {
	i := img("tile.png", func(st *style.Computed) {
		st.Display = style.Block
		st.Size.Width = style.Length{Kind: style.Fixed, Percent: 100, IsPercent: true}
	})
	f := el(dom.Div, func(st *style.Computed) { st.Display = style.Block; st.Float = style.FloatLeft }, i, text("HH"))
	sizes := layImages(el(dom.Div, width(30), f))
	assert.Equal(t, geom.V2(30, 15), sizes[i], "the float is as wide as its room, not the picture's")
	assert.Equal(t, float32(30), sizes[f].X)
}

func TestAnImageInAFlexRow(t *testing.T) {
	i := img("tile.png", func(st *style.Computed) { st.Size.Height = style.Px(30) })
	row := el(dom.Div, func(st *style.Computed) { st.Display = style.FlexDisplay; st.AlignItems = style.AlignStart }, i)
	assert.Equal(t, geom.V2(60, 30), layImages(el(dom.Div, block, row))[i])
}

func TestAPictureOfAFullWidthFillsItsAutoGridTrack(t *testing.T) {
	full := func() *dom.Node {
		return img("tile.png", func(st *style.Computed) {
			st.Size.Width = style.Length{Kind: style.Fixed, Percent: 100, IsPercent: true}
		})
	}
	grid := func(edit func(*style.Computed), kid *dom.Node) *dom.Node {
		return el(dom.Div, func(st *style.Computed) {
			st.Display = style.InlineGrid
			st.Size.Width = style.Px(30)
			if edit != nil {
				edit(st)
			}
		}, kid)
	}
	stretched, started := full(), full()
	sizes := layImages(el(dom.Div, block, grid(nil, stretched),
		grid(func(st *style.Computed) { st.JustifyContent = style.AlignStart }, started)))
	assert.Equal(t, geom.V2(30, 15), sizes[stretched], "its track stretched to the grid's width")
	assert.Equal(t, geom.V2(30, 15), sizes[started], "its track as wide as the grid, the picture no wider")
}

func TestAPictureIsSizedInItsOwnWritingMode(t *testing.T) {
	across := img("tile.png", func(st *style.Computed) { st.Mode = style.VerticalRL })
	upright := img("tile.png", nil)
	sizes := layImages(el(dom.Div, block, el(dom.P, block, across),
		el(dom.P, func(st *style.Computed) { st.Display, st.Mode = style.Block, style.VerticalRL }, upright)))
	assert.Equal(t, geom.V2(40, 20), sizes[across])
	assert.Equal(t, geom.V2(40, 20), sizes[upright])
}

func TestAPositionedPictureTransfersItsMinAndMaxSizesThroughItsRatio(t *testing.T) {
	positioned := func(edit func(*style.Computed)) *dom.Node {
		return img("tile.png", func(st *style.Computed) {
			st.Position = style.Absolute
			edit(st)
		})
	}
	short := positioned(func(st *style.Computed) { st.MaxSize.Height = style.Px(10) })
	tall := positioned(func(st *style.Computed) { st.MinSize.Height = style.Px(40) })
	sizes := layImages(el(dom.P, block, short, tall))
	assert.Equal(t, geom.V2(20, 10), sizes[short])
	assert.Equal(t, geom.V2(80, 40), sizes[tall])
}

func TestAnAspectRatioAloneSetsAPicturesBlockSize(t *testing.T) {
	square := func(st *style.Computed) { st.AspectRatio = style.Ratio{W: 1, H: 1} }
	inline := img("tile.png", square)
	positioned := img("tile.png", func(st *style.Computed) { square(st); st.Position = style.Absolute })
	vertical := img("tile.png", func(st *style.Computed) { square(st); st.Mode = style.VerticalRL })
	sizes := layImages(el(dom.P, block, inline, positioned, vertical))
	assert.Equal(t, geom.V2(40, 40), sizes[inline])
	assert.Equal(t, geom.V2(40, 40), sizes[positioned])
	assert.Equal(t, geom.V2(20, 20), sizes[vertical])
}

func TestAnAutoAspectRatioYieldsToAPicturesNaturalRatio(t *testing.T) {
	auto := func(st *style.Computed) { st.AspectRatio = style.Ratio{W: 1, H: 1, Auto: true} }
	natural := img("tile.png", auto)
	positioned := img("tile.png", func(st *style.Computed) { auto(st); st.Position = style.Absolute })
	blockWide := img("tile.png", func(st *style.Computed) {
		auto(st)
		st.Display = style.Block
		st.Size.Width = style.Px(100)
	})
	sizes := layImages(el(dom.P, block, natural, positioned, blockWide))
	assert.Equal(t, geom.V2(40, 20), sizes[natural], "the picture's own 2 / 1")
	assert.Equal(t, geom.V2(40, 20), sizes[positioned])
	assert.Equal(t, geom.V2(100, 50), sizes[blockWide], "a block as wide as it is set")
}

func TestAMinimumThroughTheRatioYieldsToTheOtherAxissOwnMaximum(t *testing.T) {
	ratio := func(edit func(st *style.Computed)) func(st *style.Computed) {
		return func(st *style.Computed) {
			st.AspectRatio = style.Ratio{W: 2, H: 1}
			edit(st)
		}
	}
	capped := img("tile.png", ratio(func(st *style.Computed) {
		st.MinSize.Width = style.Px(30)
		st.MaxSize.Height = style.Px(5)
	}))
	free := img("tile.png", ratio(func(st *style.Computed) { st.MinSize.Width = style.Px(60) }))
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
	stored := img("photo.jpg", func(st *style.Computed) { st.ImageOrientation = style.OrientNone })
	root := el(dom.P, block, upright, stored)

	tr := Layout(root, geom.V2(400, 300), ahemFonts{}, Images(images))

	assert.Equal(t, geom.V2(50, 100), tr.Of[upright].Size)
	assert.Equal(t, geom.V2(100, 50), tr.Of[stored].Size)
}
