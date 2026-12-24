package cascade //nolint:testpackage // reads the package's interpolations

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// viewBox is an object-view-box of one function with four lengths.
func viewBox(kind computed.ViewBoxKind, edges ...computed.Length) computed.ObjectViewBox {
	var b computed.ObjectViewBox
	b.Kind = kind
	copy(b.Values[:], edges)

	return b
}

func TestObjectViewBoxesOfOneFunctionInterpolate(t *testing.T) {
	percent := pct

	for name, c := range map[string]struct{ from, to, want computed.ObjectViewBox }{
		"inset of lengths": {
			viewBox(computed.ViewBoxInset, px(0), px(0), px(0), px(0)),
			viewBox(computed.ViewBoxInset, px(20), px(20), px(20), px(20)),
			viewBox(computed.ViewBoxInset, px(10), px(10), px(10), px(10)),
		},
		"inset of percentages": {
			viewBox(computed.ViewBoxInset, percent(0), percent(0), percent(0), percent(0)),
			viewBox(computed.ViewBoxInset, percent(20), percent(20), percent(20), percent(20)),
			viewBox(computed.ViewBoxInset, percent(10), percent(10), percent(10), percent(10)),
		},
		"rect": {
			viewBox(computed.ViewBoxRect, px(0), px(10), px(20), px(30)),
			viewBox(computed.ViewBoxRect, px(10), px(20), px(30), px(40)),
			viewBox(computed.ViewBoxRect, px(5), px(15), px(25), px(35)),
		},
		"xywh": {
			viewBox(computed.ViewBoxXywh, px(0), px(10), px(20), px(30)),
			viewBox(computed.ViewBoxXywh, px(10), px(20), px(30), px(40)),
			viewBox(computed.ViewBoxXywh, px(5), px(15), px(25), px(35)),
		},
	} {
		got, ok := viewBoxes.lerp(c.from, c.to, 0.5)

		require.True(t, ok, name)
		assert.Equal(t, c.want, got, name)
	}
}

func TestObjectViewBoxesOfTwoKindsFlip(t *testing.T) {
	inset := viewBox(computed.ViewBoxInset, px(0), px(0), px(0), px(0))
	xywh := viewBox(computed.ViewBoxXywh, px(0), px(0), px(1), px(1))
	rect := viewBox(computed.ViewBoxRect, px(0), px(0), px(0), px(0))
	autoEdge := rect
	autoEdge.Auto[0] = true

	_, ok := viewBoxes.lerp(inset, xywh, 0.5)
	assert.False(t, ok, "two functions flip")
	_, ok = viewBoxes.lerp(autoEdge, rect, 0.5)
	assert.False(t, ok, "an auto edge against a length flips")
	_, ok = viewBoxes.lerp(computed.ObjectViewBox{}, inset, 0.5)
	assert.False(t, ok, "none flips")
}

func TestObjectViewBoxesAddEdgeByEdge(t *testing.T) {
	one := viewBox(computed.ViewBoxInset, px(1), px(1), px(1), px(1))
	two := viewBox(computed.ViewBoxInset, px(2), px(2), px(2), px(2))

	sum, ok := viewBoxes.add(one, two, false)

	require.True(t, ok)
	assert.Equal(t, px(3), sum.Values[0])
}
