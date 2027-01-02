package ui

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/layout"
)

// machine is n's control, made from its attributes the first time it is
// needed and kept on the node; nil for an element without behaviour.
func (d *Document) machine(n *Node) any {
	if n == nil || n.IsText() {
		return nil
	}
	data := dom.Data(n)
	if m := data.Control(); m != nil {
		if data.TakeRetyped() {
			m = d.retype(n, m)
		}
		if choice, ok := m.(*control.Select); ok {
			d.followOffer(n, choice)
		}

		return m
	}

	m := newMachine(n)
	if choice, ok := m.(*control.Select); ok {
		d.followOffer(n, choice)
	}
	if t := textOf(m); t != nil && d.browserPage() {
		d.holdRead(n, t)
		t.Editor.Place(0, false) // a browser's caret starts before the text the page gives
	}
	data.SetControl(m)

	return m
}

func has(n *Node, name string) bool { _, ok := n.Attr(name); return ok }

func number(n *Node, name string, or float64) float64 {
	if s, ok := n.Attr(name); ok {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			return v
		}
	}
	return or
}

func newMachine(n *Node) any {
	value, _ := n.Attr("value")
	disabled := has(n, "disabled")
	switch dom.BehaviourOf(n) {
	case dom.Press:
		return &control.Button{Disabled: disabled}
	case dom.Check:
		return &control.Checkbox{Checked: has(n, "checked"), Disabled: disabled}
	case dom.Range:
		return newRange(n, disabled)
	case dom.EditLine:
		return newEditLine(n, value)
	case dom.EditText:
		return newEditText(n)
	case dom.Choice:
		return newChoice(n, disabled)
	case dom.Disclosure:
		return &control.Details{Open: has(n, "open")}
	case dom.OpensModal:
		return &control.Dialog{Open: has(n, "open")}
	case dom.Labels, dom.Offered, dom.Discloser, dom.ShowsProgress, dom.ShowsPicture:
		return nil
	case dom.NoBehaviour:
		// its tag may still have a control
	}
	switch dom.TagOf(n) { //nolint:exhaustive // the others have no control of their own
	case dom.Iframe:
		return &control.Canvas{Draw: frameDraw(n), Live: true}
	case dom.Canvas:
		if m, ok := dom.Data(n).Canvas().(*control.Canvas); ok {
			return m
		}
		return &control.Canvas{}
	case dom.Input:
		if inputType(n) == typeRadio {
			return &control.Radio{Checked: has(n, "checked"), Disabled: disabled}
		}

		return newEditLine(n, value)
	}
	return nil
}

// newEditLine is the line of text n's attributes set, of the kind its type
// says, holding value.
func newEditLine(n *Node, value string) any {
	if inputType(n) == typeNumber {
		return newNumber(n, value)
	}

	var t *control.Text
	switch inputType(n) {
	case typeSearch:
		t = control.NewSearch(value)
	case typePassword:
		t = control.NewPassword(value)
	default:
		t = control.NewText(value)
	}
	t.SetReadOnly(has(n, "readonly"))

	return t
}

// newEditText is the text of several lines n starts with: its value's, but
// a textarea's, which has none in HTML, else the text inside it.
func newEditText(n *Node) *control.Text {
	start, given := n.Attr("value")
	if !given || dom.TagOf(n) == dom.Textarea {
		start = n.Text()
	}

	t := control.NewTextArea(start)
	t.SetReadOnly(has(n, "readonly"))

	return t
}

// newNumber is the number entry n's attributes set, holding value.
func newNumber(n *Node, value string) *control.Number {
	num := control.NewNumber(value)
	num.Min = number(n, "min", math.NaN())
	num.Max = number(n, "max", math.NaN())
	num.Step = stepOf(n)
	num.SetReadOnly(has(n, "readonly"))

	return num
}

// anyStep reports whether n holds any value between its bounds: a step of "any".
func anyStep(n *Node) bool {
	step, _ := n.Attr("step")

	return strings.EqualFold(step, "any")
}

// stepOf is the step n's attributes set, 0 for any value: 1 where they say none above zero, as in
// HTML.
func stepOf(n *Node) float64 {
	if anyStep(n) {
		return 0
	}
	if step := number(n, "step", 1); step > 0 {
		return step
	}

	return 1
}

// newRange is the range n's attributes set, in its middle without a value.
func newRange(n *Node, disabled bool) *control.Range {
	r := &control.Range{
		Min:      number(n, "min", 0),
		Max:      number(n, "max", 100),
		Step:     stepOf(n),
		Disabled: disabled,
	}
	r.Max = max(r.Max, r.Min)

	middle := r.Min + (r.Max-r.Min)/2
	r.SetValue(number(n, "value", middle))

	return r
}

