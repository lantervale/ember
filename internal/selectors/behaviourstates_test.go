package selectors_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/selectors"
	"github.com/lantervale/ember/ui/selector"
)

// given is an element of tag given what it does, with attributes as names each
// followed by its value.
func given(tag dom.Tag, does dom.Behaviour, attributes ...string) *dom.Node {
	n := dom.NewElement(tag)
	dom.SetBehaviour(n, does)
	for i := 0; i < len(attributes); i += 2 {
		n.SetAttr(attributes[i], attributes[i+1])
	}

	return n
}

func is(n *dom.Node, asked selector.Selector) bool {
	return selectors.Of(asked).Matches(n)
}

func TestAnOptionCanBeDisabledAndIsNoField(t *testing.T) {
	every := selector.Any()
	option := given(dom.Div, dom.Offered)
	disabled := given(dom.Div, dom.Offered)
	dom.SetState(disabled, dom.Disabled, true)

	assert.True(t, is(option, every.Enabled()))
	assert.True(t, is(disabled, every.Disabled()))
	assert.False(t, is(disabled, every.Enabled()))
	assert.False(t, is(option, every.Optional()))
}

func TestAnElementGivenAControlsBehaviourIsAField(t *testing.T) {
	every := selector.Any()

	//nolint:exhaustive // an option is no field: it has its own test
	tests := map[dom.Behaviour]struct{ enabled, requirable, editable bool }{
		dom.NoBehaviour:   {},
		dom.Press:         {enabled: true},
		dom.Check:         {enabled: true, requirable: true},
		dom.Range:         {enabled: true},
		dom.Labels:        {},
		dom.EditLine:      {enabled: true, requirable: true, editable: true},
		dom.EditText:      {enabled: true, requirable: true, editable: true},
		dom.OpensModal:    {},
		dom.Choice:        {enabled: true, requirable: true},
		dom.Disclosure:    {},
		dom.Discloser:     {},
		dom.ShowsProgress: {},
		dom.ShowsPicture:  {},
	}

	for does, want := range tests {
		t.Run(does.String(), func(t *testing.T) {
			plain := given(dom.Div, does)
			needed := given(dom.Div, does, "required", "")
			disabled := given(dom.Div, does)
			dom.SetState(disabled, dom.Disabled, true)

			assert.Equal(t, want.enabled, is(plain, every.Enabled()), "enabled")
			assert.Equal(t, want.enabled, is(plain, every.Optional()), "optional")
			assert.False(t, is(plain, every.Required()), "required without the attribute")
			assert.Equal(t, want.requirable, is(needed, every.Required()), "required")
			assert.Equal(t, want.enabled && !want.requirable, is(needed, every.Optional()), "never required")
			assert.Equal(t, want.editable, is(plain, every.ReadWrite()), "read-write")
			assert.Equal(t, !want.editable, is(plain, every.ReadOnly()), "read-only")
			assert.False(t, is(disabled, every.Enabled()), "disabled")
			assert.False(t, is(disabled, every.ReadWrite()), "disabled and edited")
		})
	}
}

func TestABehaviourGivenReplacesTheTags(t *testing.T) {
	every := selector.Any()
	checking := given(dom.Button, dom.Check, "required", "")
	labelling := given(dom.Button, dom.Labels)
	pressing := given(dom.Input, dom.Press, "required", "")
	editing := given(dom.Input, dom.EditLine, "type", "checkbox")

	assert.True(t, is(checking, every.Required()), "a button that checks")
	assert.False(t, is(labelling, every.Enabled()), "a button that labels")
	assert.False(t, is(pressing, every.Required()), "an input that presses")
	assert.False(t, is(pressing, every.ReadWrite()), "an input that presses")
	assert.True(t, is(editing, every.ReadWrite()), "an input that edits, whatever its type")
}

