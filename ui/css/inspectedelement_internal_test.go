package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestOnlyADefaultSheetsRuleIsTheAgents(t *testing.T) {
	t.Parallel()
	root, target := dom.NewElement(dom.Div), dom.NewElement(dom.P)
	root.Append(target)
	red := style.Rule(selector.Tag("p"), style.Color(style.Hex("#f00")))
	sheet, _ := SheetOf("page", red)
	tr := &Transitions{}
	tr.Compute(root, []*rules.Sheet{sheet})

	var agents, authors int
	for _, f := range tr.Element(target).applying() {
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

	assert.Empty(t, (&Transitions{}).Element(dom.NewElement(dom.P)).applying())
}

func TestAStillLonghandShowsNoMovingStyle(t *testing.T) {
	t.Parallel()
	root := dom.NewElement(dom.Div)
	tr := &Transitions{}
	tr.Compute(root, nil)

	_, moves := tr.Element(root).movingStyle(computed.PropOpacity)
	_, known := tr.Element(root).movingStyle("no-such-property")

	assert.False(t, moves)
	assert.False(t, known)
	require.NotNil(t, tr.Element(root).inspected())
	assert.False(t, tr.Element(root).inspected().inheritsFrom().styled())
}
