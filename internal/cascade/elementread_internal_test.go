package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

func TestReadingAnElementLeavesItsInspectionAsItWas(t *testing.T) {
	t.Parallel()
	set := &InspectedElement{c: computed.Blank()}
	before := set.c.Clone()

	on := set.Read()
	on.Place(computed.PropOutlineWidth, values.Width{Named: true, Pixels: 3})

	assert.InDelta(t, 3, on.Style().OutlineWidth, 0)
	assert.Equal(t, before, set.c)
}

func TestAnElementReadAnswersAsTheElement(t *testing.T) {
	t.Parallel()
	n := dom.NewElement(dom.Div)
	n.SetAttr("title", "Dusk")
	x := &ctx{c: computed.Blank(), node: n, env: &measures{dppx: 2}}

	on := readOf(x)
	title, has := on.Attribute("title")

	require.True(t, has)
	assert.Equal(t, "Dusk", title)
	assert.InDelta(t, 1.5, on.SnappedWidth(1.7), 0)
	assert.InDelta(t, 0.5, on.SnappedWidth(0.1), 0, "never under a device pixel")
}
