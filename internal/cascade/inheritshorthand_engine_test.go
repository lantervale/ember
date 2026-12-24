package cascade //nolint:testpackage // reads the restyle count

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// inheritAll sets shorthand to inherit.
func inheritAll(shorthand string) rules.Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:       shorthand,
		Keyword:    rules.Inherit,
		MayInherit: true,
	})
}

func TestAShorthandSetToInheritRestylesOnlyWhatItsLonghandsHandDown(t *testing.T) {
	row := style.Rule(
		selector.Class("row"),
		inheritAll("font"),
	)
	item := style.Rule(
		selector.Class("item"),
		inheritAll("border"),
	)
	open := style.Rule(
		selector.Class("open"),
		style.BackgroundColor(style.Hex("#f00")),
	)
	bordered := style.Rule(
		selector.Class("wide"),
		style.Border(style.Px(3), style.BorderSolid, style.Hex("#000")),
	)
	made, warns := SheetOf("t", row, item, open, bordered)
	require.Empty(t, warns)
	sheets := []*rules.Sheet{made}

	root, menu := wide(100)
	styles := NewTransitions()
	styles.Compute(root, sheets)
	before := styles.computed

	menu.SetAttr("class", "menu open")
	styles.Compute(root, sheets)
	assert.Equal(t, 1, styles.computed-before, "a background restyles the menu alone")

	first := menu.Children()[0]
	first.SetAttr("class", "row wide")
	styles.Compute(root, sheets)
	assert.InDelta(t, 3, styleOf(first.Children()[0]).BorderWidth.Top, 0, "the item takes its row's border")
}
