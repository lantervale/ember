package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// matched reports whether the rule of statesSheet that sets property matches n
// once a frame has run.
func matched(l *live, n *ui.Node, property string) bool {
	l.frames(1)
	value, _ := css.ComputedValue(l.doc, n, property)

	return value == "7px"
}

const statesSheet = `
#it:enabled {
	padding-top: 7px;
}

#it:required {
	padding-right: 7px;
}

#it:optional {
	padding-bottom: 7px;
}

#it:read-write {
	padding-left: 7px;
}

#it:indeterminate {
	margin-top: 7px;
}

#it:dir(rtl) {
	margin-left: 7px;
}
`

func TestALineToEditFollowsItsStatesAsAnInput(t *testing.T) {
	builds := map[string]func(args ...ui.Arg) *ui.Node{
		"input":   html.Input,
		"neutral": func(args ...ui.Arg) *ui.Node { return ui.Element("x-line", append(args, ui.EditLine())...) },
	}

	for name, build := range builds {
		t.Run(name, func(t *testing.T) {
			n := build(ui.ID("it"), ui.Attr("dir", "auto"))
			l := liveDocWith(t, []ui.DocumentOption{css.CSS(statesSheet)}, html.Fieldset(n))

			assert.True(t, matched(l, n, "padding-top"), "enabled")
			assert.True(t, matched(l, n, "padding-bottom"), "optional")
			assert.True(t, matched(l, n, "padding-left"), "read-write")
			assert.False(t, matched(l, n, "margin-left"), "right to left while empty")

			l.doc.SetValue(n, "שלום")
			assert.True(t, matched(l, n, "margin-left"), "right to left once it holds Hebrew")

			n.SetAttr("required", "")
			assert.True(t, matched(l, n, "padding-right"), "required")
			assert.False(t, matched(l, n, "padding-bottom"), "optional though required")

			n.SetAttr("readonly", "")
			assert.False(t, matched(l, n, "padding-left"), "read-write though readonly")

			n.Parent().SetAttr("disabled", "")
			assert.False(t, matched(l, n, "padding-top"), "enabled in a disabled fieldset")
		})
	}
}

func TestProgressGivenToAnElementIsIndeterminateUntilItsValue(t *testing.T) {
	n := ui.Element("x-loading", ui.ID("it"), ui.ShowProgress())
	l := liveDocWith(t, []ui.DocumentOption{css.CSS(statesSheet)}, n)

	assert.True(t, matched(l, n, "margin-top"))

	n.SetAttr("value", "0.5")
	assert.False(t, matched(l, n, "margin-top"))
}
