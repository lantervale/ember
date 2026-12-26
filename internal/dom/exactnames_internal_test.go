package dom

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnSvgAloneKeepsTheCaseOfItsNames(t *testing.T) {
	assert.True(t, NewElement(Svg).ExactNames())
	assert.False(t, NewElement(Div).ExactNames())
	assert.False(t, NewNamedElement("mi").ExactNames())
}

func TestSayingTheCaseCountsMarksTheStyleOnce(t *testing.T) {
	n := NewElement(Div)
	clean(n)

	n.SetExactNames(true)
	assert.Equal(t, DirtyStyle, Data(n).Dirty&DirtyStyle)
	assert.True(t, n.ExactNames())

	clean(n)
	n.SetExactNames(true)
	assert.Zero(t, Data(n).Dirty, "said again, nothing changes")
}
