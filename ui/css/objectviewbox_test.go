package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func viewBoxOf(t *testing.T, src string) computed.ObjectViewBox {
	t.Helper()
	d := el(dom.Img, "d")
	d.SetAttr("style", "object-view-box: "+src)
	cascade.Compute(page(d), nil)
	return styleOf(d).ObjectViewBox
}

func TestAnObjectViewBoxTakesInsetRectAndXywh(t *testing.T) {
	inset := viewBoxOf(t, "inset(10px 20px)")
	assert.Equal(t, computed.ViewBoxInset, inset.Kind)
	assert.Equal(t, [4]computed.Length{computed.Px(10), computed.Px(20), computed.Px(10), computed.Px(20)}, inset.Values,
		"sides repeated as a box's")

	rect := viewBoxOf(t, "rect(auto 5px auto 10%)")
	assert.Equal(t, computed.ViewBoxRect, rect.Kind)
	assert.Equal(t, [4]bool{true, false, true, false}, rect.Auto)
	assert.Equal(t, computed.Px(5), rect.Values[1])

	xywh := viewBoxOf(t, "xywh(1px 10% 100px 50%)")
	assert.Equal(t, computed.ViewBoxXywh, xywh.Kind)
	assert.Equal(t, computed.Px(100), xywh.Values[2])
}

func TestAnObjectViewBoxOfAnotherShapeIsRefused(t *testing.T) {
	for _, src := range []string{
		"circle(10px)", "ellipse(10px 20px)", "polygon(10px 20px 30px)", `path("M20,80 L50,20")`, "blah",
		"xywh(1px 10%)", "xywh(0 0 -1px 2px)", "inset(1px) inset(2px)", "inset(10px round 5px)",
	} {
		assert.Error(t, checkObjectViewBox(componentsOf(src)), src)
	}
	assert.NoError(t, checkObjectViewBox(componentsOf("none")))
}

func TestAnObjectViewBoxIsWrittenAsChromeWritesIt(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"none", "none"},
		{"inset(10%)", "inset(10%)"},
		{"inset(10px 20px 30px 40px)", "inset(10px 20px 30px 40px)"},
		{"inset(0)", "inset(0px)"},
		{"rect(1px 10% 100px 50%)", "rect(1px 10% 100px 50%)"},
		{"rect(auto auto auto auto)", "rect(auto auto auto auto)"},
		{"xywh(1px 10% 100px 50%)", "xywh(1px 10% 100px 50%)"},
	} {
		d := el(dom.Img, "d")
		d.SetAttr("style", "object-view-box: "+c.src)
		cascade.Compute(page(d), nil)
		assert.Equal(t, c.want, viewBoxText(styleOf(d)), c.src)
	}
}

func TestChangingObjectViewBoxLaysThePictureOutAgain(t *testing.T) {
	img := el(dom.Img, "i")
	root := page(img)
	cascade.Compute(root, nil)
	root.Walk(func(n *dom.Node) bool {
		dom.Data(n).Dirty = 0
		return true
	})

	img.SetAttr("style", "object-view-box: inset(10%)")
	cascade.Compute(root, nil)

	assert.NotZero(t, dom.Data(img).Dirty&dom.DirtyLayout, "the view box is the picture's natural size")
}
