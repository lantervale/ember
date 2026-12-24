package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func registering(t *testing.T, text string) *Sheet {
	t.Helper()
	sheet, warns := Parse("registered.css", text)
	require.Empty(t, warns)

	return sheet
}

func TestNothingRegisteredIsNoRegistry(t *testing.T) {
	t.Parallel()
	plain := registering(t, "p { color: red }")

	props := propertyRegistrar{}.registry([]*Sheet{plain}, nil, holdsForMedium(Media{}))

	assert.Nil(t, props, "a plain nil, not a nil pointer in an interface")
	assert.Nil(t, propertyRegistrar{}.registry(nil, []*registration(nil), holdsForMedium(Media{})))
}

func TestAPropertyRuleRegistersItsProperty(t *testing.T) {
	t.Parallel()
	sheet := registering(t, "@property --gap { syntax: '<length>'; inherits: false; initial-value: 4px; }")

	props := propertyRegistrar{}.registry([]*Sheet{sheet}, nil, holdsForMedium(Media{}))

	require.NotNil(t, props)
	assert.True(t, props.registered("--gap"))
	assert.False(t, props.registered("--other"))
}

func TestARegisteredPropertyMovesAsItsSyntaxSays(t *testing.T) {
	t.Parallel()
	r, err := register(PropertyDefinition{Name: "--gap", Syntax: "<length>", Initial: "0px"})
	require.NoError(t, err)
	g := &registry{props: map[string]*registration{r.name: r}}

	moved, moves := g.motion("--gap")("0px", "10px", 0.5, nil, nil)

	assert.True(t, moves)
	assert.Equal(t, "5px", moved)
}

func TestRegisteringBeforeAnySheetKeepsTheDefinition(t *testing.T) {
	t.Parallel()
	tr := NewTransitions()

	require.NoError(t, DefineProperty(tr, PropertyDefinition{Name: "--gap", Syntax: "<length>", Initial: "0px"}))
	assert.Nil(t, tr.env.props, "no sheets yet, no registry")

	tr.SetSheets(nil)
	require.NotNil(t, tr.env.props)
	assert.True(t, tr.env.props.registered("--gap"))
}
