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

// A logical property follows the direction and the writing mode of the element when
// a rule in Go gives them, as when a sheet does.
func TestALogicalPropertyFollowsADirectionWrittenInGo(t *testing.T) {
	start := rules.NewDeclaration(rules.Parts{
		Name:      "margin-left",
		Logical:   "margin-inline-start",
		Flow:      true,
		Specified: style.Px(40),
		Read:      true,
	})
	tests := map[string]struct {
		flow rules.Declaration
		side string
	}{
		"left to right": {inGo("direction", computed.LTR), "margin-left"},
		"right to left": {inGo("direction", computed.RTL), "margin-right"},
		"vertical":      {inGo("writing-mode", computed.VerticalRL), "margin-top"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			paragraph := el(dom.P, "")
			sheet, warns := SheetOf("go.css", style.Rule(selector.Tag("p"), style.Margin(style.Px(0)), test.flow, start))
			require.Empty(t, warns)
			tr := NewTransitions()
			tr.Compute(page(paragraph), []*Sheet{sheet})

			margin, _ := tr.ComputedValue(paragraph, test.side)

			assert.Equal(t, "40px", margin)
		})
	}
}

func inGo(name string, value any) rules.Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:      name,
		Specified: value,
		Read:      true,
	})
}
