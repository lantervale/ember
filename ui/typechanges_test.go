package ui_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// inputOf is an input of a type, large enough to be clicked in.
func inputOf(kind string, args ...ui.Arg) *ui.Node {
	args = append(args, css.Style("width: 120px; height: 30px"))
	field := html.Input(args...)
	field.SetAttr("type", kind)

	return field
}

func TestAFieldMadeATextFieldIsTypedIn(t *testing.T) {
	for _, was := range []string{"checkbox", "radio", "button", "submit"} {
		t.Run(was, func(t *testing.T) {
			field := inputOf(was)
			l := liveDoc(t, field)

			field.SetAttr("type", "text")
			l.frames(1)
			l.clickAt(field)
			l.typed("cats")

			assert.Equal(t, "cats", l.doc.Value(field))
			assert.False(t, dom.StateOf(field).Has(dom.Checked))
		})
	}
}

// TestATextFieldMadeASearchIsTypedInWhereItWas has the reader type on over what was selected, as in
// Chrome 158.
func TestATextFieldMadeASearchIsTypedInWhereItWas(t *testing.T) {
	for _, c := range []struct{ was, now string }{
		{"text", "search"}, {"search", "text"}, {"tel", "search"}, {"search", "password"},
	} {
		t.Run(c.was+" to "+c.now, func(t *testing.T) {
			field := inputOf(c.was)
			l := liveDoc(t, field)
			l.clickAt(field)
			l.typed("cats")
			l.doc.SetSelectionRange(field, 1, 3)

			field.SetAttr("type", c.now)
			l.frames(1)

			from, to := l.doc.SelectionRange(field)
			assert.Equal(t, []int{1, 3}, []int{from, to})
			l.typed("ub")
			assert.Equal(t, "cubs", l.doc.Value(field))
		})
	}
}

func TestATextFieldMadeACheckboxIsTicked(t *testing.T) {
	for _, kind := range []string{"checkbox", "radio"} {
		t.Run(kind, func(t *testing.T) {
			field := inputOf("text")
			l := liveDoc(t, field)
			l.clickAt(field)
			l.typed("cats")

			field.SetAttr("type", kind)
			l.frames(1)
			l.clickAt(field)

			assert.True(t, l.doc.Checked(field))
			assert.True(t, dom.StateOf(field).Has(dom.Checked))
		})
	}
}

func TestACheckboxMadeARadioStaysTicked(t *testing.T) {
	field := inputOf("checkbox")
	l := liveDoc(t, field)
	l.doc.SetChecked(field, true)

	field.SetAttr("type", "radio")

	assert.True(t, l.doc.Checked(field))
}

func TestAPasswordShownAndHiddenKeepsWhatIsInIt(t *testing.T) {
	field := inputOf("password")
	l := liveDoc(t, field)
	l.clickAt(field)
	l.typed("cats")
	l.doc.SetSelectionRange(field, 1, 3)

	for _, kind := range []string{"text", "password"} {
		field.SetAttr("type", kind)
		l.frames(1)

		from, to := l.doc.SelectionRange(field)
		assert.Equal(t, []any{"cats", 1, 3}, []any{l.doc.Value(field), from, to}, kind)
		assert.Equal(t, kind == "text", dom.Data(field).Shadow().Text() == "cats", kind)
	}

	l.typed("o")
	assert.Equal(t, "cos", l.doc.Value(field))
	command := input.KeyLeftControl
	if runtime.GOOS == "darwin" {
		command = input.KeyLeftSuper
	}
	l.held(command, input.KeyZ)
	assert.Equal(t, "cats", l.doc.Value(field))
}

// As HTML has it, a value kept as the reader left it goes over to a type that keeps one too.
func TestWhatWasTypedGoesOverToAnotherKindOfValue(t *testing.T) {
	for _, c := range []struct{ was, typed, kind, want string }{
		{"text", "42", "number", "42"},
		{"text", "42", "range", "42"},
		{"text", "cats", "number", ""},
		{"text", "cats", "range", "50"},
		{"text", " 42 ", "number", ""},
		{"text", " 42 ", "range", "50"},
		{"text", "+5", "number", ""},
		{"text", "1_0", "range", "50"},
		{"text", "NaN", "range", "50"},
		{"text", "inf", "range", "50"},
		{"text", "1e2", "number", "1e2"},
		{"text", " #FF0000 ", "color", "#ff0000"},
		{"number", "42", "text", "42"},
		{"range", "42", "text", "42"},
		{"text", "cats", "search", "cats"},
		{"text", "cats", "color", "#000000"},
	} {
		t.Run(c.typed+", "+c.was+" to "+c.kind, func(t *testing.T) {
			field := inputOf(c.was)
			l := liveDoc(t, field)
			l.doc.SetValue(field, c.typed)

			field.SetAttr("type", c.kind)

			assert.Equal(t, c.want, l.doc.Value(field))
		})
	}
}

func TestAFocusedFieldMadeACheckboxTakesItsKeys(t *testing.T) {
	field := inputOf("text")
	l := liveDoc(t, field)
	l.clickAt(field)
	l.typed("cats")

	field.SetAttr("type", "checkbox")
	l.frames(1)
	l.key(input.KeySpace)

	assert.True(t, l.doc.Checked(field))
	assert.Nil(t, dom.Data(field).Shadow(), "nothing of its text is drawn")
}

func TestAFieldWithoutItsTypeIsATextField(t *testing.T) {
	field := inputOf("checkbox")
	l := liveDoc(t, field)

	field.RemoveAttr("type")
	l.frames(1)
	l.clickAt(field)
	l.typed("cats")

	assert.Equal(t, "cats", l.doc.Value(field))
}

// A colour field always holds a colour, black where its text is none, as in HTML.
func TestAColourFieldHoldsAColour(t *testing.T) {
	for given, want := range map[string]string{
		"":        "#000000",
		"red":     "#ff0000",
		"#ff0":    "#ffff00",
		"cats":    "#000000",
		"#FF8800": "#ff8800",
	} {
		field := inputOf("color", ui.Value(given))
		l := liveDoc(t, field)

		assert.Equal(t, want, l.doc.Value(field), given)
	}
}

func TestACheckboxThatComesTickedAmongRadiosUnticksTheOther(t *testing.T) {
	ticked := func(kind string) *ui.Node { return inputOf(kind, ui.Attr("name", "g"), ui.Attr("checked", "")) }
	first, second := ticked("radio"), ticked("checkbox")
	l := liveDoc(t, first, second)

	second.SetAttr("type", "radio")
	l.frames(1)

	assert.False(t, l.doc.Checked(first))
	assert.False(t, dom.StateOf(first).Has(dom.Checked))
	assert.True(t, l.doc.Checked(second))
	assert.True(t, dom.StateOf(second).Has(dom.Checked))
}