// newChoice is the machine of n's options: a list that opens, or a listbox.
func newChoice(n *Node, disabled bool) *control.Select {
	offered := offerOf(n)
	selected := offered.markedOf(true)

	s := control.NewSelect(offered.options...)
	s.Groups = offered.groups
	s.Disabled = disabled

	switch {
	case dom.ListBox(n):
		s.SetListBox(true, has(n, "multiple"), dom.ListBoxRows(n))
		s.SetPicked(selected...)
	case len(selected) > 0:
		last := selected[len(selected)-1]
		s.Selected = last
		s.Highlight = last
	case has(n, "placeholder"):
		s.Selected = -1
		s.Highlight = -1
	}

	return s
}

// offerOf is what the select n offers: its options, those that its selected attributes mark
// among them, and its optgroups, each label before its options, which a disabled one disables.
func offerOf(n *Node) *offer {
	offered := &offer{at: dom.Revision()}
	add := func(o *Node, group int, off bool) {
		v, valued := o.Attr("value")
		offered.options = append(offered.options, control.Option{
			Label:    o.Text(),
			Value:    v,
			Valued:   valued,
			Disabled: off || has(o, "disabled"),
			Group:    group,
		})
		offered.nodes = append(offered.nodes, o)
		offered.marked = append(offered.marked, has(o, "selected"))
	}
	dom.WalkOptions(n, func(o, group *Node) {
		if o == nil {
			label, _ := group.Attr("label")
			opened := control.Group{
				Label:    label,
				Disabled: has(group, "disabled"),
				At:       len(offered.options),
			}
			offered.groups = append(offered.groups, opened)
			return
		}
		if group == nil {
			add(o, 0, false)
			return
		}
		add(o, len(offered.groups), has(group, "disabled"))
	})

	return offered
}

// buttonLabel is what an input that is a button shows: its value, else
// what Chrome says of a submit or a reset. An image button shows it only
// where its picture does not.
func buttonLabel(n *Node) string {
	if dom.ImageButton(n) {
		said, _ := dom.Alternative(n)
		return said
	}

	if v, ok := n.Attr("value"); ok {
		return v
	}
	switch t, _ := n.Attr("type"); t {
	case typeSubmit:
		return "Submit"
	case typeReset:
		return "Reset"
	}
	return ""
}

// textOf is a text field's editing machine, a number's included.
func textOf(m any) *control.Text {
	switch m := m.(type) {
	case *control.Text:
		return m
	case *control.Number:
		return &m.Text
	}
	return nil
}

// sync shows n's machine in its state, attributes and shadow text.
func (d *Document) sync(n *Node, m any) {
	d.restated = true
	disabled := disabledField(n)
	dom.SetState(n, dom.Disabled, disabled)
	switch m := m.(type) {
	case *control.Button:
		m.Disabled = disabled
		if dom.TagOf(n) == dom.Input {
			dom.SetShadow(n, buttonLabel(n), false)
		}
	case *control.Range:
		m.Disabled = disabled
	}
	switch m := m.(type) {
	case *control.Checkbox:
		m.Disabled = disabled
		dom.SetState(n, dom.Checked, m.Checked && !m.Indeterminate)
	case *control.Radio:
		m.Disabled = disabled
		radioState(n, m.Checked)
	case *control.Dialog:
		dom.SetState(n, dom.Open, m.Open)
		dom.SetState(n, dom.Modal, m.Open && m.Modal)
		d.markOpen(n, m.Open)
	case *control.Details:
		dom.SetState(n, dom.Open, m.Open)
		d.markOpen(n, m.Open)
	case *control.Select:
		m.Disabled = disabled
		d.followOffer(n, m)
		dom.SetState(n, dom.Open, m.Open)
		d.showOptions(n, m)
		if m.ListBox {
			break
		}
		if m.Selected >= 0 && m.Selected < len(m.Options) {
			dom.SetShadow(n, m.Options[m.Selected].Label, false)
		} else {
			p, _ := n.Attr("placeholder")
			dom.SetShadow(n, p, true)
		}
	}
	if t := textOf(m); t != nil {
		t.SetReadOnly(has(n, "readonly"))
		if _, num := m.(*control.Number); !num {
			t.SetMaxLength(max(int(number(n, "maxlength", 0)), 0))
		}
		if t.Blank() {
			p, _ := n.Attr("placeholder")
			dom.SetShadow(n, p, true)
		} else {
			shown, _ := d.shownText(n, t)
			dom.SetShadow(n, shown, false)
		}
	}
}

