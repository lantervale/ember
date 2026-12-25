package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// TestASheetStylesWithoutItsText holds the two halves of a sheet apart: one
// that has lost what it keeps of its text styles as before, and writes
// nothing back.
func TestASheetStylesWithoutItsText(t *testing.T) {
	const src = `
@layer base { .card { width: 10px; height: 20px } }
@media (min-width: 1px) { .card { margin-left: 3px } }
@scope (.page) { .card { padding-left: 4px } }
.page { .card { width: 30px } & > .card { margin-top: 5px } }`

	read, warns := Parse("page.css", src, Browser())
	require.Empty(t, warns)
	require.NotEmpty(t, sourceText(read).nests)
	whole := cardOf(read)

	read.Source = nil
	bare := cardOf(read)

	assert.Equal(t, whole, bare)
	assert.Empty(t, SheetText(read))
}

// TestAnImportedSheetStylesWithoutItsText is the same of a sheet with
// another spliced in.
func TestAnImportedSheetStylesWithoutItsText(t *testing.T) {
	inner, _ := Parse("inner.css", `.card { width: 10px; height: 20px }`, Browser())
	outer, warns := Parse("outer.css", `@import "inner.css"; .card { width: 30px }`, Browser())
	require.Empty(t, warns)
	require.Len(t, Imports(outer), 1)

	joined := WithImports(outer, []*Sheet{inner})
	whole := cardOf(joined)

	joined.Source = nil
	bare := cardOf(joined)

	assert.Equal(t, whole, bare)
}

// cardOf is the style s gives a .card in a .page.
func cardOf(s *Sheet) *computed.Computed {
	card := el(dom.Div, "", "card")
	holder := with(el(dom.Div, "", "page"), card)

	cascade.Compute(page(holder), []*Sheet{s})

	return styleOf(card)
}
