package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

func TestASideIsCountedFromTheTopClockwise(t *testing.T) {
	t.Parallel()
	sides := computed.Sides[int]{Top: 1, Right: 2, Bottom: 3, Left: 4}

	*sides.Side(2) = 30

	assert.Equal(t, 1, *sides.Side(0))
	assert.Equal(t, 2, *sides.Side(1))
	assert.Equal(t, 30, sides.Bottom)
	assert.Equal(t, 4, *sides.Side(3))
}

func TestAnOffsetFromTheEndIsWhatIsLeftFromTheStart(t *testing.T) {
	t.Parallel()
	offset := computed.Length{Px: 20}

	assert.Equal(t, offset, offset.FromStart(false))
	assert.InDelta(t, 80, offset.FromStart(true).At(100), 0.001)
}

func TestAnEmptyRuleListIsItsFirstValueAlone(t *testing.T) {
	t.Parallel()
	list := computed.RuleList[int]{Auto: []int{3}}

	assert.Equal(t, list, list.Or(7))
	assert.Equal(t, computed.RuleList[int]{Leading: []int{7}}, computed.RuleList[int]{}.Or(7))
}

func TestEachRuleInsetAndCornerLonghandHasAFieldOfItsOwn(t *testing.T) {
	t.Parallel()
	style := computed.Blank()

	insets := map[*computed.RuleInset]string{}
	for name, get := range computed.RuleInsetLonghands {
		insets[get(style)] = name
	}
	corners := map[*float32]string{}
	for name, get := range computed.CornerShapeLonghands {
		corners[get(style)] = name
	}

	assert.Len(t, insets, 8)
	assert.Len(t, corners, 4)
}

func TestAListOfNoTransformIsTheIdentity(t *testing.T) {
	t.Parallel()

	matrix, whole := computed.ListMatrix(nil)
	sized, wholeOnBox := computed.ListMatrixAt(nil, geom.Vec2{X: 10, Y: 20}, true)

	assert.True(t, whole)
	assert.True(t, wholeOnBox)
	assert.Equal(t, computed.Identity4(), matrix)
	assert.Equal(t, matrix, sized)
}
