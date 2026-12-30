package ui_test

import (
	"fmt"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func popoverDoc(t *testing.T, nodes ...*ui.Node) *live {
	t.Helper()
	sheet := `.b { position: absolute; width: 80px; height: 24px }
.p { position-area: bottom; width: 100px; height: 40px }`
	return liveDocWith(t, []ui.DocumentOption{css.Stylesheet(fstest.MapFS{"p.css": {Data: []byte(sheet)}}, "p.css")},
		nodes...)
}

func TestAPopovertargetButtonTogglesItsPopoverUnderIt(t *testing.T) {
	open := html.Button(ui.Class("b"), css.Style("left: 100px; top: 40px"), ui.Attr("popovertarget", "menu"))
	menu := html.Div(ui.ID("menu"), ui.Class("p"), ui.Attr("popover", ""), ui.Text("menu"))
	l := popoverDoc(t, open, menu)
	require.Zero(t, l.doc.BorderBox(menu).W, "hidden, it is not displayed")

	l.clickAt(open)
	assert.True(t, l.doc.PopoverOpen(menu))
	assert.True(t, dom.StateOf(menu).Has(dom.PopoverOpen), ":popover-open")
	assert.Same(t, open, l.doc.PopoverSource(menu))
	b := l.doc.BorderBox(menu)
	assert.InDelta(t, 90, b.X, 0.5, "centred under the button that showed it")
	assert.InDelta(t, 64, b.Y, 0.5)

	l.clickAt(open)
	assert.False(t, l.doc.PopoverOpen(menu), "the button toggles it")
	assert.Zero(t, l.doc.BorderBox(menu).W)
}

func TestPopovertargetactionShowsOrHides(t *testing.T) {
	show := html.Button(ui.Class("b"), css.Style("left: 0"), ui.Attr("popovertarget", "p"),
		ui.Attr("popovertargetaction", "show"))
	hide := html.Button(ui.Class("b"), css.Style("left: 200px"), ui.Attr("popovertarget", "p"),
		ui.Attr("popovertargetaction", "hide"))
	p := html.Div(ui.ID("p"), ui.Attr("popover", "manual"), ui.Text("p"))
	l := popoverDoc(t, show, hide, p)
	l.clickAt(show)
	l.clickAt(show)
	assert.True(t, l.doc.PopoverOpen(p), "show twice leaves it shown")
	l.clickAt(hide)
	assert.False(t, l.doc.PopoverOpen(p))
}

// TestAButtonThatSendsItsFormShowsNoPopover is as in Chrome 158, by the pointer and by the keyboard.
func TestAButtonThatSendsItsFormShowsNoPopover(t *testing.T) {
	type element = func(...ui.Arg) *ui.Node
	for name, c := range map[string]struct {
		holder, button element
		kind           string
		shows, sends   bool
	}{
		"a button of a form":           {holder: html.Form, button: html.Button, sends: true},
		"one that says submit":         {holder: html.Form, button: html.Button, kind: "submit", sends: true},
		"an input that sends":          {holder: html.Form, button: html.Input, kind: "submit", sends: true},
		"one of a form that only acts": {holder: html.Form, button: html.Button, kind: "button", shows: true},
		"one that says submit, alone":  {holder: html.Div, button: html.Button, kind: "submit", shows: true},
	} {
		for _, byEnter := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, by Enter %v", name, byEnter), func(t *testing.T) {
				args := []ui.Arg{ui.Class("b"), ui.Attr("popovertarget", "p")}
				if c.kind != "" {
					args = append(args, ui.Type(c.kind))
				}
				button := c.button(args...)
				p := html.Div(ui.ID("p"), ui.Attr("popover", ""), ui.Text("p"))
				l := popoverDoc(t, c.holder(button), p)

				if byEnter {
					l.doc.Focus(button)
					l.key(input.KeyEnter)
				} else {
					l.clickAt(button)
				}

				assert.Equal(t, c.shows, l.doc.PopoverOpen(p), "the popover shows")
				assert.Equal(t, c.sends, len(l.submits) == 1, "the form is sent")
			})
		}
	}
}

