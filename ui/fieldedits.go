package ui

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/textedit"
)

// FieldEdit is an edit an Edit menu's item makes to a text field.
type FieldEdit int

const (
	EditUndo FieldEdit = iota + 1
	EditRedo
	EditCut
	EditCopy
	EditPaste
	EditSelectAll
)

// Edits makes a menu item, when chosen, edit the text field the focus left
// for the menus, and give it the focus back: an Edit menu's Undo, Cut,
// Copy… The menu holding the focus, a click on the item would edit nothing
// otherwise; its shortcut edits the field without it.
func Edits(e FieldEdit) Arg {
	return option(func(n *Node) { dom.Data(n).SetEdit(int(e)) })
}

// keepMenuField keeps the text field the focus leaves for a menu, and
// forgets it once the focus goes anywhere but the menus.
func (d *Document) keepMenuField(before, after *Node) {
	if after == nil || menuBoxOf(after) == nil {
		d.menuField = nil
		return
	}
	if textOf(d.machine(before)) != nil {
		d.menuField = before
	}
}

// editField makes the edit of the chosen item n to field, the text field
// the focus left for the menus, which takes the focus back.
func (d *Document) editField(n, field *Node) {
	edit := FieldEdit(dom.Data(n).Edit())
	if edit == 0 || field == nil {
		return
	}
	t := textOf(d.machine(field))
	if t == nil {
		return
	}
	d.moveFocus(func() bool { return d.focus.Set(field, d.focus.Active()) })

	d.keepComposed(field, t)

	var clip textedit.Clipboard
	if win := d.owner.win; win != nil {
		clip = win
	}
	events := t.Key(edit.action(), false, clip)
	d.fire(field, events)
}

// action is the editor's action for e.
func (e FieldEdit) action() textedit.Action {
	switch e {
	case EditUndo:
		return textedit.Undo
	case EditRedo:
		return textedit.Redo
	case EditCut:
		return textedit.Cut
	case EditCopy:
		return textedit.Copy
	case EditPaste:
		return textedit.Paste
	case EditSelectAll:
		return textedit.SelectAll
	}
	return textedit.None
}
