package ui_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

const listSheet = `
body { margin: 10px }
.list { overflow: auto; width: 200px; height: 60px }
.tall { height: 400px }
.wide { width: 900px; height: 20px }
`

// listCase is a list between two buttons, the first focused, the keys pressed in turn, and what has
// the focus after each, with how far the list is scrolled where it is.
type listCase struct {
	name string
	list func() *ui.Node
	keys string
	want string
}

func aList(args ...ui.Arg) *ui.Node {
	own := []ui.Arg{ui.ID("list"), ui.Class("list")}

	return html.Div(append(own, args...)...)
}

func tallText() *ui.Node { return html.Div(ui.Class("tall"), ui.Text("text")) }

func wideText() *ui.Node { return html.Div(ui.Class("wide"), ui.Text("text")) }

// tabbedLists are the same in a page and in a program, and in Chrome.
func tabbedLists() []listCase {
	return []listCase{
		{
			name: "nothing in it takes the focus",
			list: func() *ui.Node { return aList(tallText()) },
			keys: "Tab Tab Shift+Tab Shift+Tab",
			want: "list, after, list, before",
		},
		{
			name: "wider than it is",
			list: func() *ui.Node { return aList(wideText()) },
			keys: "Tab ArrowRight Tab",
			want: "list, list 40 0, after 40 0",
		},
		{
			name: "the arrows scroll it, and so do the page keys",
			list: func() *ui.Node { return aList(tallText()) },
			keys: "Tab ArrowDown ArrowDown ArrowUp End Home",
			want: "list, list 0 40, list 0 80, list 0 40, list 0 340, list",
		},
		{
			name: "its content fits",
			list: func() *ui.Node { return aList(ui.Text("text")) },
			keys: "Tab",
			want: "after",
		},
		{
			name: "its content fits, with bars",
			list: func() *ui.Node { return aList(css.Style("overflow: scroll"), ui.Text("text")) },
			keys: "Tab",
			want: "after",
		},
		{
			name: "it hides what overflows",
			list: func() *ui.Node { return aList(css.Style("overflow: hidden"), tallText()) },
			keys: "Tab",
			want: "after",
		},
		{
			name: "it scrolls across alone, and is too tall",
			list: func() *ui.Node { return aList(css.Style("overflow: auto hidden"), tallText()) },
			keys: "Tab",
			want: "after",
		},
		{
			name: "without its bars",
			list: func() *ui.Node { return aList(css.Style("scrollbar-width: none"), tallText()) },
			keys: "Tab",
			want: "list",
		},
		{
			name: "a button in it",
			list: func() *ui.Node { return aList(html.Button(ui.ID("inside")), tallText()) },
			keys: "Tab Tab",
			want: "inside, after",
		},
		{
			name: "a link in it",
			list: func() *ui.Node {
				return aList(html.A(ui.ID("inside"), ui.Attr("href", "#"), ui.Text("text")), tallText())
			},
			keys: "Tab Tab",
			want: "inside, after",
		},
		{
			name: "a disabled button in it",
			list: func() *ui.Node { return aList(html.Button(ui.Disabled()), tallText()) },
			keys: "Tab Tab",
			want: "list, after",
		},
		{
			name: "what Tab passes in it",
			list: func() *ui.Node { return aList(html.P(ui.TabIndex(-1), ui.Text("text")), tallText()) },
			keys: "Tab Tab",
			want: "list, after",
		},
		{
			name: "a button of no box in it",
			list: func() *ui.Node { return aList(html.Button(css.Style("display: none")), tallText()) },
			keys: "Tab Tab",
			want: "list, after",
		},
		{
			name: "a button in it that is not visible",
			list: func() *ui.Node { return aList(html.Button(css.Style("visibility: hidden")), tallText()) },
			keys: "Tab Tab",
			want: "list, after",
		},
		{
			name: "a button in it that alone is visible",
			list: func() *ui.Node {
				button := html.Button(ui.ID("inside"), css.Style("visibility: visible"))
				return aList(css.Style("visibility: hidden"), button, tallText())
			},
			keys: "Tab Tab",
			want: "inside, after",
		},
		{
			name: "a list in it",
			list: func() *ui.Node { return aList(html.Div(ui.ID("inside"), ui.Class("list"), tallText()), tallText()) },
			keys: "Tab Tab",
			want: "inside, after",
		},
		{
			name: "a list in it whose content fits",
			list: func() *ui.Node { return aList(html.Div(ui.Class("list"), ui.Text("text")), tallText()) },
			keys: "Tab Tab",
			want: "list, after",
		},
		{
			name: "taken out of the order",
			list: func() *ui.Node { return aList(ui.TabIndex(-1), tallText()) },
			keys: "Tab",
			want: "after",
		},
		{
			name: "put in the order",
			list: func() *ui.Node { return aList(ui.TabIndex(0), html.Button(ui.ID("inside")), tallText()) },
			keys: "Tab Tab",
			want: "list, inside",
		},
		{
			name: "it is not seen",
			list: func() *ui.Node { return aList(css.Style("visibility: hidden"), tallText()) },
			keys: "Tab",
			want: "after",
		},
	}
}

func TestTabStopsAtAListThatNothingElseLetsIn(t *testing.T) {
	for _, page := range []bool{true, false} {
		for _, c := range tabbedLists() {
			t.Run(fmt.Sprintf("%s, page %v", c.name, page), func(t *testing.T) {
				l := listed(page, c.list())

				assert.Equal(t, c.want, l.pressed(c.keys))
			})
		}
	}
}

