package ui_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// choosing is a select of the options 1, 2 and 3, whose program changes them.
type choosing struct {
	doc     *ui.Document
	choice  *ui.Node
	options []*ui.Node
}

func choosingOf(args ...ui.Arg) *choosing {
	c := &choosing{doc: usual.Document(), choice: html.Select(args...)}
	for _, label := range []string{"1", "2", "3"} {
		option := html.Option(ui.Text(label))
		c.options = append(c.options, option)
		c.choice.Append(option)
	}
	laidOut(c.doc, c.choice)

	return c
}

// chosen are the labels of the options chosen, by the options there are now.
func (c *choosing) chosen() string {
	options := dom.Options(c.choice)
	var labels []string
	for _, at := range c.doc.SelectedOptions(c.choice) {
		if at >= len(options) {
			return fmt.Sprintf("an option %d there is not", at)
		}
		labels = append(labels, options[at].Text())
	}

	return strings.Join(labels, " ")
}

// What a select has chosen as its options come and go, by the kind of select. The answers are
// those of Chrome 158 to a script that did the same.
func TestASelectFollowsItsOptions(t *testing.T) {
	added := func(label string, args ...ui.Arg) *ui.Node { return html.Option(append(args, ui.Text(label))...) }
	marked := ui.Attr("selected", "")

	for _, c := range []struct {
		name           string
		act            func(c *choosing)
		one, list, all string
	}{
		{"one is added", func(c *choosing) {
			c.doc.SetSelected(c.choice, 1)
			c.choice.Append(added("4"))
		}, "2", "2", "2"},
		{"one is put first", func(c *choosing) {
			c.doc.SetSelected(c.choice, 1)
			c.choice.InsertBefore(added("0"), c.options[0])
		}, "2", "2", "2"},
		{"one before the chosen goes", func(c *choosing) {
			c.doc.SetSelected(c.choice, 2)
			c.options[0].Remove()
		}, "3", "3", "3"},
		{"the chosen goes", func(c *choosing) {
			c.doc.SetSelected(c.choice, 2)
			c.options[2].Remove()
		}, "1", "", ""},
		{"the chosen moves", func(c *choosing) {
			c.doc.SetSelected(c.choice, 2)
			c.options[2].Remove()
			c.choice.InsertBefore(c.options[2], c.options[0])
		}, "3", "3", "3"},
		{"all go and others come", func(c *choosing) {
			for _, option := range c.options {
				option.Remove()
			}
			c.choice.Append(html.Option(ui.Attr("disabled", ""), ui.Text("pick")), added("5"), added("6"))
		}, "5", "", ""},
		{"one that is marked comes", func(c *choosing) {
			c.doc.SetSelected(c.choice, 0)
			c.choice.Append(added("4", marked))
		}, "4", "4", "1 4"},
		{"one is marked", func(c *choosing) {
			c.doc.SetSelected(c.choice, 0)
			c.options[1].SetAttr("selected", "")
		}, "2", "2", "1 2"},
		{"the mark of one nobody chose is taken away", func(c *choosing) {
			c.options[1].SetAttr("selected", "")
			c.doc.SelectedOptions(c.choice)
			c.options[1].RemoveAttr("selected")
		}, "1", "", ""},
		{"none was chosen, and one comes", func(c *choosing) {
			c.doc.SetSelectedOptions(c.choice)
			c.choice.Append(added("4"))
		}, "1", "", ""},
		{"one is renamed", func(c *choosing) {
			c.doc.SetSelected(c.choice, 1)
			c.options[1].SetText("two")
		}, "two", "two", "two"},
		{"a group comes round the others", func(c *choosing) {
			c.doc.SetSelected(c.choice, 1)
			group := html.Optgroup("g")
			c.choice.Append(group)
			for _, option := range c.options {
				group.Append(option)
			}
		}, "2", "2", "2"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for kind, want := range map[string]string{"one": c.one, "list": c.list, "several": c.all} {
				args := map[string][]ui.Arg{"list": {ui.Attr("size", "3")}, "several": {ui.Attr("multiple", "")}}[kind]
				s := choosingOf(args...)

				c.act(s)

				assert.Equal(t, want, s.chosen(), "%s, at once", kind)
				s.doc.Layout(geom.V2(600, 400))
				assert.Equal(t, want, s.chosen(), "%s, a layout later", kind)
			}
		})
	}
}

