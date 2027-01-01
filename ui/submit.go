package ui

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

// RequestSubmit submits the form n, as the DOM's requestSubmit and as its
// submit button does: every control of the form matches :user-valid or
// :user-invalid from then on; unless the form has novalidate, an invalid
// control stops the submission and takes the focus, the first in tree
// order; else the form emits Submitted (OnSubmit on the form). ui sends
// nothing anywhere: what a submission does is the program's.
func (d *Document) RequestSubmit(n *Node) {
	if n != nil && dom.TagOf(n) == dom.Form {
		d.submit(n, nil)
	}
}

// submit runs the submission of form by submitter, nil for none.
func (d *Document) submit(form, submitter *Node) {
	var first *Node
	dom.Walk(d.top(), func(c *Node) bool {
		if m := d.machine(c); m != nil && dom.FormOf(c) == form {
			if !presses(c) && !submits(c) {
				use(c, changed, 0)
			}
			if first == nil && d.fieldStates(c, m, d.groupNow)&dom.Invalid != 0 {
				first = c
			}
		}
		return !c.IsText()
	})
	if !has(form, "novalidate") && (submitter == nil || !has(submitter, "formnovalidate")) && first != nil {
		d.moveFocus(func() bool { return d.focus.Set(first, true) })
		return
	}
	d.events = append(d.events, Submitted{form})
}

// sendsForm reports whether n is a submit button of a form.
func sendsForm(n *Node) bool { return submits(n) && dom.FormOf(n) != nil }

// submitClick is a click on n: a submit button submits its form.
func (d *Document) submitClick(n *Node) {
	if sendsForm(n) && !disabledField(n) {
		d.submit(dom.FormOf(n), n)
	}
}

// implicitSubmit is Enter in the one-line field n, or on a check or a
// range of a browser's page, as HTML's implicit submission: its form's
// first submit button is clicked, unless it is disabled; a form without
// one is submitted when n is its only field that blocks implicit
// submission.
func (d *Document) implicitSubmit(n *Node) {
	form := dom.FormOf(n)
	if form == nil {
		return
	}
	var button *Node
	fields := 0
	dom.Walk(d.top(), func(c *Node) bool {
		if dom.FormOf(c) == form && d.machine(c) != nil {
			if button == nil && submits(c) {
				button = c
			}
			if blocksSubmission(c) {
				fields++
			}
		}
		return !c.IsText()
	})
	switch {
	case button != nil:
		if !disabledField(button) {
			d.fire(button, control.Clicked)
			d.submitClick(button)
		}
	case fields == 1 && blocksSubmission(n):
		d.submit(form, nil)
	}
}

// blocksImplicit are the input types of which a form with no submit
// button must have one alone for Enter to submit it.
//
//nolint:gochecknoglobals // lookup table
var blocksImplicit = map[string]bool{
	typeText: true, typeSearch: true, typeURL: true, "tel": true, typeEmail: true, typePassword: true, "date": true,
	"month": true, "week": true, "time": true, "datetime-local": true, typeNumber: true,
}

// blocksSubmission reports whether n is a field of the kinds HTML says block implicit submission:
// a form of two of them and no submit button is not submitted by Enter.
func blocksSubmission(n *Node) bool {
	return (dom.TagOf(n) == dom.Input || editsLine(n)) && blocksImplicit[inputType(n)]
}
