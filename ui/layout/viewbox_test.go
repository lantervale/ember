package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func cutBy(b computed.ObjectViewBox) func(*computed.Computed) {
	return func(st *computed.Computed) { st.OwnRare().ObjectViewBox = b }
}

func insetViewBox(top, right, bottom, left float32) computed.ObjectViewBox {
	return computed.ObjectViewBox{
		Kind:   computed.ViewBoxInset,
		Values: [4]computed.Length{computed.Px(top), computed.Px(right), computed.Px(bottom), computed.Px(left)},
	}
}

func TestAnImagesViewBoxIsItsNaturalSize(t *testing.T) {
	cut := img("tile.png", cutBy(insetViewBox(5, 6, 0, 4)))
	assert.Equal(t, geom.V2(30, 15), layImages(el(dom.P, block, cut))[cut], "40 by 20 less its inset")

	wide := img("tile.png", func(st *computed.Computed) {
		cutBy(insetViewBox(0, 20, 0, 0))(st)
		st.Size.Width = computed.Px(40)
	})
	assert.Equal(t, geom.V2(40, 40), layImages(el(dom.P, block, wide))[wide], "the view box's ratio holds")

	empty := img("tile.png", cutBy(insetViewBox(10, 0, 10, 0)))
	assert.Equal(t, geom.V2(40, 20), layImages(el(dom.P, block, empty))[empty], "a box of no area cuts nothing")
}

func TestACanvasesViewBoxIsItsNaturalSize(t *testing.T) {
	c := canvas(map[string]string{"width": "100", "height": "100"}, cutBy(insetViewBox(0, 0, 50, 0)))
	assert.Equal(t, geom.V2(100, 50), layCanvas(c))

	auto := canvas(map[string]string{"width": "100", "height": "100"}, func(s *computed.Computed) {
		cutBy(insetViewBox(0, 0, 50, 0))(s)
		s.Size.Width = computed.Px(50)
	})
	assert.Equal(t, geom.V2(50, 25), layCanvas(auto), "its height from the view box's ratio")
}

func TestAPictureOfShapesIsCutOnlyWhenItHasASize(t *testing.T) {
	sized := box.Intrinsic{Width: 200, Height: 100, Ratio: 2}
	assert.Equal(t, geom.V2(200, 50), layShape(sized, cutBy(insetViewBox(50, 0, 0, 0))))

	proportions := box.Intrinsic{Ratio: 2}
	assert.Equal(t, geom.V2(400, 200), layShape(proportions, cutBy(insetViewBox(50, 0, 0, 0))),
		"no natural size, no view box")

	none := box.Intrinsic{}
	assert.Equal(t, geom.V2(300, 150), layShape(none, cutBy(insetViewBox(50, 0, 0, 0))))
}