// Value is a control's value now: a text field's or textarea's text, the
// selected option's value, a range's number, "on" for a checked checkbox,
// a button's value attribute. An element that holds one such control, as
// a kit.Field, has its value.
func (d *Document) Value(n *Node) string {
	n = d.controlOf(n, d.holdsValue)
	switch m := d.machine(n).(type) {
	case *control.Button:
		v, _ := n.Attr("value")
		return v
	case *control.Checkbox:
		if m.Checked {
			return "on"
		}
		return ""
	case *control.Radio:
		if !m.Checked {
			return ""
		}
		if v, ok := n.Attr("value"); ok {
			return v
		}
		return "on"
	case *control.Select:
		return m.Value()
	case *control.Range:
		return strconv.FormatFloat(m.Value, 'g', -1, 64)
	}
	if t := textOf(d.machine(n)); t != nil {
		if holdsColour(n) {
			return colourIn(t.Value())
		}

		return t.Value()
	}
	return ""
}

// SetValue sets a control's value, as the game does, without events. A
// focused text field keeps what the player is typing, until it changes or
// is submitted: then it takes the game's answer, as a chat clearing its
// field on Enter. A callback of the field's own events (OnKey, OnInput…)
// sets it at once, its caret at the end, as a console walking its history
// on Up (decision 0142). In a page for browsers (BrowserSheets,
// ScrollingViewport) it counts at once whoever types, as a script's
// field.value does, and a field of a number or a date is empty where v writes
// none.
func (d *Document) SetValue(n *Node, v string) {
	n = d.controlOf(n, d.holdsValue)
	switch m := d.machine(n).(type) {
	case *control.Select:
		var found []int
		for i, o := range m.Options {
			if o.Value == v || o.Value == "" && !o.Valued && o.Label == v {
				m.Selected, m.Highlight = i, i
				found = append(found, i)
			}
		}
		if m.ListBox {
			// as the DOM's value: the first option of that value alone, none for no such
			m.SetPicked(found[:min(len(found), 1)]...)
		}
	case *control.Range:
		if f, err := strconv.ParseFloat(v, 64); err == nil && m.SetValue(f) != 0 {
			d.replay.repaint = true
			d.why("set repaint by %s", caller())
		}
	case *control.Checkbox:
		m.Checked = v != ""
	default:
		if t := textOf(m); t != nil {
			d.setText(n, t, d.heldValue(n, v))
		}
	}
	d.sync(n, d.machine(n))
}

// setText sets the text t of the field n, but for one that a game's player is typing.
func (d *Document) setText(n *Node, t *control.Text, v string) {
	typed := d.focused() == n && d.typing == n
	switch {
	case typed && d.browserPage():
		d.rewrite(n, t, v)
		return
	case typed && d.answering != n:
		return
	case typed:
		d.typing = nil
	}

	d.dropComposed(t)
	t.SetValue(v)
	use(n, set, edited)
}

// rewrite sets the text of a field that is typed in, which goes on: where it changes, the caret goes
// to its end, and what an input method composes ends. It is not committed by that, so the field has
// changed as it is left where its text is another than when it was entered.
func (d *Document) rewrite(n *Node, t *control.Text, v string) {
	if t.Value() != v {
		d.dropComposed(t)
		t.Editor.SetText(v)
		t.Editor.Place(len(t.Editor.Runes()), false)
	}
	use(n, set, edited)
}

// SelectionRange is where a text field's selection begins and ends, in
// characters of its value, as the DOM's selectionStart and selectionEnd:
// both the caret's place when nothing is selected, and 0 for what is no
// text field.
func (d *Document) SelectionRange(n *Node) (int, int) {
	if t := textOf(d.machine(n)); t != nil {
		return t.Editor.Selection()
	}
	return 0, 0
}

// SetSelectionRange selects a text field's characters from from up to to,
// kept inside its value, as the DOM's setSelectionRange; the caret stands
// at to. It moves no focus and emits no event.
func (d *Document) SetSelectionRange(n *Node, from, to int) {
	if t := textOf(d.machine(n)); t != nil {
		d.keepComposed(n, t)
		t.Editor.Select(from, to)
	}
}

// Checked reports whether a checkbox or a radio is checked, or the one
// that n holds, as a kit.Switch does.
func (d *Document) Checked(n *Node) bool {
	n = d.controlOf(n, d.checks)
	if isMenuItem(n) {
		v, _ := n.Attr("aria-checked")
		return v == attrTrue
	}
	if d.isRadio(n) {
		return d.radioChecked(n)
	}
	c, ok := d.machine(n).(*control.Checkbox)
	return ok && c.Checked
}

// SetChecked checks or unchecks a checkbox, or a radio (checking one
// unchecks the rest of its group), without events: n, or the one it
// holds.
func (d *Document) SetChecked(n *Node, on bool) {
	n = d.controlOf(n, d.checks)
	if roleOf(n) == roleMenuItemRadio && on {
		for _, o := range menuGroup(n) {
			o.SetAttr("aria-checked", strconv.FormatBool(o == n))
		}
		return
	}
	if isMenuItem(n) {
		n.SetAttr("aria-checked", strconv.FormatBool(on))
		return
	}
	if d.isRadio(n) {
		if on {
			for _, o := range d.radioGroup(n) {
				d.setRadio(o, o == n)
			}
		} else {
			d.setRadio(n, false)
		}
		return
	}
	if c, ok := d.machine(n).(*control.Checkbox); ok {
		c.Checked, c.Indeterminate = on, false
		d.sync(n, c)
	}
}

