package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

const definingSheet = `
@property --w { syntax: "<length>"; inherits: false; initial-value: 7px; }
@function --twice(--n <length>) returns <length> { result: calc(var(--n) * 2) }
#d { width: var(--w); height: --twice(4px) }`

func parsedAsBrowser(t *testing.T, src string) *Sheet {
	t.Helper()
	sheet, warnings := Parse("t.css", src, Browser())
	require.Empty(t, warnings)

	return sheet
}

func sizesUnder(media Media, sheet *Sheet) (*cascade.Transitions, func() [2]string) {
	n := el(dom.Div, "d")
	root := page(n)
	tr := cascade.NewTransitions()
	tr.SetMedia(media)
	size := func() [2]string {
		tr.Compute(root, []*Sheet{sheet})
		width, _ := Inspect(tr.Element(n)).ComputedValue("width")
		height, _ := Inspect(tr.Element(n)).ComputedValue("height")

		return [2]string{width, height}
	}

	return tr, size
}

func TestASheetPutInAnotherKeepsItsPropertiesAndFunctions(t *testing.T) {
	own := parsedAsBrowser(t, definingSheet)
	joined, warnings := Join("t.css", "all", []*Sheet{own})
	require.Empty(t, warnings)
	importing := parsedAsBrowser(t, `@import "defining.css";`)
	besideAnImport := parsedAsBrowser(t, `@import "missing.css";`+definingSheet)

	for name, sheet := range map[string]*Sheet{
		"alone":            own,
		"joined":           joined,
		"imported":         WithImports(importing, []*Sheet{own}),
		"beside an import": WithImports(besideAnImport, []*Sheet{nil}),
	} {
		t.Run(name, func(t *testing.T) {
			_, size := sizesUnder(Media{Width: 400, Height: 300}, sheet)

			assert.Equal(t, [2]string{"7px", "8px"}, size())
		})
	}
}

func TestThePropertyOfASheetWinsOverTheOneItImports(t *testing.T) {
	imported := parsedAsBrowser(t, definingSheet)
	outer := parsedAsBrowser(t, `@import "defining.css";
@property --w { syntax: "<length>"; inherits: false; initial-value: 20px; }`)

	_, size := sizesUnder(Media{Width: 400, Height: 300}, WithImports(outer, []*Sheet{imported}))

	assert.Equal(t, [2]string{"20px", "8px"}, size())
}

func TestADefinitionStandsWhileTheMediaItIsPutUnderHolds(t *testing.T) {
	base := `
@property --w { syntax: "<length>"; inherits: false; initial-value: 1px; }
@function --twice(--n <length>) returns <length> { result: 2px }
#d { width: var(--w); height: --twice(4px) }`
	narrow := Media{Width: 400, Height: 300}
	wide := Media{Width: 900, Height: 300}
	own := parsedAsBrowser(t, definingSheet)
	joined, warnings := Join("t.css", "(min-width: 600px)", []*Sheet{own})
	require.Empty(t, warnings)
	importing := parsedAsBrowser(t, `@import "defining.css" (min-width: 600px);`)

	for name, conditional := range map[string]*Sheet{
		"joined":   joined,
		"imported": WithImports(importing, []*Sheet{own}),
	} {
		t.Run(name, func(t *testing.T) {
			sheet, _ := Join("t.css", "", []*Sheet{parsedAsBrowser(t, base), conditional})
			tr, size := sizesUnder(narrow, sheet)

			assert.Equal(t, [2]string{"1px", "2px"}, size())

			tr.SetMedia(wide)
			assert.Equal(t, [2]string{"7px", "8px"}, size())

			tr.SetMedia(narrow)
			assert.Equal(t, [2]string{"1px", "2px"}, size())
		})
	}
}
