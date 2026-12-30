package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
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

	props := propertyRegistrar{}.Registry([]*Sheet{plain}, nil, nil, holdsNoMedium)

	assert.Nil(t, props, "a plain nil, not a nil pointer in an interface")
	assert.Nil(t, propertyRegistrar{}.Registry(nil, []*registration(nil), nil, holdsNoMedium))
}

func TestAPropertyRuleRegistersItsProperty(t *testing.T) {
	t.Parallel()
	sheet := registering(t, "@property --gap { syntax: '<length>'; inherits: false; initial-value: 4px; }")

	props := propertyRegistrar{}.Registry([]*Sheet{sheet}, nil, nil, holdsNoMedium)

	require.NotNil(t, props)
	assert.True(t, props.Registered("--gap"))
	assert.False(t, props.Registered("--other"))
}

func TestARegisteredPropertyMovesAsItsSyntaxSays(t *testing.T) {
	t.Parallel()
	r, err := register(PropertyDefinition{Name: "--gap", Syntax: "<length>", Initial: "0px"})
	require.NoError(t, err)
	g := &registry{props: map[string]*registration{r.name: r}}

	moved, moves := g.Motion("--gap")(computed.CustomEnd{Value: "0px"}, computed.CustomEnd{Value: "10px"}, 0.5)

	assert.True(t, moves)
	assert.Equal(t, "5px", moved)
}

func TestRegisteringBeforeAnySheetKeepsTheDefinition(t *testing.T) {
	t.Parallel()
	tr := NewTransitions()

	require.NoError(t, defineProperty(tr, PropertyDefinition{Name: "--gap", Syntax: "<length>", Initial: "3px"}))
	tr.SetSheets(nil)
	box := el(dom.Div, "box")
	tr.Compute(page(box), []*Sheet{sheet(t, `#box { width: var(--gap) }`)})

	assert.Equal(t, computed.Px(3), styleOf(box).Size.Width, "the definition's initial value is read")
}