// TestInAProgramAnArrowLeavesAListAtItsEnd differs from a page, where an arrow never moves the
// focus: in a program it does, and a pad has no other way out.
func TestInAProgramAnArrowLeavesAListAtItsEnd(t *testing.T) {
	inPage := listed(true, aList(tallText()))
	assert.Equal(t, "list, list 0 340, list 0 340", inPage.pressed("Tab End ArrowDown"))

	inProgram := listed(false, aList(tallText()))
	assert.Equal(t, "list, list 0 340, after 0 340", inProgram.pressed("Tab End ArrowDown"))
}

func TestInAProgramAPadComesToAListScrollsItAndLeavesIt(t *testing.T) {
	short := html.Div(css.Style("height: 100px"), ui.Text("text"))
	l := listed(false, aList(short))

	assert.Equal(t, "list, list 0 40, after 0 40", l.crossed(input.GamepadDown, input.GamepadDown, input.GamepadDown))
}

func TestAScriptGivesTheFocusToAnyListThatScrolls(t *testing.T) {
	for _, page := range []bool{true, false} {
		withButton := aList(html.Button(ui.ID("inside")), tallText())
		l := listed(page, withButton)
		l.doc.Focus(withButton)
		l.w.RunFrames(2)
		assert.True(t, l.doc.Focused(withButton))
		assert.Equal(t, "inside", l.pressed("Tab"))

		fits := aList(ui.Text("text"))
		l = listed(page, fits)
		l.doc.Focus(fits)
		l.w.RunFrames(2)
		assert.False(t, l.doc.Focused(fits))
	}
}

func TestAListLosesTheFocusOnceItsContentFits(t *testing.T) {
	text := tallText()
	l := listed(true, aList(text))
	assert.Equal(t, "list", l.pressed("Tab"))

	css.SetStyle(text, "height: 10px")
	l.w.RunFrames(3)

	assert.Nil(t, l.doc.FocusedElement())
}

func TestAPressOnAListGivesItNoFocus(t *testing.T) {
	l := listed(true, aList(tallText()))
	in := l.win.Input()

	in.SetMouse(geom.V2(50, 60))
	in.SetMouseButton(input.MouseLeft, true)
	l.w.RunFrames(2)
	in.SetMouseButton(input.MouseLeft, false)
	l.w.RunFrames(2)

	assert.Nil(t, l.doc.FocusedElement())
}

func TestADialogGivesTheFocusToTheListItBeginsWith(t *testing.T) {
	dialog := html.Dialog(aList(tallText()), html.Button(ui.ID("close")))
	l := listed(true, dialog)
	l.doc.ShowModal(dialog)
	l.w.RunFrames(3)

	assert.Equal(t, "list", l.state())
	assert.Equal(t, "close", l.pressed("Tab"))
}

// listedPage shows nodes in a window, between the buttons before and after.
type listedPage struct {
	doc *ui.Document
	win *platform.Window
	w   *world.World
}

func listed(page bool, node *ui.Node) *listedPage {
	options := []ui.DocumentOption{ui.InstantScrolls(), css.CSS(listSheet)}
	if page {
		options = append(options, ui.BrowserSheets(), ui.ScrollingViewport())
	}
	l := &listedPage{doc: usual.Document(options...), win: platform.NewWindow(platform.Size(640, 480))}
	before := html.Button(ui.ID("before"), ui.Text("before"))
	after := html.Button(ui.ID("after"), ui.Text("after"))
	l.doc.Body().Append(html.Div(before), node, html.Div(after))
	l.win.Add(l.doc)
	l.win.Input().SetMouse(geom.V2(630, 470))
	l.w = ember.New().AddEntities(l.win)
	l.w.RunFrames(3)
	l.doc.Focus(before)
	l.w.RunFrames(2)

	return l
}

var listKeys = map[string]input.Key{ //nolint:gochecknoglobals // a test's table
	"Tab": input.KeyTab, "ArrowUp": input.KeyUp, "ArrowDown": input.KeyDown, "ArrowRight": input.KeyRight,
	"Home": input.KeyHome, "End": input.KeyEnd,
}

// pressed gives the page the keys, and is its state after each.
func (l *listedPage) pressed(keys string) string {
	in := l.win.Input()
	var states []string
	for key := range strings.FieldsSeq(keys) {
		name, shifted := strings.CutPrefix(key, "Shift+")
		in.SetKey(input.KeyLeftShift, shifted)
		in.SetKey(listKeys[name], true)
		l.w.RunFrames(1)
		in.SetKey(listKeys[name], false)
		in.SetKey(input.KeyLeftShift, false)
		l.w.RunFrames(2)
		states = append(states, l.state())
	}

	return strings.Join(states, ", ")
}

// crossed gives the page the buttons of a pad, and is its state after each.
func (l *listedPage) crossed(buttons ...input.GamepadButton) string {
	in := l.win.Input()
	in.ConnectGamepad(0, "pad")
	var states []string
	for _, button := range buttons {
		in.SetGamepadButton(0, button, true)
		l.w.RunFrames(1)
		in.SetGamepadButton(0, button, false)
		l.w.RunFrames(2)
		states = append(states, l.state())
	}

	return strings.Join(states, ", ")
}

func (l *listedPage) state() string {
	at := "-"
	if n := l.doc.FocusedElement(); n != nil {
		at = n.ID()
	}
	if off := l.doc.Scroll(l.doc.ByID("list")); off != (geom.Vec2{}) {
		at += fmt.Sprintf(" %.0f %.0f", off.X, off.Y)
	}

	return at
}