func TestATagWithoutABehaviourIsStillAsked(t *testing.T) {
	every := selector.Any()

	tests := map[string]struct{ requirable, editable bool }{
		"radio":          {requirable: true},
		"file":           {requirable: true},
		"date":           {requirable: true, editable: true},
		"month":          {requirable: true, editable: true},
		"week":           {requirable: true, editable: true},
		"time":           {requirable: true, editable: true},
		"datetime-local": {requirable: true, editable: true},
		"color":          {},
		"hidden":         {},
		"IMAGE":          {},
	}

	for kind, want := range tests {
		t.Run(kind, func(t *testing.T) {
			input := given(dom.Input, dom.NoBehaviour, "type", kind, "required", "")

			assert.True(t, is(input, every.Enabled()), "enabled")
			assert.Equal(t, want.requirable, is(input, every.Required()), "required")
			assert.Equal(t, !want.requirable, is(input, every.Optional()), "optional")
			assert.Equal(t, want.editable, is(input, every.ReadWrite()), "read-write")
		})
	}

	for _, tag := range []dom.Tag{dom.Option, dom.Optgroup, dom.Fieldset} {
		n := dom.NewElement(tag)
		assert.True(t, is(n, every.Enabled()), "%s is enabled", n.TagName())
		assert.False(t, is(n, every.Optional()), "%s is no field", n.TagName())
	}
}

func TestReadonlyAndContenteditableSayWhatIsEdited(t *testing.T) {
	every := selector.Any()
	fixed := given(dom.Div, dom.EditLine, "readonly", "")
	check := given(dom.Div, dom.Check)
	box := dom.NewElement(dom.Input)
	box.SetAttr("type", "checkbox")
	page := given(dom.Div, dom.NoBehaviour, "contenteditable", "")
	page.Append(fixed, check, box)

	assert.True(t, is(fixed, every.ReadOnly()), "readonly wins")
	assert.True(t, is(check, every.ReadWrite()), "it is in text one edits")
	assert.True(t, is(box, every.ReadOnly()), "an input never is by what is round it")
}

func TestProgressWithoutAValueIsIndeterminate(t *testing.T) {
	indeterminate := selector.Any().Indeterminate()

	assert.True(t, is(given(dom.Div, dom.ShowsProgress), indeterminate))
	assert.False(t, is(given(dom.Div, dom.ShowsProgress, "value", "0.5"), indeterminate))
	assert.True(t, is(dom.NewElement(dom.Progress), indeterminate))
	assert.False(t, is(given(dom.Progress, dom.Press), indeterminate))
}

func TestAChoiceOfSeveralRowsIsAListBox(t *testing.T) {
	listBox := selector.Any().ListBox()

	assert.True(t, is(given(dom.Div, dom.Choice, "multiple", ""), listBox))
	assert.True(t, is(given(dom.Div, dom.Choice, "size", "2"), listBox))
	assert.False(t, is(given(dom.Div, dom.Choice, "size", "1"), listBox), "one row opens a list")
	assert.False(t, is(given(dom.Div, dom.Choice), listBox))

	selecting := dom.NewElement(dom.Select)
	selecting.SetAttr("multiple", "")
	pressing := given(dom.Select, dom.Press, "multiple", "")

	assert.True(t, is(selecting, listBox))
	assert.False(t, is(pressing, listBox), "a select that presses")
}

func TestTextTypedInAnElementGivesItsDirection(t *testing.T) {
	rightToLeft := selector.Any().Dir(selector.RTL)
	typed := func(tag dom.Tag, does dom.Behaviour, attributes ...string) *dom.Node {
		n := given(tag, does, append(attributes, "dir", "auto")...)
		dom.SetShadow(n, "שלום", false)

		return n
	}

	assert.True(t, is(typed(dom.Div, dom.EditLine), rightToLeft))
	assert.True(t, is(typed(dom.Div, dom.EditText), rightToLeft))
	assert.False(t, is(typed(dom.Div, dom.EditLine, "type", "number"), rightToLeft), "a number has none")
	assert.True(t, is(typed(dom.Input, dom.NoBehaviour, "type", "submit"), rightToLeft), "a button's label")

	inside := given(dom.Div, dom.NoBehaviour, "dir", "auto")
	inside.Append(typed(dom.Div, dom.EditLine), dom.NewText("hello"))
	assert.False(t, is(inside, rightToLeft), "what is typed is not the text of what is round it")

	hebrew := given(dom.Div, dom.NoBehaviour, "dir", "rtl")
	phone := given(dom.Div, dom.EditLine, "type", "tel")
	name := given(dom.Div, dom.EditLine)
	hebrew.Append(phone, name)
	assert.False(t, is(phone, rightToLeft), "a telephone number is written left to right")
	assert.True(t, is(name, rightToLeft))
}
