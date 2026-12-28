package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// A value read right after a program sets a control, nothing laid out between, follows
// the states the control has then, of the control and of the form that holds it.
func TestAValueReadFollowsAControlJustSet(t *testing.T) {
	type field struct{ kind, attribute string }
	cases := map[string]struct {
		field     field
		selector  string
		set, back func(d *ui.Document, n *ui.Node)
	}{
		"indeterminate": {
			field:    field{kind: "checkbox"},
			selector: "input:indeterminate",
			set:      func(d *ui.Document, n *ui.Node) { d.SetIndeterminate(n, true) },
			back:     func(d *ui.Document, n *ui.Node) { d.SetIndeterminate(n, false) },
		},
		"checked": {
			field:    field{kind: "checkbox"},
			selector: "input:checked",
			set:      func(d *ui.Document, n *ui.Node) { d.SetChecked(n, true) },
			back:     func(d *ui.Document, n *ui.Node) { d.SetChecked(n, false) },
		},
		"a required box checked": {
			field:    field{kind: "checkbox", attribute: "required"},
			selector: "input:valid",
			set:      func(d *ui.Document, n *ui.Node) { d.SetChecked(n, true) },
			back:     func(d *ui.Document, n *ui.Node) { d.SetChecked(n, false) },
		},
		"a required text": {
			field:    field{kind: "text", attribute: "required"},
			selector: "input:valid",
			set:      func(d *ui.Document, n *ui.Node) { d.SetValue(n, "word") },
			back:     func(d *ui.Document, n *ui.Node) { d.SetValue(n, "") },
		},
		"the form of a required text": {
			field:    field{kind: "text", attribute: "required"},
			selector: "form:valid input",
			set:      func(d *ui.Document, n *ui.Node) { d.SetValue(n, "word") },
			back:     func(d *ui.Document, n *ui.Node) { d.SetValue(n, "") },
		},
		"a placeholder": {
			field:    field{kind: "text", attribute: "placeholder"},
			selector: "input:not(:placeholder-shown)",
			set:      func(d *ui.Document, n *ui.Node) { d.SetValue(n, "word") },
			back:     func(d *ui.Document, n *ui.Node) { d.SetValue(n, "") },
		},
		"a number out of its range": {
			field:    field{kind: "number", attribute: "max"},
			selector: "input:out-of-range",
			set:      func(d *ui.Document, n *ui.Node) { d.SetValue(n, "12") },
			back:     func(d *ui.Document, n *ui.Node) { d.SetValue(n, "3") },
		},
		"disabled": {
			field:    field{kind: "text"},
			selector: "input:disabled",
			set:      func(_ *ui.Document, n *ui.Node) { n.SetAttr("disabled", "") },
			back:     func(_ *ui.Document, n *ui.Node) { n.RemoveAttr("disabled") },
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS("input { opacity: 1; }\n" + c.selector + " { opacity: 0.5; }"))
			input := html.Input()
			input.SetAttr("type", c.field.kind)
			if c.field.attribute != "" {
				input.SetAttr(c.field.attribute, "5")
			}
			d.Body().Append(html.Form(input))
			d.Layout(geom.V2(400, 300))
			read := func() string {
				value, _ := css.ComputedValue(d, input, "opacity")

				return value
			}
			assert.Equal(t, "1", read())

			for range 2 {
				c.set(d, input)
				assert.Equal(t, "0.5", read(), "set")
				c.back(d, input)
				assert.Equal(t, "1", read(), "set back")
			}
		})
	}
}

// A page that reads the style of its field as the player types in it reads the states of
// what is typed.
func TestAnInputHandlerReadsTheStateOfWhatIsTyped(t *testing.T) {
	var read []string
	var l *live
	var field *ui.Node
	field = html.Input(ui.OnInput(func() {
		value, _ := css.ComputedValue(l.doc, field, "opacity")
		read = append(read, value)
	}))
	field.SetAttr("type", "text")
	field.SetAttr("pattern", "ab")
	l = liveDocWith(t, []ui.DocumentOption{css.CSS("input { opacity: 1; } input:invalid { opacity: 0.5; }")}, field)
	l.focusField(t, field)

	l.typed("a")
	l.typed("b")
	l.typed("c")

	assert.Equal(t, []string{"0.5", "1", "0.5"}, read)
}