func TestASelectMadeOfManyKeepsItsChoice(t *testing.T) {
	c := choosingOf()
	c.doc.SetSelected(c.choice, 2)

	c.choice.SetAttr("multiple", "")
	c.doc.SetSelectedOptions(c.choice, append(c.doc.SelectedOptions(c.choice), 0)...)
	assert.Equal(t, "1 3", c.chosen())

	c.choice.RemoveAttr("multiple")
	assert.Equal(t, "1", c.chosen(), "one alone keeps the first")
}

func TestTheReaderIsOfferedTheOptionsThereAreNow(t *testing.T) {
	choice := html.Select(html.Option(ui.Text("a")), html.Option(ui.Text("b")))
	l := liveDoc(t, choice)

	choice.Append(html.Option(ui.Text("c")), html.Option(ui.Text("d")))
	l.frames(1)
	l.clickAt(choice)
	for range 3 {
		l.key(input.KeyDown)
	}
	l.key(input.KeyEnter)

	assert.Equal(t, "d", l.doc.Value(choice))
	assert.Equal(t, []*ui.Node{choice}, l.changes)
}

// An open list keeps the option it is on while others come and go round it.
func TestAnOpenListStaysOnItsOption(t *testing.T) {
	first := html.Option(ui.Text("a"))
	choice := html.Select(first, html.Option(ui.Text("b")), html.Option(ui.Text("c")))
	l := liveDoc(t, choice)
	l.clickAt(choice)
	l.key(input.KeyDown)
	l.key(input.KeyDown)

	first.Remove()
	choice.Append(html.Option(ui.Text("d")))
	l.frames(1)
	l.key(input.KeyEnter)

	assert.Equal(t, "c", l.doc.Value(choice))
}

func TestOptionsAreReadAgainOnlyOnceSomethingChanged(t *testing.T) {
	c := choosingOf()

	assert.Zero(t, testing.AllocsPerRun(20, func() { c.doc.Selected(c.choice) }))
}

// A text changes no style, and is seen all the same: nothing else changes here.
func TestAnOptionRenamedLaterIsOfferedByItsNewName(t *testing.T) {
	for name, rename := range map[string]func(option *ui.Node){
		"the option": func(option *ui.Node) { option.SetText("two") },
		"its text":   func(option *ui.Node) { option.Children()[0].SetText("two") },
	} {
		t.Run(name, func(t *testing.T) {
			c := choosingOf()
			c.doc.SetSelected(c.choice, 1)
			c.doc.Layout(geom.V2(600, 400))
			assert.Equal(t, "2", c.doc.Value(c.choice))

			rename(c.options[1])

			assert.Equal(t, "two", c.doc.Value(c.choice))
		})
	}
}

// Chrome 158 leaves such a pop-up without a choice until an option comes or goes.
func TestAPopUpLeftWithNoneChosenKeepsNoneWhileItsOptionsStay(t *testing.T) {
	for name, c := range map[string]struct {
		change func(c *choosing)
		want   string
	}{
		"one is renamed":  {func(c *choosing) { c.options[1].SetText("two") }, ""},
		"one is disabled": {func(c *choosing) { c.options[1].SetAttr("disabled", "") }, ""},
		"one comes":       {func(c *choosing) { c.choice.Append(html.Option(ui.Text("4"))) }, "1"},
		"one goes":        {func(c *choosing) { c.options[1].Remove() }, "1"},
	} {
		t.Run(name, func(t *testing.T) {
			chooser := choosingOf()
			chooser.doc.SetSelected(chooser.choice, -1)
			assert.Empty(t, chooser.chosen())

			c.change(chooser)

			assert.Equal(t, c.want, chooser.chosen())
		})
	}
}