// TestAButtonForACommandSendsNoForm is as in Chrome 158: of a button whose type says nothing, a
// command makes a plain button, which in a form shows no popover either.
func TestAButtonForACommandSendsNoForm(t *testing.T) {
	const command, commandfor = "command", "commandfor"
	for name, c := range map[string]struct {
		holder       func(...ui.Arg) *ui.Node
		has, kind    string
		shows, sends bool
	}{
		"a command":                     {holder: html.Form, has: command},
		"a commandfor":                  {holder: html.Form, has: commandfor},
		"a commandfor, a type unknown":  {holder: html.Form, has: commandfor, kind: "bogus"},
		"a commandfor, of type submit":  {holder: html.Form, has: commandfor, kind: "submit", sends: true},
		"a commandfor, of type button":  {holder: html.Form, has: commandfor, kind: "button", shows: true},
		"a commandfor, not in a form":   {holder: html.Div, has: commandfor, shows: true},
		"neither, so it sends the form": {holder: html.Form, has: "title", sends: true},
	} {
		t.Run(name, func(t *testing.T) {
			args := []ui.Arg{ui.Class("b"), ui.Attr("popovertarget", "p"), ui.Attr(c.has, "nobody")}
			if c.kind != "" {
				args = append(args, ui.Type(c.kind))
			}
			button := html.Button(args...)
			p := html.Div(ui.ID("p"), ui.Attr("popover", ""), ui.Text("p"))
			l := popoverDoc(t, c.holder(button), p)

			l.clickAt(button)

			assert.Equal(t, c.shows, l.doc.PopoverOpen(p), "the popover shows")
			assert.Equal(t, c.sends, len(l.submits) == 1, "the form is sent")
		})
	}
}

// TestEnterInAFieldPressesNoButtonForACommand has two fields, of which Enter sends the form only by
// its submit button.
func TestEnterInAFieldPressesNoButtonForACommand(t *testing.T) {
	for name, c := range map[string]struct {
		attribute string
		sends     bool
	}{
		"a button for a command": {attribute: "commandfor"},
		"a submit button":        {attribute: "title", sends: true},
	} {
		t.Run(name, func(t *testing.T) {
			field := html.Input()
			button := html.Button(ui.Attr(c.attribute, "nobody"))
			form := html.Form(field, html.Input(), button)
			l := popoverDoc(t, form)

			l.doc.Focus(field)
			l.key(input.KeyEnter)

			assert.Equal(t, c.sends, slices.Contains(l.submitted(), form))
		})
	}
}

func TestAutoPopoversLightDismissAndEscape(t *testing.T) {
	outside := html.Button(ui.Class("b"), css.Style("left: 500px; top: 300px"))
	inner := html.Button(ui.Text("in"))
	a := html.Div(ui.ID("a"), ui.Attr("popover", "auto"), inner,
		html.Button(ui.Attr("popovertarget", "nested"), ui.Text("more")))
	nested := html.Div(ui.ID("nested"), ui.Attr("popover", ""), ui.Text("nested"))
	manual := html.Div(ui.ID("m"), ui.Attr("popover", "manual"), css.Style("inset: auto; left: 0; top: 0"),
		ui.Text("manual"))
	other := html.Div(ui.ID("o"), ui.Attr("popover", ""), ui.Text("other"))
	l := popoverDoc(t, outside, a, nested, manual, other)

	l.doc.ShowPopover(a, nil)
	l.doc.ShowPopover(manual, nil)
	l.frames(2)
	l.clickAt(inner)
	assert.True(t, l.doc.PopoverOpen(a), "a press inside keeps it")
	l.doc.ShowPopover(nested, inner)
	l.frames(2)
	assert.True(t, l.doc.PopoverOpen(a), "a popover shown from inside another is its child")
	l.key(input.KeyEscape)
	assert.False(t, l.doc.PopoverOpen(nested), "Escape hides the newest")
	assert.True(t, l.doc.PopoverOpen(a))

	l.doc.ShowPopover(other, nil)
	l.frames(2)
	assert.False(t, l.doc.PopoverOpen(a), "another auto popover hides it")
	l.clickAt(outside)
	assert.False(t, l.doc.PopoverOpen(other), "a press outside hides it")
	assert.True(t, l.doc.PopoverOpen(manual), "a manual popover stays")
}

func TestAHintLeavesAutoPopoversButNotOtherHints(t *testing.T) {
	a := html.Div(ui.Attr("popover", ""), ui.Text("a"))
	h1, h2 := html.Div(ui.Attr("popover", "hint"), ui.Text("h1")), html.Div(ui.Attr("popover", "hint"), ui.Text("h2"))
	l := popoverDoc(t, a, h1, h2)
	l.doc.ShowPopover(a, nil)
	l.doc.ShowPopover(h1, nil)
	assert.True(t, l.doc.PopoverOpen(a))
	l.doc.ShowPopover(h2, nil)
	assert.False(t, l.doc.PopoverOpen(h1), "one hint at a time")
	assert.True(t, l.doc.PopoverOpen(a))
	l.doc.ShowPopover(html.Div(), nil)
	assert.Equal(t, []*ui.Node{a, h2}, l.doc.OpenPopovers(), "a non-popover shows nothing")

	l.frames(2)
	var toggled []*ui.Node
	l.doc.TogglePopover(a, nil)
	l.w.RunFrames(1)
	var r world.Reader[ui.Toggled]
	for e := range r.Read(l.w) {
		toggled = append(toggled, e.Node)
	}
	assert.Equal(t, []*ui.Node{h2, a}, toggled, "hiding an auto popover hides the hints over it, each told")
}
