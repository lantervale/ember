package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// kwTable is display: table, a block laid out as a table (readDisplay).
const kwTable = "table"

// displays are the display types each word of display lays out as: a list
// item, a flow root, a table and its parts are blocks with a flag beside
// (readDisplay).
//
//nolint:gochecknoglobals,goconst // lookup table
var displays = map[string]computed.Display{
	"inline": computed.Inline, "block": computed.Block, "inline-block": computed.InlineBlock,
	"flex": computed.FlexDisplay, "inline-flex": computed.InlineFlex, "grid": computed.GridDisplay,
	"inline-grid": computed.InlineGrid, "none": computed.DisplayNone, "contents": computed.Contents,
	"list-item": computed.Block, "flow-root": computed.Block, kwTable: computed.Block,
	"inline-table": computed.InlineBlock,
	"table-row":    computed.Block, "table-cell": computed.Block, "table-row-group": computed.Block,
	"table-header-group": computed.Block, "table-footer-group": computed.Block, "table-column": computed.Block,
	"table-column-group": computed.Block, "table-caption": computed.Block,
	"-webkit-box": computed.FlexDisplay, "-webkit-inline-box": computed.InlineFlex,
	kwRuby:      computed.Inline,
	"ruby-text": computed.Block,
}

//nolint:gochecknoglobals // lookup table
var rubyParts = map[string]computed.RubyPart{
	kwRuby:      computed.RubyRoot,
	"ruby-text": computed.RubyText,
}

//nolint:gochecknoglobals // lookup table
var tableParts = map[string]computed.TablePart{
	"table-row": computed.TableRow, "table-cell": computed.TableCell, "table-row-group": computed.TableRowGroup,
	"table-header-group": computed.TableHeaderGroup, "table-footer-group": computed.TableFooterGroup,
	"table-column": computed.TableColumn, "table-column-group": computed.TableColumnGroup,
	"table-caption": computed.TableCaption,
}

// readDisplay reads display's word as the display type it lays out as and
// what the word says beside it, with nothing of the element; a word that
// is no display reads as nothing, the inline of no flag.
func readDisplay(c Component) (values.Display, bool) {
	word := strings.ToLower(c.Text)
	display, ok := displays[word]
	if !ok {
		return values.Display{}, false
	}

	return values.NewDisplay(values.DisplayParts{
		Type:      display,
		ListItem:  word == "list-item",
		FlowRoot:  word == "flow-root",
		Table:     word == kwTable || word == "inline-table",
		TablePart: tableParts[word],
		Ruby:      rubyParts[word],
		WebkitBox: word == "-webkit-box" || word == "-webkit-inline-box",
	}), true
}
