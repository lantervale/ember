package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func TestImageOrientationIsFromImageOrNoneAndInherited(t *testing.T) {
	child := el(dom.Img, "c")
	parent := with(el(dom.Div, "p"), child)
	parent.SetStyle("image-orientation: none")
	Compute(page(parent), nil)

	assert.Equal(t, style.OrientNone, styleOf(parent).ImageOrientation)
	assert.Equal(t, style.OrientNone, styleOf(child).ImageOrientation, "inherited")

	plain := el(dom.Img, "d")
	plain.SetStyle("image-orientation: 90deg")
	Compute(page(plain), nil)
	assert.Equal(t, style.OrientFromImage, styleOf(plain).ImageOrientation, "an angle is refused: from-image")
}
