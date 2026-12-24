package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const svgDefs = `<defs>
  <clipPath id="round" clip-rule="evenodd"><circle cx="50" cy="50" r="40"/></clipPath>
  <clipPath id="shapes">
    <rect x="10" y="20" width="30px" height="40"/>
    <ellipse cx="5" cy="6" rx="2" ry="3"/>
    <polygon points="0,0 10,0 5,8"/>
    <path d="M0 0 L10 10"/>
    <text>no shape</text>
    <rect width="0" height="10"/>
  </clipPath>
  <clipPath id="relative" clipPathUnits="objectBoundingBox"><rect width="0.5" height="0.5"/></clipPath>
</defs>`

func TestAClipPathIsFoundByItsIdWithItsAttributes(t *testing.T) {
	t.Parallel()

	found, ok := clipPathIn(svgDefs, "round")
	require.True(t, ok)
	assert.Equal(t, `<g id="round" clip-rule="evenodd"><circle cx="50" cy="50" r="40"></circle></g>`, found)

	_, ok = clipPathIn(svgDefs, "square")
	assert.False(t, ok, "no clipPath of that id")
}

func TestTheShapesOfAClipPathAreOnePath(t *testing.T) {
	t.Parallel()

	markup, ok := clipPathIn(svgDefs, "shapes")
	require.True(t, ok)
	data, evenOdd, userSpace := clipPathData(markup)

	assert.Equal(t, "M10,20h30v40h-30z "+
		"M3,6A2,3 0 1 0 7,6A2,3 0 1 0 3,6z "+
		"M0,0 10,0 5,8z "+
		"M0 0 L10 10", data)
	assert.False(t, evenOdd)
	assert.True(t, userSpace)
}

func TestAClipPathsRuleAndUnitsAreRead(t *testing.T) {
	t.Parallel()

	round, _ := clipPathIn(svgDefs, "round")
	data, evenOdd, userSpace := clipPathData(round)
	assert.Equal(t, "M10,50A40,40 0 1 0 90,50A40,40 0 1 0 10,50z", data)
	assert.True(t, evenOdd, "the clipPath's own rule")
	assert.True(t, userSpace)

	relative, _ := clipPathIn(svgDefs, "relative")
	_, _, userSpace = clipPathData(relative)
	assert.False(t, userSpace, "objectBoundingBox units")
}
