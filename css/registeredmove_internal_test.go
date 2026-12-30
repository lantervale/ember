package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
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

	early, movesEarly := g.Motion("--c")(
		computed.CustomEnd{Value: "auto", On: from},
		computed.CustomEnd{Value: "currentcolor", On: to},
		0.25,
	)
	late, movesLate := g.Motion("--c")(
		computed.CustomEnd{Value: "auto", On: from},
		computed.CustomEnd{Value: "currentcolor", On: to},
		0.75,
	)

	assert.False(t, movesEarly)
	assert.Equal(t, "auto", early)
	assert.False(t, movesLate)
	assert.Equal(t, "rgb(0, 0, 255)", late, "the end's currentcolor is its own style's colour")
}

func TestAnUnregisteredPropertyFlipsHalfway(t *testing.T) {
	g := registryOf(t)
	s := computed.Initial()

	v, moves := g.Motion("--x")(
		computed.CustomEnd{Value: "1px", On: s},
		computed.CustomEnd{Value: "3px", On: s},
		0.5,
	)

	assert.False(t, moves)
	assert.Equal(t, "3px", v)
}

func TestARegisteredLengthMovesBetweenItsEnds(t *testing.T) {
	g := registryOf(t, PropertyDefinition{Name: "--l", Syntax: "<length>", Initial: "0px"})
	s := computed.Initial()

	v, moves := g.Motion("--l")(
		computed.CustomEnd{Value: "10px", On: s},
		computed.CustomEnd{Value: "20px", On: s},
		0.5,
	)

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
	holds := func(name, value string) bool {
		query := valueQuery{name: name, value: value}

		return query.Holds(c.Customs, nil)
	}

	assert.True(t, holds("--theme", "dark"))
	assert.False(t, holds("--theme", "light"))
	assert.False(t, holds("--other", "dark"))
}

func TestAnEndIsLaidOnWhatIsUnderIt(t *testing.T) {
	s := computed.Initial()
	for name, c := range map[string]struct {
		syntax, under, from, to string
		how                     computed.Composite
		want                    string
	}{
		"lengths":                 {"<length>", "20px", "100px", "200px", computed.ComposeAdd, "145px"},
		"a list, item by item":    {"<number>+", "1 2", "3 4", "5 6", computed.ComposeAdd, "4.5 6.5"},
		"another number of items": {"<length>#", "1px, 2px", "10px", "20px", computed.ComposeAdd, "12.5px"},
		"a word":                  {"auto | <length>", "auto", "10px", "20px", computed.ComposeAdd, "12.5px"},
		"colours past the range": {
			"<color>", "rgb(10, 200, 30)", "rgb(0, 100, 0)", "rgb(0, 100, 0)", computed.ComposeAdd, "rgb(10, 255, 30)",
		},
		"transforms, one list after the other": {
			"<transform-list>", "scale(2)", "scale(3)", "scale(3)", computed.ComposeAdd, "scale(2) scale(3)",
		},
		"transforms of one kind, more of them under": {
			"<transform-function>+", "scale(2) scale(5)", "scale(3)", "scale(3)", computed.ComposeAccumulate,
			"scale(4) scale(5)",
		},
		"transforms, one into the other": {
			"<transform-list>", "scale(2)", "scale(3)", "scale(3)", computed.ComposeAccumulate, "scale(4)",
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := registryOf(t, PropertyDefinition{Name: "--p", Syntax: c.syntax, Initial: c.under})
			under := computed.CustomEnd{Value: c.under, On: s}
			from := computed.CustomEnd{Value: c.from, On: s, Under: &under, How: c.how}
			to := computed.CustomEnd{Value: c.to, On: s, Under: &under, How: c.how}

			got, _ := g.Motion("--p")(from, to, 0.25)

			assert.Equal(t, c.want, got)
		})
	}
}

func TestNothingMovesFromAValueRefused(t *testing.T) {
	g := registryOf(t, PropertyDefinition{Name: "--p", Syntax: "<length>", Initial: "1px"})
	from := computed.CustomEnd{Value: "1px", On: computed.Initial(), Refused: true}
	to := computed.CustomEnd{Value: "100px", On: computed.Initial()}

	early, movesEarly := g.Motion("--p")(from, to, 0.25)
	late, movesLate := g.Motion("--p")(from, to, 0.75)

	assert.False(t, movesEarly)
	assert.Equal(t, "1px", early)
	assert.False(t, movesLate)
	assert.Equal(t, "100px", late)
}
