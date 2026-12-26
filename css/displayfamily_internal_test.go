package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

func TestDisplayIsReadByItsWordAlone(t *testing.T) {
	t.Parallel()
	_, ok := one(readDisplay)(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
	_, ok = readDisplay(word("ruby-base"))
	assert.False(t, ok, "a word that is no display reads as nothing")

	assert.NotNil(t, languageProps["display"].read, "a declaration reads it once, at parse")
}

func TestEachDisplayIsStoredWhole(t *testing.T) {
	t.Parallel()
	part := func(of computed.TablePart) values.DisplayParts {
		return values.DisplayParts{Type: computed.Block, TablePart: of}
	}
	wanted := map[string]values.DisplayParts{
		"inline":             {Type: computed.Inline},
		"block":              {Type: computed.Block},
		"inline-block":       {Type: computed.InlineBlock},
		"flex":               {Type: computed.FlexDisplay},
		"inline-flex":        {Type: computed.InlineFlex},
		"grid":               {Type: computed.GridDisplay},
		"inline-grid":        {Type: computed.InlineGrid},
		"none":               {Type: computed.DisplayNone},
		"contents":           {Type: computed.Contents},
		"list-item":          {Type: computed.Block, ListItem: true},
		"flow-root":          {Type: computed.Block, FlowRoot: true},
		"table":              {Type: computed.Block, Table: true},
		"inline-table":       {Type: computed.InlineBlock, Table: true},
		"table-row":          part(computed.TableRow),
		"table-cell":         part(computed.TableCell),
		"table-row-group":    part(computed.TableRowGroup),
		"table-header-group": part(computed.TableHeaderGroup),
		"table-footer-group": part(computed.TableFooterGroup),
		"table-column":       part(computed.TableColumn),
		"table-column-group": part(computed.TableColumnGroup),
		"table-caption":      part(computed.TableCaption),
		"-webkit-box":        {Type: computed.FlexDisplay, WebkitBox: true},
		"-webkit-inline-box": {Type: computed.InlineFlex, WebkitBox: true},
		"ruby":               {Type: computed.Inline, Ruby: computed.RubyRoot},
		"ruby-text":          {Type: computed.Block, Ruby: computed.RubyText},
	}
	assert.Len(t, wanted, len(displays), "every word of display")

	for value, want := range wanted {
		style := resolvedOn(t, cascade.Element{}, "display: "+value)

		assert.Equal(t, values.NewDisplay(want), displayOf(style), value)
	}
}

func TestADisplayIsInheritedWhole(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"list-item", "flow-root", "table", "inline-table", "table-cell", "-webkit-box", "ruby", "ruby-text",
	} {
		parent := resolvedOn(t, cascade.Element{}, "display: "+value)
		assert.Equal(t, displayOf(parent), displayOf(inheriting(t, parent, "display")), value)
	}

	container := resolvedOn(t, cascade.Element{}, "display: inline-flex")
	assert.Equal(t, computed.FlexDisplay, inheriting(t, container, "display").Display, "a flex item is a block")
}
