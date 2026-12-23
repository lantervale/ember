package css

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
)

// commonLengths are sums of pixels, ems, rems and a percentage, the lengths
// nearly every declaration writes.
//
//nolint:gochecknoglobals // test data
var commonLengths = []string{
	"width: 10px",
	"width: 0",
	"width: 2em",
	"width: 1.5rem",
	"width: 50%",
	"width: 0%",
	"width: calc(50% + 1em - 4px)",
	"width: calc(10px * 2)",
	"width: calc(1rem / 2 + 1em)",
}

// mathLengths wait for the element with more than the font's size: a
// function left on them, a unit beyond em and rem, a flex value.
//
//nolint:gochecknoglobals // test data
var mathLengths = []string{
	"width: min(10px, 5%)",
	"width: round(1em, 4px)",
	"width: 10vw",
	"width: 2ch",
	"grid-template-columns: 1fr",
}

// Every element that places a declaration copies its length, out of the any
// the declaration keeps and into resolve: it stays small (ember#952).
func TestASpecifiedLengthIsCompact(t *testing.T) {
	t.Parallel()
	assert.LessOrEqual(t, unsafe.Sizeof(specifiedLength{}), uintptr(64))
}

func TestACommonLengthKeepsNoMaths(t *testing.T) {
	t.Parallel()
	for _, declaration := range commonLengths {
		s, ok := readLength(component(t, declaration))
		require.True(t, ok, declaration)
		assert.Nil(t, s.dim, "%s is pixels, ems, rems and a percentage", declaration)
	}
	for _, declaration := range mathLengths {
		s, ok := readLength(component(t, declaration))
		require.True(t, ok, declaration)
		assert.NotNil(t, s.dim, "%s waits for the element", declaration)
	}

	fit, _ := readLength(component(t, "grid-template-columns: fit-content(10%)"))
	assert.Nil(t, fit.dim, "fit-content() of a percentage is as common")
	assert.Equal(t, computed.FitContent, fit.kind)
}

// A common length resolves straight, to what its maths resolve to.
func TestACommonLengthResolvesAsItsMathsDo(t *testing.T) {
	t.Parallel()
	x := &ctx{c: computed.Blank(), em: 10, rem: 16}
	for _, declaration := range append(commonLengths, "width: min(10px, 5%)", "width: round(1em, 4px)") {
		c := component(t, declaration)
		s, ok := readLength(c)
		require.True(t, ok, declaration)
		d, err := parseDim(c)
		require.NoError(t, err, declaration)

		byMaths := x.resolveLength(specifiedLength{kind: computed.Fixed, dim: &d})

		assert.Equal(t, byMaths, x.resolveLength(s), declaration)
	}
}
