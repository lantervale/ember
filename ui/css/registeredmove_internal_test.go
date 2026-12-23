package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/conditions"
)

func registryOf(t *testing.T, defs ...PropertyDefinition) *registry {
	t.Helper()
	g := &registry{props: map[string]*registration{}}
	for _, def := range defs {
		r, err := register(def)
		require.NoError(t, err)
		g.props[r.name] = r
	}

	return g
}

func TestAFlipGivesTheNearerEndWithItsCurrentColour(t *testing.T) {
	g := registryOf(t, PropertyDefinition{Name: "--c", Syntax: "auto | <color>", Initial: "auto"})
	from, to := computed.Initial().Clone(), computed.Initial().Clone()
	to.Color = hex("#00f")

	early, movesEarly := g.motion("--c")("auto", "currentcolor", 0.25, from, to)
	late, movesLate := g.motion("--c")("auto", "currentcolor", 0.75, from, to)

	assert.False(t, movesEarly)
	assert.Equal(t, "auto", early)
	assert.False(t, movesLate)
	assert.Equal(t, "rgb(0, 0, 255)", late, "the end's currentcolor is its own style's colour")
}

func TestAnUnregisteredPropertyFlipsHalfway(t *testing.T) {
	g := registryOf(t)
	s := computed.Initial()

	v, moves := g.motion("--x")("1px", "3px", 0.5, s, s)

	assert.False(t, moves)
	assert.Equal(t, "3px", v)
}

func TestARegisteredLengthMovesBetweenItsEnds(t *testing.T) {
	g := registryOf(t, PropertyDefinition{Name: "--l", Syntax: "<length>", Initial: "0px"})
	s := computed.Initial()

	v, moves := g.motion("--l")("10px", "20px", 0.5, s, s)

	assert.True(t, moves)
	assert.Equal(t, "15px", v)
}

func TestTheTextOfACustomValueIsItsOwn(t *testing.T) {
	assert.Equal(t, "1px solid red", customValueText("1px solid red"))
	assert.Empty(t, customValueText(nil))
}

func TestAStyleQueryComparesTheStoredValue(t *testing.T) {
	c := computed.Initial().Clone()
	c.Customs = computed.NewCustoms(map[string]any{"--theme": "dark"}, nil)
	subject := conditions.Container(c, nil)
	holds := func(name string, value any) bool {
		condition := conditions.HasValue(name, value)

		return conditions.Holds(&condition, &subject)
	}

	assert.True(t, holds("--theme", "dark"))
	assert.False(t, holds("--theme", "light"))
	assert.False(t, holds("--other", "dark"))
}
