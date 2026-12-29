package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// spacePage is a page for browsers that hears its keys first, with n focused.
func spacePage(t *testing.T, n *ui.Node, others ...*ui.Node) *live {
	t.Helper()
	options := []ui.DocumentOption{ui.BrowserSheets(), ui.ScrollingViewport(), ui.KeysFirst()}
	l := liveDocWith(t, options, append([]*ui.Node{n}, others...)...)
	l.doc.Focus(n)
	l.frames(1)

	return l
}

func TestSpaceClicksAsItComesUpInAPage(t *testing.T) {
	for name, c := range map[string]struct {
		made func() *ui.Node
		did  func(l *live, n *ui.Node) bool
	}{
		"a button": {
			func() *ui.Node { return html.Button(ui.Text("go")) },
			func(l *live, _ *ui.Node) bool { return len(l.clicks) == 1 },
		},
		"a checkbox": {
			func() *ui.Node { return html.Input(ui.Type("checkbox")) },
			func(l *live, n *ui.Node) bool { return l.doc.Checked(n) },
		},
		"a radio": {
			func() *ui.Node { return html.Input(ui.Type("radio")) },
			func(l *live, n *ui.Node) bool { return l.doc.Checked(n) },
		},
	} {
		t.Run(name, func(t *testing.T) {
			n := c.made()
			l := spacePage(t, n)

			l.hold(input.KeySpace, true)
			l.frames(3)
			assert.False(t, c.did(l, n), "it is held")
			assert.True(t, dom.StateOf(n).Has(dom.Active), "it looks pressed")

			l.hold(input.KeySpace, false)
			assert.True(t, c.did(l, n))
			assert.False(t, dom.StateOf(n).Has(dom.Active))
		})
	}
}

func TestSpaceClicksNothingOnceItIsPreventedOrTheFocusIsGone(t *testing.T) {
	for name, meddle := range map[string]func(l *live, button, other *ui.Node){
		"prevented as it goes down": func(_ *live, button, _ *ui.Node) {
			ui.OnKey(func(e ui.Event) { e.PreventDefault() }).Apply(button)
		},
		"prevented as it comes up": func(_ *live, button, _ *ui.Node) {
			ui.OnKeyUp(func(e ui.Event) { e.PreventDefault() }).Apply(button)
		},
		"the focus moved as it went down": func(l *live, button, other *ui.Node) {
			ui.OnKey(func() { l.doc.Focus(other) }).Apply(button)
		},
		"the focus moved as it came up": func(l *live, button, other *ui.Node) {
			ui.OnKeyUp(func() { l.doc.Focus(other) }).Apply(button)
		},
	} {
		t.Run(name, func(t *testing.T) {
			button, other := html.Button(ui.Text("go")), html.Button(ui.Text("other"))
			l := spacePage(t, button, other)
			meddle(l, button, other)

			l.hold(input.KeySpace, true)
			l.hold(input.KeySpace, false)
			l.frames(1)

			assert.Empty(t, l.clicks)
		})
	}
}

func TestSpaceClicksAsItGoesDownInAProgram(t *testing.T) {
	button := html.Button(ui.Text("go"))
	l := liveDoc(t, button)
	l.doc.Focus(button)
	l.frames(1)

	l.hold(input.KeySpace, true)
	assert.Len(t, l.clicks, 1)

	l.hold(input.KeySpace, false)
	assert.Len(t, l.clicks, 1)
}

// Space forgets what it went down on as the focus leaves it, though the focus comes back.
func TestSpaceForgetsWhatItHeldOnceTheFocusLeft(t *testing.T) {
	for name, leave := range map[string]func(l *live, button, other *ui.Node){
		"for another and back": func(l *live, button, other *ui.Node) {
			l.doc.Focus(other)
			l.frames(1)
			l.doc.Focus(button)
		},
		"with the window": func(l *live, _, _ *ui.Node) { l.win.SetFocused(false) },
		"with the window, and back": func(l *live, _, _ *ui.Node) {
			l.win.SetFocused(false)
			l.frames(1)
			l.win.SetFocused(true)
		},
	} {
		t.Run(name, func(t *testing.T) {
			button, other := html.Button(ui.Text("go")), html.Button(ui.Text("other"))
			l := spacePage(t, button, other)
			l.hold(input.KeySpace, true)

			leave(l, button, other)
			l.frames(1)
			assert.False(t, dom.StateOf(button).Has(dom.Active))

			l.hold(input.KeySpace, false)
			assert.Empty(t, l.clicks)
		})
	}
}

func TestSpaceForgetsWhatItHeldInAFrameThatLostTheFocus(t *testing.T) {
	button := html.Button(ui.Text("go"))
	page := usual.Document(ui.BrowserSheets(), ui.ScrollingViewport(), ui.KeysFirst())
	page.Body().Append(button)
	frame, field := html.Iframe(page), html.Input()
	l := liveDoc(t, frame, field)
	l.doc.Focus(frame)
	page.Focus(button)
	l.frames(2)

	l.hold(input.KeySpace, true)
	assert.True(t, dom.StateOf(button).Has(dom.Active))

	l.doc.Focus(field)
	l.frames(2)
	assert.False(t, dom.StateOf(button).Has(dom.Active))

	l.hold(input.KeySpace, false)
	l.doc.Focus(frame)
	l.frames(2)
	assert.False(t, dom.StateOf(button).Has(dom.Active))
}
