package kit

import (
	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// Form is a box of class "kit-form", a grid of a column of
// labels, right-aligned and muted, beside a column of fields, each row a
// Field, with Separators (Divider) across. Fields stretch across
// their column unless SetFieldWidth gives them one width; a field with a
// width of its own keeps it.
func Form(rows ...*ui.Node) *ui.Node {
	f := newBox(
		ui.Class("kit-form"),
		ui.BaseStyle(formStyle),
	)
	f.Append(rows...)
	return f
}

// Field is a form's row: a label of classes "kit-label" and
// "kit-form-label" reading label, then field, given class "kit-form-field". The
// label is for field's control (the first in it that holds a value, else
// field), which gets the id slug of label when it has none, so automation
// names it by its label.
func Field(label string, field *ui.Node) *ui.Node {
	field.AddClass("kit-form-field")
	control := controlIn(field)
	if slug := automation.Slug(label); control.ID() == "" && slug != "" {
		control.SetAttr("id", slug)
	}
	text := newLabel(
		ui.Class("kit-label", "kit-form-label"),
		ui.BaseStyle(labelStyle),
		ui.For(control.ID()),
		ui.Text(label),
	)
	return newBox(ui.Class("kit-form-row"), text, field)
}

// holdsValue reports a control a label is for: one that is typed in, chosen, checked or
// dragged.
func holdsValue(n *ui.Node) bool {
	switch ui.BehaviourOf(n).String() {
	case "edit-line", "edit-text", "choice", "check", "range":
		return true
	}

	return n.TagName() == "input"
}

// controlIn is the first element from n down that holds a value, else n.
func controlIn(n *ui.Node) *ui.Node {
	if holdsValue(n) {
		return n
	}
	for c := range n.Descendants() {
		if holdsValue(c) {
			return c
		}
	}

	return n
}

// FieldLabel is the label of field's row, nil when field isn't in a row.
func FieldLabel(field *ui.Node) *ui.Node {
	row := field.Parent()
	if row == nil || !row.HasClass("kit-form-row") {
		return nil
	}
	return row.Children()[0]
}

// SetLabelWidth makes form's label column at least w points wide, so
// forms side by side or one above another line their fields up.
func SetLabelWidth(form *ui.Node, w float32) {
	ui.SetStyled(form, style.Set(labelWidth, points(w)))
}

// SetFieldWidth gives form's fields without a width of their own w
// points, 0 to stretch them across their column again.
func SetFieldWidth(form *ui.Node, w float32) {
	if w <= 0 {
		form.RemoveClass("kit-fixed-fields")
		ui.SetStyled(form, style.Set(fieldWidth, style.Auto))
		return
	}

	form.AddClass("kit-fixed-fields")
	ui.SetStyled(form, style.Set(fieldWidth, points(w)))
}
