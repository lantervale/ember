package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

type editBar struct {
	l                                *live
	field, other                     *ui.Node
	edit                             *ui.Node
	undo, cut, copyItem, paste, find *ui.Node
	all                              *ui.Node
}

func editMenubar(t *testing.T) *editBar {
	b := &editBar{}
	b.undo = item("Undo", ui.Edits(ui.EditUndo))
	b.cut = item("Cut", ui.Edits(ui.EditCut))
	b.copyItem = item("Copy", ui.Edits(ui.EditCopy))
	b.paste = item("Paste", ui.Edits(ui.EditPaste))
	b.all = item("Select All", ui.Edits(ui.EditSelectAll))
	b.find = item("Find")
	editMenu := menu(
		b.undo,
		b.cut,
		b.copyItem,
		b.paste,
		b.all,
		b.find,
	)
	b.edit = html.Span(
		ui.Attr("role", "menuitem"),
		css.Style("position: relative; display: inline-block; padding: 0 8px"),
		ui.Text("Edit"),
		editMenu,
	)
	bar := html.Div(
		ui.Attr("role", "menubar"),
		b.edit,
	)
	b.field = html.Input(css.Style("display: block; margin-top: 200px"))
	b.other = html.Button(ui.Text("Other"))
	b.l = liveDoc(t, bar, b.field, b.other)

	return b
}

// choose clicks the bar's Edit menu open, then it.
func (b *editBar) choose(it *ui.Node) {
	b.l.clickAt(b.edit)
	b.l.clickAt(it)
}

func TestAnEditItemClickedEditsTheFieldTheMenusTookTheFocusFrom(t *testing.T) {
	b := editMenubar(t)
	l := b.l
	l.doc.Focus(b.field)
	l.doc.SetValue(b.field, "hello world")
	l.doc.SetSelectionRange(b.field, 0, 5)
	l.frames(1)

	b.choose(b.copyItem)
	assert.Equal(t, "hello", l.win.Clipboard(), "Copy copies the field's selection")
	assert.True(t, l.doc.Focused(b.field), "the field has the focus back")

	b.choose(b.cut)
	assert.Equal(t, " world", l.doc.Value(b.field), "Cut takes the selection out")

	b.choose(b.all)
	from, to := l.doc.SelectionRange(b.field)
	assert.Equal(t, [2]int{0, 6}, [2]int{from, to}, "Select All selects all its text")

	b.choose(b.paste)
	assert.Equal(t, "hello", l.doc.Value(b.field), "Paste puts the clipboard in place of the selection")

	b.choose(b.undo)
	assert.Equal(t, " world", l.doc.Value(b.field), "Undo takes the paste back")
}

func TestAnEditItemEditsNoFieldTheFocusLeftForElsewhere(t *testing.T) {
	b := editMenubar(t)
	l := b.l
	l.doc.Focus(b.field)
	l.doc.SetValue(b.field, "hello")
	l.doc.SetSelectionRange(b.field, 0, 5)
	l.frames(1)
	l.clickAt(b.other)
	require.True(t, l.doc.Focused(b.other))

	b.choose(b.cut)
	assert.Equal(t, "hello", l.doc.Value(b.field), "the field left before the menus opened keeps its text")
	assert.False(t, l.doc.Focused(b.field))
}

func TestAMenuItemWithoutAnEditLeavesTheField(t *testing.T) {
	b := editMenubar(t)
	l := b.l
	l.doc.Focus(b.field)
	l.doc.SetValue(b.field, "hello")
	l.frames(1)

	b.choose(b.find)
	assert.Contains(t, l.clicks, b.find)
	assert.Equal(t, "hello", l.doc.Value(b.field))
	assert.False(t, l.doc.Focused(b.field), "the focus goes back to the menubar, as ever")
}
