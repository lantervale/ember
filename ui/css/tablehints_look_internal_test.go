package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/internal/agent"
)

func TestACellIsHintedByTheNearestTable(t *testing.T) {
	inner, outer := el(dom.Td, ""), el(dom.Td, "")
	nested := attrs(el(dom.Table, ""), "border", "1", "rules", "cols")
	with(nested, with(el(dom.Tbody, ""), with(el(dom.Tr, ""), inner)))
	with(outer, nested)
	table := attrs(el(dom.Table, ""), "border", "1", "cellpadding", "7")
	root := page(with(table, with(el(dom.Tbody, ""), with(el(dom.Tr, ""), outer))))
	styles := cascade.NewTransitions()
	styles.Compute(root, nil)

	assert.Equal(t, computed.BorderInset, styleOf(outer).BorderStyle.Top)
	assert.Equal(t, computed.BorderNone, styleOf(inner).BorderStyle.Top)
	assert.Equal(t, computed.BorderSolid, styleOf(inner).BorderStyle.Left)

	table.SetAttr("rules", "rows")
	styles.Compute(root, nil)

	assert.Equal(t, computed.BorderSolid, styleOf(outer).BorderStyle.Top)
	assert.Equal(t, computed.BorderNone, styleOf(outer).BorderStyle.Left)
	assert.Equal(t, computed.BorderNone, styleOf(inner).BorderStyle.Top, "the nested table's cells keep its own rules")
}

func TestNoHintReadsMoreThanItsKeyHolds(t *testing.T) {
	for _, hint := range agent.Hints() {
		assert.NotEmpty(t, hint.Attributes, hint.Elements)
		assert.LessOrEqual(t, len(hint.Attributes), rules.HintAttributes, hint.Attributes)
	}
}

func TestTheTablesAttributesThatHintWhatIsInside(t *testing.T) {
	read := map[string]bool{}
	for _, hint := range agent.Hints() {
		if hint.From != rules.TableAttributes {
			continue
		}
		for _, attribute := range hint.Attributes {
			read[attribute] = true
		}
	}

	want := map[string]bool{"border": true, "bordercolor": true, "cellpadding": true, "rules": true}
	assert.Equal(t, want, read)
}
