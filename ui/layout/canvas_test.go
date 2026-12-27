package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func canvas(attrs map[string]string, edit func(*computed.Computed)) *dom.Node {
	n := el(dom.Canvas, func(st *computed.Computed) {
		st.Display = computed.InlineBlock
		if edit != nil {
			edit(st)
		}
	})
	for k, v := range attrs {
		n.SetAttr(k, v)
	}
	return n
}

func layCanvas(c *dom.Node) geom.Vec2 {
	root := el(dom.Div, nil, c)
	return Layout(root, geom.V2(400, 300), ahemFonts{}).Of[c].Size
}

func TestACanvasIs300By150WithoutAttributes(t *testing.T) {
	assert.Equal(t, geom.V2(300, 150), layCanvas(canvas(nil, nil)), "as in HTML, with no images known")
}

func TestACanvasTakesItsWidthAndHeightAttributes(t *testing.T) {
	assert.Equal(t, geom.V2(120, 80), layCanvas(canvas(map[string]string{"width": "120", "height": "80"}, nil)))
	assert.Equal(t, geom.V2(120, 150),
		layCanvas(canvas(map[string]string{"width": "120"}, nil)), "the other side's default")
	assert.Equal(t, geom.V2(300, 150), layCanvas(canvas(map[string]string{"width": "wide"}, nil)),
		"a value that isn't a number is the default")
}

func TestCSSSizesACanvasKeepingItsRatio(t *testing.T) {
	c := canvas(map[string]string{"width": "120", "height": "80"}, func(s *computed.Computed) {
		s.Size.Width = computed.Px(60)
	})
	assert.Equal(t, geom.V2(60, 40), layCanvas(c))
}

func TestARatioHoldsBetweenContentBoxes(t *testing.T) {
	c := canvas(map[string]string{"width": "120", "height": "60"}, func(s *computed.Computed) {
		s.Size.Width = computed.Px(60)
		s.Padding = computed.All(computed.Px(4))
		s.Border = computed.All[float32](2)
	})
	assert.Equal(t, geom.V2(60, 36), layCanvas(c), "border-box: 60 wide, 48 by 24 inside, padding and border around")
}

func TestAnImagesRatioHoldsBetweenContentBoxesToo(t *testing.T) {
	i := img("tile.png", func(s *computed.Computed) {
		s.Size.Width = computed.Px(60)
		s.Padding = computed.All(computed.Px(4))
		s.Border = computed.All[float32](2)
	})
	assert.Equal(t, geom.V2(60, 36), layImages(el(dom.P, block, i))[i])
}

func TestAReplacedBoxsCalcSizeHeightCarriesItsWidth(t *testing.T) {
	doubled := computed.Length{Kind: computed.Auto, Sized: true, Scale: 2}
	attrs := map[string]string{"width": "60", "height": "20"}

	both := canvas(attrs, func(s *computed.Computed) { s.Size.Height = doubled })
	assert.Equal(t, geom.V2(120, 40), layCanvas(both), "through its proportions")

	asBlock := canvas(attrs, func(s *computed.Computed) {
		s.Display = computed.Block
		s.Size.Height = doubled
	})
	assert.Equal(t, geom.V2(120, 40), layCanvas(asBlock), "a block's too")

	wide := canvas(attrs, func(s *computed.Computed) {
		s.Size.Width = computed.Px(90)
		s.Size.Height = doubled
	})
	assert.Equal(t, geom.V2(90, 60), layCanvas(wide), "twice the height its width gives it")

	padded := canvas(attrs, func(s *computed.Computed) {
		s.Padding = computed.Sides[computed.Length]{Left: computed.Px(5), Top: computed.Px(3)}
		s.Size.Height = doubled
	})
	assert.Equal(t, geom.V2(134, 46), layCanvas(padded), "twice the box with its padding, as border-box has it")
}
