package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestAShorthandReadThroughAVariableIsLate(t *testing.T) {
	t.Parallel()

	for text, late := range map[string]bool{
		"margin: var(--space)":                    true,
		"border: 1px solid var(--edge, red)":      true,
		"margin-inline: env(--side, 2px)":         true,
		"padding: attr(data-space px, 3px)":       true,
		"margin: attr(data-space type(<length>))": false,
		"margin: 1px":                             false,
	} {
		declarations, _ := ParseInline(text)
		require.NotEmpty(t, declarations, text)

		assert.Equal(t, late, declarations[0].Late() != nil, text)
	}
}

func TestALateShorthandComputesAsItsTextDoes(t *testing.T) {
	t.Parallel()

	for late, written := range map[string]string{
		"margin: var(--two)":                                "margin: 1px 2em",
		"margin-inline: var(--two); direction: rtl":         "margin-inline: 1px 2em; direction: rtl",
		"border: var(--edge)":                               "border: 3px dashed currentcolor",
		"background: var(--missing, red) repeat-x":          "background: red repeat-x",
		"font: var(--font)":                                 "font: italic 20px/2 serif",
		"padding: calc(var(--one) * 3) attr(data-side px)":  "padding: 3px 7px",
		"padding: calc(sibling-index() * 1px)":              "padding: 1px",
		"margin: 5px; margin: var(--keyword)":               "margin: inherit",
		"margin: 5px; margin: var(--missing)":               "margin: 0",
		"margin: 5px; margin: var(--wrong)":                 "margin: 0",
		"animation: var(--missing, slide) 2s; color: green": "animation: slide 2s; color: green",
	} {
		assert.Equal(t, shorthandStyle(t, written), shorthandStyle(t, late), late)
	}
}

// shorthandStyle is the style of an element whose rule holds declarations, in a
// parent with margins and custom properties of its own.
func shorthandStyle(t *testing.T, declarations string) *computed.Computed {
	t.Helper()
	sheets := []*Sheet{sheet(t, `
		#parent {
			margin: 11px;
			--one: 1px;
			--two: 1px 2em;
			--edge: 3px dashed currentcolor;
			--font: italic 20px/2 serif;
			--keyword: inherit;
			--wrong: solid;
		}
		#styled { `+declarations+` }
	`)}
	parent, styled := el(dom.Div, "parent"), el(dom.Div, "styled")
	styled.SetAttr("data-side", "7")
	parent.Append(styled)

	Compute(page(parent), sheets)

	return styleOf(styled).Clone()
}
