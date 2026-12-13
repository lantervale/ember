package style_test

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/style"
	"github.com/stretchr/testify/assert"
)

func TestAViewBoxKeepsThePartOfThePictureItNames(t *testing.T) {
	natural := geom.V2(50, 100)
	px := style.Px

	inset := style.ObjectViewBox{Kind: style.ViewBoxInset, Values: [4]style.Length{px(50), px(0), px(0), px(10)}}
	r, ok := inset.In(natural)
	assert.True(t, ok)
	assert.Equal(t, geom.Rect{X: 10, Y: 50, W: 40, H: 50}, r, "inset() takes its sides off")

	rect := style.ObjectViewBox{Kind: style.ViewBoxRect, Values: [4]style.Length{px(50), px(50), px(100), px(25)}}
	r, ok = rect.In(natural)
	assert.True(t, ok)
	assert.Equal(t, geom.Rect{X: 25, Y: 50, W: 25, H: 50}, r, "rect() names its edges from the top-left")

	auto := style.ObjectViewBox{Kind: style.ViewBoxRect, Auto: [4]bool{true, true, true, true}}
	r, ok = auto.In(natural)
	assert.True(t, ok)
	assert.Equal(t, geom.Rect{W: 50, H: 100}, r, "an auto edge is the picture's own")

	half := style.Percent(50)
	xywh := style.ObjectViewBox{Kind: style.ViewBoxXywh, Values: [4]style.Length{half, half, half, half}}
	r, ok = xywh.In(natural)
	assert.True(t, ok)
	assert.Equal(t, geom.Rect{X: 25, Y: 50, W: 25, H: 50}, r, "xywh() percentages of the picture's sides")
}

func TestAViewBoxOfNoAreaKeepsTheWholePicture(t *testing.T) {
	natural := geom.V2(50, 100)
	px := style.Px

	_, ok := style.ObjectViewBox{}.In(natural)
	assert.False(t, ok, "none")

	empty := style.ObjectViewBox{Kind: style.ViewBoxInset, Values: [4]style.Length{px(50), px(0), px(50), px(0)}}
	_, ok = empty.In(natural)
	assert.False(t, ok, "empty")

	negative := style.ObjectViewBox{Kind: style.ViewBoxInset, Values: [4]style.Length{px(50), px(0), px(100), px(0)}}
	_, ok = negative.In(natural)
	assert.False(t, ok, "negative")
}
