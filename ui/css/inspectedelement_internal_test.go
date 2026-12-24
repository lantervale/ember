package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
)

func TestOnlyADefaultSheetsRuleIsTheAgents(t *testing.T) {
	t.Parallel()
	root, target := dom.NewElement(dom.Div), dom.NewElement(dom.P)
	root.Append(target)
	sheet, _ := Parse("page.css", "p { color: red }")
	tr := &Transitions{}
	tr.Compute(root, []*Sheet{sheet})

	var agents, authors int
	for _, f := range tr.applying(target) {
		if f.agent {
			agents++
			assert.NotSame(t, sheet, f.sheet)
			continue
		}
		authors++
		assert.Same(t, sheet, f.sheet)
	}

	assert.Positive(t, agents)
	assert.Equal(t, 1, authors)
}

func TestNothingAppliesToWhatIsNotStyled(t *testing.T) {
	t.Parallel()

	assert.Empty(t, (&Transitions{}).applying(dom.NewElement(dom.P)))
}

func TestAStillLonghandShowsNoMovingStyle(t *testing.T) {
	t.Parallel()
	root := dom.NewElement(dom.Div)
	tr := &Transitions{}
	tr.Compute(root, nil)

	_, moves := tr.movingStyle(root, propOpacity)
	_, known := tr.movingStyle(root, "no-such-property")

	assert.False(t, moves)
	assert.False(t, known)
	require.NotNil(t, tr.inspectElement(root))
	assert.Nil(t, tr.inspectElement(root).inheritsFrom())
}
