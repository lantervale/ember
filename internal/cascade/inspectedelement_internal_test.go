package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestNothingAppliesToWhatIsNotStyled(t *testing.T) {
	t.Parallel()

	assert.Empty(t, (&Transitions{}).Element(dom.NewElement(dom.P)).Applying())
}

func TestAStillLonghandShowsNoMovingStyle(t *testing.T) {
	t.Parallel()
	root := dom.NewElement(dom.Div)
	tr := &Transitions{}
	tr.Compute(root, nil)

	_, moves := tr.Element(root).MovingStyle(computed.PropOpacity)
	_, known := tr.Element(root).MovingStyle("no-such-property")

	assert.False(t, moves)
	assert.False(t, known)
	require.NotNil(t, tr.Element(root).Inspected())
	assert.False(t, tr.Element(root).Inspected().InheritsFrom().Styled())
}
