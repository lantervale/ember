package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// A restyle lists the last-child reads of the sheets that make one above their subject,
// and nothing of the others: a page's sheets mostly add nothing, and the list stays nil.
func TestARestyleListsOnlyTheSheetsReadingLastChildAbove(t *testing.T) {
	red := style.Color(style.RGB(255, 0, 0))
	plain, warns := SheetOf("plain", style.Rule(selector.Class("x"), red))
	require.Empty(t, warns)
	reading, warns := SheetOf("reading", style.Rule(selector.Tag("li").LastChild().Descendant(selector.Tag("a")), red))
	require.Empty(t, warns)

	r := &restyler{sheets: []*rules.Sheet{plain, reading, plain}}
	r.readSheets()

	require.Len(t, r.lastOn, 1)
	assert.Same(t, &indexed(reading).lastOn, r.lastOn[0])

	plains := &restyler{sheets: []*rules.Sheet{plain, plain, plain}}
	allocated := testing.AllocsPerRun(10, func() {
		plains.lastOn = nil
		plains.readSheets()
	})

	assert.Nil(t, plains.lastOn)
	assert.Zero(t, allocated)
}
