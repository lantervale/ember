package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// declaration parses one declaration as a sheet does.
func declaration(t *testing.T, text string) Declaration {
	t.Helper()
	decls, warns := ParseInline(text, Browser())
	require.Empty(t, warns)
	require.Len(t, decls, 1)

	return decls[0]
}

func TestADescribedDeclarationReadsOnceAtParse(t *testing.T) {
	t.Parallel()

	width := declaration(t, "width: 2em")
	placed, read := width.Specified()
	require.True(t, read)
	asRead, _ := readLength(items(sourceOf(&width).value)[0])
	assert.Equal(t, asRead, placed)

	margin := declaration(t, "margin-inline-start: 2em")
	placed, read = margin.Specified()
	require.True(t, read, "a logical longhand, whatever side it lands on")
	assert.Equal(t, asRead, placed)

	overflow := declaration(t, "overflow-x: Hidden")
	placed, read = overflow.Specified()
	require.True(t, read)
	assert.Equal(t, computed.Hidden, placed)
}

func TestWhatTheElementCanChangeIsNotReadAtParse(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"a variable":              "width: var(--w)",
		"a keyword":               "width: inherit",
		"a variable in calc()":    "width: calc(1px + var(--w))",
		"an attribute in calc()":  "width: calc(attr(data-w type(<length>)) * 2)",
		"an environment variable": "padding-left: calc(env(safe-area-inset-left) + 1px)",
		"a sibling's place":       "width: calc(sibling-index() * 10px)",
		"a rolled back value":     "width: revert",
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := declaration(t, text)
			specified, read := d.Specified()
			assert.False(t, read, text)
			assert.Nil(t, specified, text)
		})
	}
}

func TestPlacingWhatWasReadComputesAsReadingDoes(t *testing.T) {
	const decls = "font-size: 10px; width: 2em; min-width: 5%; overflow-x: hidden"
	placed := computedOf(t, decls)

	sh, warns := Parse("read.css", "#d { "+decls+" }", Browser())
	require.Empty(t, warns)
	for r := range sh.Rules {
		for i := range sh.Rules[r].Declarations() {
			d := &sh.Rules[r].Declarations()[i]
			*d = rules.NewDeclaration(rules.Parts{Name: d.Name(), Source: d.Source()})
		}
	}
	d := el(dom.Div, "d")
	Compute(page(d), []*Sheet{sh})
	read := styleOf(d)

	assert.Equal(t, read.Size.Width, placed.Size.Width)
	assert.Equal(t, read.MinSize.Width, placed.MinSize.Width)
	assert.Equal(t, read.Overflow.Width, placed.Overflow.Width)
	assert.Equal(t, float32(20), placed.Size.Width.Px, "2em of a 10px font")
}

// widthUnder is the width of a div styled by sheet, computed afresh.
func widthUnder(t *testing.T, sh *Sheet) float32 {
	t.Helper()
	d := el(dom.Div, "d")
	Compute(page(d), []*Sheet{sh})

	return styleOf(d).Size.Width.Px
}

// A value changed through the CSSOM is a declaration parsed anew, so what
// it read is its own; one built without the parser has read nothing and
// computes by reading, as before.
func TestAChangedDeclarationPlacesNothingStale(t *testing.T) {
	sh, warns := Parse("edit.css", "#d { font-size: 10px; width: 2em }", Browser())
	require.Empty(t, warns)
	require.Equal(t, float32(20), widthUnder(t, sh))

	edited, warns := ParseInline("width: 3em", Browser())
	require.Empty(t, warns)
	sh.Rules[0].Declarations()[1] = edited[0]
	assert.Equal(t, float32(30), widthUnder(t, sh), "the new declaration read its own value")

	fourEm := []Component{{Token: Token{Kind: Dimension, Text: "4em", Num: 4, Unit: "em"}}}
	byHand := rules.NewDeclaration(rules.Parts{Name: "width", Source: &source{value: fourEm}})
	sh.Rules[0].Declarations()[1] = byHand
	assert.Equal(t, float32(40), widthUnder(t, sh), "a declaration the parser did not make is read on the element")
}

// TestADeclarationWithoutTextStyles is what a rule written in Go gives the
// engine: a value of the property's own type, and nothing of the language.
func TestADeclarationWithoutTextStyles(t *testing.T) {
	sh, warns := Parse("page.css", "#d { font-size: 10px; width: 1px }", Browser())
	require.Empty(t, warns)
	threeEm := declaration(t, "width: 3em")
	specified, read := threeEm.Specified()
	require.True(t, read)

	sh.Rules[0].Declarations()[1] = rules.NewDeclaration(rules.Parts{Name: "width", Specified: specified, Read: true})

	assert.Equal(t, float32(30), widthUnder(t, sh))
}
