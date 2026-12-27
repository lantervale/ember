package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// The matcher keeps the sheets' indexes from one element to the next; a
// new set of sheets, of the same count or not, is read afresh: the rule
// of the sheet added applies, a removed one's no more.
func TestASheetSwappedForAnotherIsMatchedAfresh(t *testing.T) {
	t.Parallel()
	item := html.Div(ui.Class("a"))
	doc := page(item, css.CSS(".a { width: 20px }"))
	got, _ := css.ComputedValueBeforeLayout(doc, item, "width")
	assert.Equal(t, "20px", got)

	second := css.AddSheet(doc, ".a { width: 30px }")
	got, _ = css.ComputedValueBeforeLayout(doc, item, "width")
	assert.Equal(t, "30px", got, "a sheet added")

	second.Remove()
	third := css.AddSheet(doc, ".a { width: 40px }")
	got, _ = css.ComputedValueBeforeLayout(doc, item, "width")
	assert.Equal(t, "40px", got, "one sheet swapped for another, the count the same")

	third.Remove()
	got, _ = css.ComputedValueBeforeLayout(doc, item, "width")
	assert.Equal(t, "20px", got, "a sheet removed")
}
