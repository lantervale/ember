package computed_test

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/stretchr/testify/assert"
)

func TestAViewBoxKeepsThePartOfThePictureItNames(t *testing.T) {
	natural := geom.V2(50, 100)
	px := computed.Px

	inset := computed.ObjectViewBox{Kind: computed.ViewBoxInset, Values: [4]computed.Length{px(50), px(0), px(0), px(10)}}
	r, ok := inset.In(natural)
	assert.True(t, ok)
	assert.Equal(t, geom.Rect{X: 10, Y: 50, W: 40, H: 50}, r, "inset() takes its sides off")

	rect := computed.ObjectViewBox{Kind: computed.ViewBoxRect, Values: [4]computed.Length{px(50), px(50), px(100), px(25)}}
	r, ok = rect.In(natural)
	assert.True(t, ok)
	assert.Equal(t, geom.Rect{X: 25, Y: 50, W: 25, H: 50}, r, "rect() names its edges from the top-left")

	auto := computed.ObjectViewBox{Kind: computed.ViewBoxRect, Auto: [4]bool{true, true, true, true}}
	r, ok = auto.In(natural)
	assert.True(t, ok)
	assert.Equal(t, geom.Rect{W: 50, H: 100}, r, "an auto edge is the picture's own")

	half := computed.Percent(50)
	xywh := computed.ObjectViewBox{Kind: computed.ViewBoxXywh, Values: [4]computed.Length{half, half, half, half}}
	r, ok = xywh.In(natural)
	assert.True(t, ok)
	assert.Equal(t, geom.Rect{X: 25, Y: 50, W: 25, H: 50}, r, "xywh() percentages of the picture's sides")
}

func TestAViewBoxOfNoAreaKeepsTheWholePicture(t *testing.T) {
	natural := geom.V2(50, 100)
	px := computed.Px

	_, ok := computed.ObjectViewBox{}.In(natural)
	assert.False(t, ok, "none")

	empty := computed.ObjectViewBox{Kind: computed.ViewBoxInset, Values: [4]computed.Length{px(50), px(0), px(50), px(0)}}
	_, ok = empty.In(natural)
	assert.False(t, ok, "empty")

	negative := computed.ObjectViewBox{Kind: computed.ViewBoxInset, Values: [4]computed.Length{px(50), px(0), px(100),
		px(0)}}
	_, ok = negative.In(natural)
	assert.False(t, ok, "negative")
}
