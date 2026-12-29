package cascade //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestImageOrientationIsFromImageOrNoneAndInherited(t *testing.T) {
	child := el(dom.Img, "c")
	parent := with(el(dom.Div, "p"), child)
	parent.SetAttr("style", "image-orientation: none")
	Compute(page(parent), nil, nil)

	assert.Equal(t, computed.OrientNone, styleOf(parent).ImageOrientation)
	assert.Equal(t, computed.OrientNone, styleOf(child).ImageOrientation, "inherited")

	plain := el(dom.Img, "d")
	plain.SetAttr("style", "image-orientation: 90deg")
	Compute(page(plain), nil, nil)
	assert.Equal(t, computed.OrientFromImage, styleOf(plain).ImageOrientation, "an angle is refused: from-image")
}

func TestChangingImageOrientationLaysThePictureOutAgain(t *testing.T) {
	img := el(dom.Img, "i")
	root := page(img)
	Compute(root, nil, nil)
	dom.Walk(root, func(n *dom.Node) bool {
		dom.Data(n).Dirty = 0
		return true
	})

	img.SetAttr("style", "image-orientation: none")
	Compute(root, nil, nil)

	assert.NotZero(t, dom.Data(img).Dirty&dom.DirtyLayout, "a turned picture swaps its sides")
}
