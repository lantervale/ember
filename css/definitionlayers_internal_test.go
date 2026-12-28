package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
)

const (
	winningDefinitions = `
@function --f() { result: 1px }
@property --w { syntax: "<length>"; inherits: false; initial-value: 1px }`

	losingDefinitions = `
@function --f() { result: 2px }
@property --w { syntax: "<length>"; inherits: false; initial-value: 2px }`

	readingDefinitions = `
#d { width: var(--w); height: --f() }`
)

// The definitions of one name follow the order of the layers, as the declarations
// of rules do: outside any layer first, then the layer named last. In one layer the
// last definition wins.
func TestTheDefinitionInTheStrongestLayerWins(t *testing.T) {
	t.Parallel()

	for name, sheets := range map[string][]string{
		"outside a layer, written first": {
			winningDefinitions + "@layer {" + losingDefinitions + "}",
		},
		"outside a layer, written last": {
			"@layer {" + losingDefinitions + "}" + winningDefinitions,
		},
		"the last layer without a name": {
			"@layer {" + losingDefinitions + "} @layer {" + winningDefinitions + "}",
		},
		"the layer named last, written first": {
			"@layer theme, base; @layer base {" + winningDefinitions + "} @layer theme {" + losingDefinitions + "}",
		},
		"a layer over the one inside it": {
			"@layer base {" + winningDefinitions + "@layer inner {" + losingDefinitions + "}}",
		},
		"the last of one layer": {
			"@layer base {" + losingDefinitions + "} @layer base {" + winningDefinitions + "}",
		},
		"the last outside any layer": {
			losingDefinitions + winningDefinitions,
		},
		"the layer named last, in the sheet before": {
			"@layer base, theme; @layer theme {" + winningDefinitions + "}",
			"@layer base {" + losingDefinitions + "}",
		},
		"the layer named last, in the sheet after": {
			"@layer base, theme; @layer base {" + losingDefinitions + "}",
			"@layer theme {" + winningDefinitions + "}",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			parsed := []*Sheet{parsedAsBrowser(t, readingDefinitions)}
			for _, src := range sheets {
				parsed = append(parsed, parsedAsBrowser(t, src))
			}

			assert.Equal(t, [2]string{"1px", "1px"}, definedSizes(parsed))
		})
	}
}

// A sheet put in another keeps the layers of its definitions, in the layer its
// @import names.
func TestDefinitionsKeepTheirLayerInAnotherSheet(t *testing.T) {
	t.Parallel()

	layered := parsedAsBrowser(t, "@layer base {"+losingDefinitions+"}")
	plain := parsedAsBrowser(t, losingDefinitions)
	winning := parsedAsBrowser(t, "@layer theme {"+winningDefinitions+"}"+readingDefinitions)
	order := parsedAsBrowser(t, "@layer base, theme;")

	joined, warnings := Join("t.css", "all", []*Sheet{order, winning, layered})
	require.Empty(t, warnings)

	ownLayers := parsedAsBrowser(t, `@layer base, theme; @import "a.css"; @import "b.css";`)
	inNone := parsedAsBrowser(t, winningDefinitions+readingDefinitions)
	inALayer := parsedAsBrowser(t, `@import "a.css"; @import "b.css" layer(late);`)

	for name, sheet := range map[string]*Sheet{
		"joined":                    joined,
		"imported":                  WithImports(ownLayers, []*Sheet{winning, layered}),
		"imported in a named layer": WithImports(inALayer, []*Sheet{inNone, plain}),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, [2]string{"1px", "1px"}, definedSizes([]*Sheet{sheet}))
		})
	}
}

// A layer's definition takes over once the one that won over it is gone.
func TestALayersDefinitionStandsOnceTheOthersAreGone(t *testing.T) {
	t.Parallel()

	reading := parsedAsBrowser(t, readingDefinitions)
	layered := parsedAsBrowser(t, "@layer {"+losingDefinitions+"}")
	winning := parsedAsBrowser(t, winningDefinitions)
	n := el(dom.Div, "d")
	root := page(n)
	tr := NewTransitions()

	tr.Compute(root, []*Sheet{reading, winning, layered})
	width, _ := inspect(tr.Element(n)).ComputedValue("width")
	assert.Equal(t, "1px", width)

	tr.Compute(root, []*Sheet{reading, layered})
	width, _ = inspect(tr.Element(n)).ComputedValue("width")
	assert.Equal(t, "2px", width)
}

// definedSizes are the width and the height sheets give the element of id d.
func definedSizes(sheets []*Sheet) [2]string {
	n := el(dom.Div, "d")
	root := page(n)
	tr := NewTransitions()
	tr.Compute(root, sheets)

	width, _ := inspect(tr.Element(n)).ComputedValue("width")
	height, _ := inspect(tr.Element(n)).ComputedValue("height")

	return [2]string{width, height}
}
