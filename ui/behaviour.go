package ui

import "github.com/lantervale/ember/internal/dom"

// Behaviour is what an element does, read back with BehaviourOf: given
// by an argument such as Press, or asked for by its tag, as a button's
// (decision 0300). An element has one at most, the last given.
type Behaviour = dom.Behaviour

// Press has an element of any tag do what a button does: it takes the
// focus, in the Tab order and by a click, and a click, Enter, Space, a
// pad's South or automation's press is a Clicked. It reads a button's
// attributes: Disabled, Value, a Type of "submit" or "reset",
// popovertarget and formmethod. It gives the element no look, and without
// a type it submits no form.
func Press() Arg { return behaviour(dom.Press) }

// Check has an element of any tag do what a checkbox does: it takes the
// focus, and a click, Space, a pad's South or automation's press or set
// checks or unchecks it, an Edited and a Changed each time. It reads a
// checkbox's attributes: Checked, Disabled and required. Document.Checked
// and SetChecked read and set it, and :checked styles it: it gives the
// element no look, a switch being a check that looks like one.
func Check() Arg { return behaviour(dom.Check) }

// Range has an element of any tag do what a range input does: it takes
// the focus and holds a number, which a press or a drag along its content
// box, the arrows, Home, End, the pages or automation's set change, an
// Edited at each step and a Changed once let go. It runs as its text does:
// from the right in a right-to-left element, down a vertical one. It reads
// a range's attributes: min (0), max (100), step (1), Value and Disabled.
// Document.Value and SetValue read and set it. It gives the element no
// look: what shows the value is the program's, or the engine's own track
// and thumb where the element's appearance is auto.
func Range() Arg { return behaviour(dom.Range) }

// Labels has an element of any tag do what a label does: a click on it
// gives the focus to the control it labels and clicks it, and its text
// names that control to automation. The control is the one For names, else
// the first inside it. It takes no focus and gives the element no look.
func Labels() Arg { return behaviour(dom.Labels) }

// EditLine has an element of any tag do what a text input does: it takes
// the focus and holds a line of text, edited by the keys, the pointer, the
// clipboard and automation, an Edited at each edit, a Changed once left
// and a Submitted on Enter. What it holds is its Value, never its
// children, which are not shown. It reads a text input's attributes:
// Value, placeholder, readonly, maxlength, required, pattern, Disabled and
// a Type of "text", "search", "password", "email", "url", "tel" or
// "number", which the arrows and the wheel step between min and max.
// Document.Value and SetValue read and set it. It gives the element no
// look: a line longer than its box is cut and scrolled only where its
// style says overflow: hidden.
func EditLine() Arg { return behaviour(dom.EditLine) }

// EditText has an element of any tag do what a textarea does: EditLine on
// several lines, wrapped in its width, where Enter breaks the line and the
// submit shortcut is a Submitted. It starts with its Value, else with the
// text inside it, which the edited text then stands for. It reads a
// textarea's attributes: rows (2), cols (20), placeholder, readonly,
// minlength, maxlength, required and Disabled. Its spaces and its line
// breaks show whatever its white-space. It gives the element no look: text
// taller than its box scrolls only where its style says overflow: auto.
func EditText() Arg { return behaviour(dom.EditText) }

// Modal has an element of any tag do what a dialog does: it is closed until
// Document.ShowModal opens it over the page, which then takes neither the
// pointer nor the focus, or Show opens it beside the page. Escape, the
// pad's east button, Document.Close or a button in it with
// formmethod="dialog" closes it, a Closed each time. Its open attribute is
// set while it is open, and :modal matches it while it is modal. A closed
// one is hidden, whatever its style says. It gives an open one no look: where
// it stands is its style's to say.
func Modal() Arg { return behaviour(dom.OpensModal) }

// Choose has an element of any tag do what a select does: it takes the
// focus and offers the elements given Option inside it, in Optgroups or not, an
// Edited and a Changed each time another is chosen. It shows the chosen
// one's text, and a click, Enter, Space or a pad's South opens their list;
// with multiple, or a size above 1, they are rows of the page instead,
// chosen there. It reads a select's attributes: Placeholder, multiple,
// size, required and Disabled. Document.Selected and SetSelected, and
// Value, read and set it. It gives the element no look, not even the arrow
// of a select; the list that opens wears the element's own font, colours
// and border.
func Choose() Arg { return behaviour(dom.Choice) }

