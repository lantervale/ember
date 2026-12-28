package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// asksFocus is the attribute autofocus.
func asksFocus() ui.Arg { return ui.Attr("autofocus", "") }

// autofocusPage is a page as it is loaded, and the id of the element that has the focus then,
// "" for none.
type autofocusPage struct {
	name  string
	nodes func() []*ui.Node
	want  string
}

// autofocusPages are read by Chrome too (autofocus_chrome_test.go).
func autofocusPages() []autofocusPage {
	return []autofocusPage{
		{
			name: "the first of two",
			nodes: func() []*ui.Node {
				return []*ui.Node{
					html.Input(ui.ID("plain")),
					html.Input(ui.ID("first"), asksFocus()),
					html.Input(ui.ID("second"), asksFocus()),
				}
			},
			want: "first",
		},
		{
			name: "past what takes no focus",
			nodes: func() []*ui.Node {
				return []*ui.Node{
					html.P(ui.ID("text"), asksFocus(), ui.Text("Words")),
					html.A(ui.ID("no-link"), asksFocus(), ui.Text("No link")),
					html.Button(ui.ID("off"), asksFocus(), ui.Disabled(), ui.Text("Off")),
					html.Div(ui.Attr("style", "display: none"), html.Input(ui.ID("hidden"), asksFocus())),
					html.Button(ui.ID("on"), asksFocus(), ui.Text("On")),
				}
			},
			want: "on",
		},
		{
			name: "a paragraph with a tabindex",
			nodes: func() []*ui.Node {
				return []*ui.Node{html.P(ui.ID("text"), asksFocus(), ui.Attr("tabindex", "-1"), ui.Text("Words"))}
			},
			want: "text",
		},
		{
			name: "an href on what is no link",
			nodes: func() []*ui.Node {
				return []*ui.Node{
					html.Div(ui.ID("box"), asksFocus(), ui.Attr("href", "#x"), ui.Text("Box")),
					html.A(ui.ID("link"), asksFocus(), ui.Attr("href", "#x"), ui.Text("Link")),
				}
			},
			want: "link",
		},
		{
			name: "none that can",
			nodes: func() []*ui.Node {
				return []*ui.Node{html.P(ui.ID("text"), asksFocus(), ui.Text("Words")), html.Input(ui.ID("plain"))}
			},
		},
	}
}

// aPage are the options of a page written for a browser.
func aPage() []ui.DocumentOption {
	return []ui.DocumentOption{ui.BrowserSheets(), ui.ScrollingViewport()}
}

// usualPage is a page written for a browser, that holds nodes.
func usualPage(nodes ...*ui.Node) *ui.Document {
	d := usual.Document(aPage()...)
	d.Body().Append(nodes...)

	return d
}

// focusedID is the id of the element of l that has the focus, "" for none.
func (l *live) focusedID() string {
	n := l.doc.FocusedElement()
	if n == nil {
		return ""
	}

	return n.ID()
}

func TestAPageLoadedGivesItsAutofocusTheFocus(t *testing.T) {
	for _, c := range autofocusPages() {
		t.Run(c.name, func(t *testing.T) {
			l := liveDocWith(t, aPage(), c.nodes()...)

			assert.Equal(t, c.want, l.focusedID())
		})
	}
}

// TestAPagesAutofocusIsGivenOnce holds a page to its one chance: Chrome's part is in
// autofocus_chrome_test.go.
func TestAPagesAutofocusIsGivenOnce(t *testing.T) {
	l := liveDocWith(t, aPage(), html.Input(ui.ID("first"), asksFocus()))
	assert.Equal(t, "first", l.focusedID())

	l.doc.Blur()
	l.doc.Body().Append(html.Input(ui.ID("later"), asksFocus()))
	l.frames(3)
	assert.Empty(t, l.focusedID())
}

func TestAPageThatHadNoneGivesTheFocusToOneThatComesLater(t *testing.T) {
	l := liveDocWith(t, aPage(), html.P(ui.Text("Words")))

	l.doc.Body().Append(html.Input(ui.ID("later"), asksFocus()))
	l.frames(3)
	assert.Equal(t, "later", l.focusedID())
}

func TestAnAutofocusHiddenAsThePageLoadsHadItsChance(t *testing.T) {
	box := html.Div(ui.Attr("style", "display: none"), html.Input(ui.ID("hidden"), asksFocus()))
	l := liveDocWith(t, aPage(), box)

	box.SetAttr("style", "display: block")
	l.frames(3)
	assert.Empty(t, l.focusedID())
}

func TestAnAutofocusLeavesTheFocusWhereItIsAndIsOver(t *testing.T) {
	l := liveDocWith(t, aPage(), html.Input(ui.ID("typed")))
	l.doc.Focus(l.doc.ByID("typed"))
	l.doc.Body().Append(html.Input(ui.ID("later"), asksFocus()))
	l.frames(3)
	assert.Equal(t, "typed", l.focusedID())

	l.doc.Blur()
	l.doc.Body().Append(html.Input(ui.ID("last"), asksFocus()))
	l.frames(3)
	assert.Empty(t, l.focusedID(), "the page's one chance went")
}

func TestAPageOpenedAtAPlaceInItGivesNoAutofocus(t *testing.T) {
	l := liveDocWith(t, aPage(), html.P(ui.ID("place"), ui.Text("Words")))
	l.doc.SetTarget(l.doc.ByID("place"))

	l.doc.Body().Append(html.Input(ui.ID("asks"), asksFocus()))
	l.frames(3)
	assert.Empty(t, l.focusedID())
}

// TestAPageInAPageTakesNoFocusByItself: a browser gives it to one of the same origin alone, and
// a Document does not know of origins.
func TestAPageInAPageTakesNoFocusByItself(t *testing.T) {
	inner := usualPage(html.Input(ui.ID("inner"), asksFocus()))
	l := liveDocWith(t, aPage(), html.Iframe(inner))
	l.frames(3)

	assert.Nil(t, inner.FocusedElement())
	assert.Empty(t, l.focusedID())
}

func TestAPageAProgramFramesGivesItsAutofocusInside(t *testing.T) {
	inner := usualPage(html.Input(ui.ID("inner"), asksFocus()))
	field := html.Input(ui.ID("address"))
	l := liveDoc(t, field, html.Iframe(inner))
	l.doc.Focus(field)
	l.frames(3)

	assert.Equal(t, "inner", inner.FocusedElement().ID())
	assert.Equal(t, "address", l.focusedID(), "the program's own focus stays")
}

func TestADialogPassesOverAnAutofocusThatTakesNoFocus(t *testing.T) {
	dialog := html.Dialog(
		html.P(asksFocus(), ui.Text("Words")),
		html.Button(ui.ID("no"), ui.Text("No")),
		html.Button(ui.ID("yes"), asksFocus(), ui.Text("Yes")),
	)
	l := liveDoc(t, dialog)

	l.doc.ShowModal(dialog)
	l.frames(3)
	assert.Equal(t, "yes", l.focusedID())
}
