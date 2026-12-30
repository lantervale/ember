package ui

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

// retype gives the input n, whose type changed, the control of its type now, which it answers.
// One that comes ticked among radios unticks the others.
func (d *Document) retype(n *Node, was any) any {
	now := d.retyped(n, was)
	dom.Data(n).SetControl(now)
	if radio, ok := now.(*control.Radio); ok && radio.Checked {
		d.SetChecked(n, true)
	}

	return now
}

// retyped is the control of the input n, whose type changed since was was made. A line of text
// stays one, with its text, caret, selection and undo: a password that is shown is still the
// field it was. Another is made anew from n's attributes, and takes over what both kinds hold:
// a tick, or a value, as HTML has it.
func (d *Document) retyped(n *Node, was any) any {
	now := newMachine(n)
	line, wasLine := was.(*control.Text)
	asked, isLine := now.(*control.Text)
	if wasLine && isLine {
		return d.retypedLine(n, line, asked)
	}

	d.leaveKind(n, was)
	switch now := now.(type) {
	case *control.Checkbox:
		now.Checked = ticked(was, now.Checked)
	case *control.Radio:
		now.Checked = ticked(was, now.Checked)
	case *control.Range:
		if v, reads := numberLeftIn(was); reads {
			now.SetValue(v)
		}
	case *control.Number:
		now.SetValue("")
		if _, reads := numberLeftIn(was); reads {
			now.SetValue(valueLeftIn(was))
		}
	case *control.Text:
		if editsValue(was) {
			now.SetValue(d.heldValue(n, valueLeftIn(was)))
		}
	}

	return now
}

// retypedLine is the line of text was, of the field n, as the kind of line that asked is. A search
// is a control of its own, which takes over the editor.
func (d *Document) retypedLine(n *Node, was, asked *control.Text) *control.Text {
	was.Editor.Password = asked.Editor.Password
	now := was
	if was.Search() != asked.Search() {
		d.dropComposed(was)
		now = asked
		now.Editor = was.Editor
		now.Focus()
	}
	d.holdRead(n, now)

	return now
}

// leaveKind ends what n shows and does as the kind of control was is.
func (d *Document) leaveKind(n *Node, was any) {
	if t := textOf(was); t != nil {
		d.dropComposed(t)
	}
	if d.typing == n {
		d.typing = nil
	}
	dom.SetState(n, dom.Checked, false)
	dom.Data(n).SetShadow(nil)
}

// ticked reports whether m is, or answers what the markup says where m is nothing to tick.
func ticked(m any, marked bool) bool {
	switch m := m.(type) {
	case *control.Checkbox:
		return m.Checked
	case *control.Radio:
		return m.Checked
	}

	return marked
}

// editsValue reports whether the reader changes the value of m itself, not whether it is ticked.
func editsValue(m any) bool {
	_, slides := m.(*control.Range)

	return slides || textOf(m) != nil
}

// valueLeftIn is the value that the reader left in m, "" for a control that holds none.
func valueLeftIn(m any) string {
	if slider, ok := m.(*control.Range); ok {
		return strconv.FormatFloat(slider.Value, 'g', -1, 64)
	}
	if t := textOf(m); t != nil {
		return t.Value()
	}

	return ""
}

// numberLeftIn is the number that the reader left in m, false where HTML reads none.
func numberLeftIn(m any) (float64, bool) {
	left := valueLeftIn(m)
	if !validFloat(left) {
		return 0, false
	}
	v, err := strconv.ParseFloat(left, 64)

	return v, err == nil
}

func holdsColour(n *Node) bool {
	if dom.TagOf(n) != dom.Input {
		return false
	}
	kind, _ := n.Attr("type")

	return strings.EqualFold(kind, "color")
}

var writtenColour = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// colourIn is the colour that text says, as #rrggbb, black where it says none by itself. A program
// that links css reads every colour it knows, another #rrggbb alone.
func colourIn(text string) string {
	if hex := strings.TrimSpace(text); writtenColour.MatchString(hex) {
		return strings.ToLower(hex)
	}

	said, reads := cascade.StyleReaderPlug.FieldColour(text)
	if !reads {
		return "#000000"
	}

	return fmt.Sprintf("#%02x%02x%02x", byteOf(said.R), byteOf(said.G), byteOf(said.B))
}

// byteOf is a channel from 0 to 1 in 256 steps.
func byteOf(channel float64) int { return int(math.Round(channel * 255)) }