// Option has an element of any tag do what an option does: the element
// given Choose that it is in, whatever stands between them, offers it by
// its text. It reads an option's attributes: Value, Selected and Disabled.
// :checked matches it while it is chosen. It gives the element no look:
// where a choice shows rows of the page, a row is a block only where its
// style says so.
func Option() Arg { return behaviour(dom.Offered) }

// Disclose has an element of any tag do what a details does: closed, it
// shows nothing of what is inside it but the first of its children given
// Discloser, whatever their style; open, it shows everything. A press on
// that child opens and closes it, a Toggled each time. Its open attribute
// is set while it is open, and starts it open; :open matches it then. Set
// or removed later, it opens or closes it, a Toggled too. Document.Open
// and SetOpen read and set it, without events. It gives the element no look.
func Disclose() Arg { return behaviour(dom.Disclosure) }

// Discloser has an element of any tag do what a summary does: it takes the
// focus, and a click, Enter, Space, a pad's South or automation's press is
// a Clicked, which opens or closes the element given Disclose that it is
// the first such child of. It gives the element no look, not even the triangle of a
// summary.
func Discloser() Arg { return behaviour(dom.Discloser) }

// ShowProgress has an element of any tag do what a progress does: it says
// how far something is, its Value out of its max (1), to automation, and
// its label names it. Without a Value it only says that it goes on, and
// :indeterminate matches it. It takes no focus and no press. It gives the
// element no look: what shows the value is the program's, or the engine's
// own bar where the element's appearance is auto.
func ShowProgress() Arg { return behaviour(dom.ShowsProgress) }

// ShowPicture has an element of any tag do what an img does: it shows the
// picture its src names, or the one it chooses from its srcset or from the
// Sources before it in a Picture, at the picture's size unless its style
// gives it one. Its alt names it to automation and stands in for a picture
// that isn't found. What is inside it is not shown. A picture one presses is
// an element given Press with the picture in it: an Img given Press shows
// none.
func ShowPicture() Arg { return behaviour(dom.ShowsPicture) }

// BehaviourOf is what n does: the behaviour it was given last, else the one
// its tag asks for.
func BehaviourOf(n *Node) Behaviour { return dom.BehaviourOf(n) }

func behaviour(b Behaviour) Arg {
	return option(func(n *Node) { dom.SetBehaviour(n, b) })
}

// presses reports whether n does what a button does.
func presses(n *Node) bool { return dom.BehaviourOf(n) == dom.Press }

// checks reports whether n does what a checkbox does.
func checks(n *Node) bool { return dom.BehaviourOf(n) == dom.Check }

// slides reports whether n does what a range input does.
func slides(n *Node) bool { return dom.BehaviourOf(n) == dom.Range }

// labels reports whether n does what a label does.
func labels(n *Node) bool { return dom.BehaviourOf(n) == dom.Labels }

// editsLine reports whether n does what a text input does.
func editsLine(n *Node) bool { return dom.BehaviourOf(n) == dom.EditLine }

// edits reports whether n holds text the user edits, on one line or
// several.
func edits(n *Node) bool { return dom.BehaviourOf(n).EditsText() }

// opens reports whether n does what a dialog does.
func opens(n *Node) bool { return dom.BehaviourOf(n) == dom.OpensModal }

// chooses reports whether n does what a select does.
func chooses(n *Node) bool { return dom.BehaviourOf(n) == dom.Choice }

// discloses reports whether n does what a details does.
func discloses(n *Node) bool { return dom.BehaviourOf(n) == dom.Disclosure }

// toggles reports whether n does what a summary does.
func toggles(n *Node) bool { return dom.BehaviourOf(n) == dom.Discloser }

// progresses reports whether n does what a progress does.
func progresses(n *Node) bool { return dom.BehaviourOf(n) == dom.ShowsProgress }

// pictures reports whether n does what an img does.
func pictures(n *Node) bool { return dom.BehaviourOf(n) == dom.ShowsPicture }

// operated reports whether what n does is worked by the user: it takes the
// focus, a label works it, and a disabled fieldset disables it.
func operated(n *Node) bool {
	return presses(n) || checks(n) || slides(n) || edits(n) || chooses(n)
}
