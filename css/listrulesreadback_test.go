package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// A rule whose subject is a list stands in the bucket of each of its
// alternatives, and an element tries it once a sheet: the rules read back
// for an element hold such a rule of every sheet, not the first sheet's
// alone.
func TestAListRuleOfEverySheetIsReadBack(t *testing.T) {
	t.Parallel()
	item := html.Div(ui.Class("a", "b"))
	doc := page(item,
		css.CSS(":is(.a, .b) { width: 20px }"),
		css.CSS(":is(.a, .b) { height: 10px }"),
	)

	var sheets []*css.Sheet
	for _, m := range css.MatchedRules(doc, item) {
		if m.Selector == ":is(.a, .b)" {
			sheets = append(sheets, m.Sheet)
		}
	}

	assert.Len(t, sheets, 2, "one match a sheet")
	if len(sheets) == 2 {
		assert.NotSame(t, sheets[0], sheets[1])
	}
}