// Selected is a select's chosen option, a tablist's selected tab, a
// grid's selected row or a listbox's selected option, -1 for none: n's,
// or those of the one it holds, as a kit.Table its grid.
func (d *Document) Selected(n *Node) int {
	n = d.controlOf(n, d.selectsOne)
	if s, ok := d.machine(n).(*control.Select); ok {
		return s.Selected
	}
	if roleOf(n) == roleTablist {
		return tabIndexOf(n)
	}
	if isGrid(n) {
		return selectedRow(n)
	}
	if isListbox(n) {
		return selectedOption(n)
	}
	return -1
}

// SetSelected chooses a select's option i, -1 for none, or selects a
// tablist's tab i, a grid's row i (-1 for none) or a listbox's option
// i, without events: n's, or those of the one it holds, as a kit.Table.
func (d *Document) SetSelected(n *Node, i int) {
	n = d.controlOf(n, d.selectsOne)
	if s, ok := d.machine(n).(*control.Select); ok {
		s.SetPicked(i)
		d.sync(n, s)
		return
	}
	if tabs := tabsOf(n); roleOf(n) == roleTablist && i >= 0 && i < len(tabs) {
		d.selectTab(tabs[i])
	}
	if rows := gridRows(n); isGrid(n) && i < len(rows) {
		if i < 0 {
			for _, r := range rows {
				r.SetAttr("aria-selected", "false")
			}
		} else {
			selectRow(n, rows[i])
			d.revealing = rows[i]
		}
	}
	if opts := listOptions(n); isListbox(n) && i >= 0 && i < len(opts) {
		selectOption(n, opts[i])
	}
}

// SelectedOptions are a select's options selected, in order, as the
// DOM's selectedOptions: a listbox's every one (multiple or a size above
// 1), else the chosen one; nil for none or for what is no select.
func (d *Document) SelectedOptions(n *Node) []int {
	s, ok := d.machine(n).(*control.Select)
	if !ok {
		return nil
	}
	var out []int
	for i := range s.Options {
		if s.Picked(i) {
			out = append(out, i)
		}
	}
	return out
}

// SetSelectedOptions selects a select's options is alone, without
// events: all of them in a select with multiple, else the last.
func (d *Document) SetSelectedOptions(n *Node, is ...int) {
	if s, ok := d.machine(n).(*control.Select); ok {
		s.SetPicked(is...)
		d.sync(n, s)
	}
}

// Values are what a form submits for the select n, as the DOM's
// FormData holds them: the value of each option selected and enabled, in
// order; none for a disabled select.
func (d *Document) Values(n *Node) []string {
	s, ok := d.machine(n).(*control.Select)
	if !ok || disabledField(n) {
		return nil
	}
	var out []string
	for _, i := range d.SelectedOptions(n) {
		if !s.Options[i].Disabled {
			out = append(out, s.Options[i].FormValue())
		}
	}
	return out
}

// showOptions gives a select's options their labels as the player reads
// them, which its list shows and typing matches, and a listbox's
// optgroups their label rows.
func (d *Document) showOptions(n *Node, m *control.Select) {
	option, group := 0, 0
	dom.WalkOptions(n, func(c, g *Node) {
		if c == nil {
			d.showGroup(g, m, group)
			group++
			return
		}
		if option >= len(m.Options) {
			return
		}

		m.Options[option].Shown = ""
		if d.translator != nil {
			m.Options[option].Shown = say(c, d.shown)
		}
		groupOff := g != nil && has(g, "disabled")
		dom.SetState(c, dom.Checked, m.Picked(option))
		dom.SetState(c, dom.Default, has(c, "selected"))
		dom.SetState(c, dom.Disabled, has(c, "disabled") || groupOff)
		option++
	})
}

// showGroup gives the select's optgroup g, its i-th, the label it shows and its
// disabled state, and a listbox's its label row.
func (d *Document) showGroup(g *Node, m *control.Select, i int) {
	if i >= len(m.Groups) {
		return
	}
	label, _ := g.Attr("label")
	m.Groups[i].Shown = ""
	if d.translator != nil {
		m.Groups[i].Shown = layout.TranslatedAt(g, label, d.tr())
	}
	dom.SetState(g, dom.Disabled, has(g, "disabled"))
	if m.ListBox {
		dom.SetShadow(g, label, false)
	}
}
