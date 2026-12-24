package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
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
			sheet, warns := cascade.SheetOf("go.css", style.Rule(selector.Tag("p"), style.Margin(style.Px(0)), test.flow, start))
			require.Empty(t, warns)
			tr := cascade.NewTransitions()
			tr.Compute(page(paragraph), []*Sheet{sheet})

			margin, _ := Inspect(tr.Element(paragraph)).ComputedValue(test.side)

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

// A keyword of the cascade, or a var(), leaves a logical property on the side the
// parent's direction and writing mode give it; initial puts it back on the first.
func TestALogicalPropertyFollowsTheParentUnderAKeyword(t *testing.T) {
	properties := map[string]struct {
		parent string
		side   string
	}{
		"direction":    {"rtl", "margin-right"},
		"writing-mode": {"vertical-rl", "margin-top"},
	}
	keywords := map[string]bool{
		"inherit":     true,
		"unset":       true,
		"revert":      true,
		"var(--none)": true,
		"initial":     false,
	}

	for property, given := range properties {
		for keyword, parents := range keywords {
			t.Run(property+": "+keyword, func(t *testing.T) {
				paragraph := el(dom.P, "")
				parent := with(el(dom.Div, ""), paragraph)
				tr := cascade.NewTransitions()
				tr.Compute(page(parent), []*Sheet{sheet(t, `
div { `+property+`: `+given.parent+`; }
p { margin: 0; `+property+`: `+keyword+`; margin-inline-start: 40px; }`)})

				side := "margin-left"
				if parents {
					side = given.side
				}
				margin, _ := Inspect(tr.Element(paragraph)).ComputedValue(side)

				assert.Equal(t, "40px", margin, side)
			})
		}
	}
}
