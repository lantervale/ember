package dom

import "slices"

const formAttr = "form"

// SetFormOf ties field to form, which it is not inside, or ends its tie for nil. HTML's parser
// makes one of a field written in a form that a table does not take: the form stands empty in
// the table, and the field in a cell.
//
// The tie ends as HTML has it: once the field or the form is taken out and the other is not
// taken out with it, and once the field's form attribute is written or taken away.
func SetFormOf(field, form *Node) {
	if field.pipe.FormGiven() == form {
		return
	}

	field.endTie()
	if form == nil {
		return
	}

	field.pipe.SetFormGiven(form)
	form.pipe.SetFieldsGiven(append(form.pipe.FieldsGiven(), field))
	field.noteTies()
	form.noteTies()
	field.ownerChanged()
}

// FormGiven is the form field is tied to (SetFormOf), nil for none.
func FormGiven(field *Node) *Node { return field.pipe.FormGiven() }

func (n *Node) endTie() {
	form := n.pipe.FormGiven()
	if form == nil {
		return
	}

	n.pipe.SetFormGiven(nil)
	left := slices.DeleteFunc(slices.Clone(form.pipe.FieldsGiven()), func(f *Node) bool { return f == n })
	form.pipe.SetFieldsGiven(left)
	n.ownerChanged()
}

// ownerChanged notes that a field's form is another, as its form attribute would.
func (n *Node) ownerChanged() {
	n.changed("[" + formAttr)
	n.mark(DirtyStyle | DirtyTree)
}

// noteTies notes that n has a tie, or that something below it has. What it stands in keeps the
// note when it goes, and may be looked through once more for nothing.
func (n *Node) noteTies() {
	for ; n != nil && !n.pipe.tied; n = n.parent {
		n.pipe.tied = true
	}
}

// endTiesOut ends each tie between n, or what it holds, and what stands outside it: n is being
// taken out.
func (n *Node) endTiesOut() {
	Walk(n, func(d *Node) bool {
		if form := d.pipe.FormGiven(); form != nil && !form.isUnder(n) {
			d.endTie()
		}
		for _, field := range d.pipe.FieldsGiven() {
			if !field.isUnder(n) {
				field.endTie()
			}
		}

		return d.pipe.tied
	})
}

// isUnder reports whether n is top or below it.
func (n *Node) isUnder(top *Node) bool { return n == top || n.isIn(top) }
