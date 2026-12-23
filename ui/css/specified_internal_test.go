package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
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
	require.True(t, width.read)
	asRead, _ := readLength(items(width.Value)[0])
	assert.Equal(t, asRead, width.specified)

	overflow := declaration(t, "overflow-x: Hidden")
	require.True(t, overflow.read)
	assert.Equal(t, computed.Hidden, overflow.specified)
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
		"a logical longhand":      "margin-inline-start: 2px",
		"a colour, schemed":       "background-color: light-dark(white, black)",
		"a longhand by hand":      "line-clamp: 3",
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := declaration(t, text)
			assert.False(t, d.read, text)
			assert.Nil(t, d.specified, text)
		})
	}
}

func TestPlacingWhatWasReadComputesAsReadingDoes(t *testing.T) {
	const decls = "font-size: 10px; width: 2em; min-width: 5%; overflow-x: hidden"
	placed := computedOf(t, decls)

	sh, warns := Parse("read.css", "#d { "+decls+" }", Browser())
	require.Empty(t, warns)
	for r := range sh.Rules {
		for i := range sh.Rules[r].Decls {
			d := &sh.Rules[r].Decls[i]
			d.read, d.specified = false, nil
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
	sh.Rules[0].Decls[1] = edited[0]
	assert.Equal(t, float32(30), widthUnder(t, sh), "the new declaration read its own value")

	byHand := Declaration{Name: "width", Value: items(edited[0].Value)}
	byHand.Value = []Component{{Kind: Dimension, Text: "4em", Num: 4, Unit: "em"}}
	sh.Rules[0].Decls[1] = byHand
	assert.False(t, byHand.read)
	assert.Equal(t, float32(40), widthUnder(t, sh), "a declaration the parser did not make is read on the element")
}
