package layout //nolint:testpackage // tests calc-size() heights on the layout tree

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
)

func TestACalcSizeOfANegativeScaleTakesNoLessThanItsPaddingAndBorder(t *testing.T) {
	shrunk := el(dom.Div, calcSized(-0.5, 25, false), text("HH"))
	gone := el(dom.Div, calcSized(-2, 0, false), text("HH"))
	tr := lay(el(dom.Div, block, shrunk, gone), 200)

	assert.InDelta(t, 30, tr.Of[shrunk].Size.Y, 0.001, "25px less half the content's 10, then the padding")
	assert.InDelta(t, 10, tr.Of[gone].Size.Y, 0.001, "no content height, the padding alone")
}
