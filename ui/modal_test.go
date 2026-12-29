package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// modalSheet gives the neutral element a dialog's place: hidden while
// closed, over the page while modal.
const modalSheet = `x-modal { display: block; width: 200px; height: 100px }
x-modal:not([open]) { display: none }
x-modal:modal { position: fixed; top: 50px; left: 50px }`

// neutralModal is an element of no known tag given a dialog's behaviour.
func neutralModal(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{ui.Modal()},
		args...,
	)

	return ui.Element("x-modal", given...)
}

// onEachModal runs check on a dialog and on a neutral element given modal:
// what one does, the other does.
func onEachModal(t *testing.T, check func(t *testing.T, build liner)) {
	t.Helper()
	t.Run("dialog", func(t *testing.T) { check(t, html.Dialog) })
	t.Run("neutral", func(t *testing.T) { check(t, neutralModal) })
}

func modalDoc(t *testing.T, nodes ...*ui.Node) *live {
	t.Helper()

	return liveDocWith(t, []ui.DocumentOption{css.CSS(modalSheet)}, nodes...)
}

func TestAModalHoldsTheFocusAndThePointerUntilEscape(t *testing.T) {
	onEachModal(t, func(t *testing.T, build liner) {
		outside := html.Button(ui.Text("Outside"))
		stay := html.Button(ui.Text("Stay"))
		quit := html.Button(ui.Text("Quit"))
		n := build(html.H2(ui.Text("Quit?")), stay, quit)
		l := modalDoc(t, outside, n)
		require.False(t, l.doc.Open(n))
		require.Zero(t, l.doc.BorderBox(n).W, "closed")
		l.doc.Focus(outside)
		l.frames(1)

		l.doc.ShowModal(n)
		l.frames(2)
		assert.True(t, l.doc.Open(n))
		assert.Positive(t, l.doc.BorderBox(n).W)
		assert.True(t, l.doc.Focused(stay), "its first control")
		assert.Equal(t, []string{"Quit?"}, l.roles(automation.RoleDialog), "named by its heading")

		l.key(input.KeyTab)
		l.key(input.KeyTab)
		assert.True(t, l.doc.Focused(stay), "Tab stays inside")

		l.clickAt(outside)
		assert.Empty(t, l.clicks, "the page under it takes no click")

		l.key(input.KeyEscape)
		assert.False(t, l.doc.Open(n))
		require.Len(t, l.closed, 1)
		assert.Same(t, n, l.closed[0].Node)
		assert.Empty(t, l.closed[0].Value)
		assert.True(t, l.doc.Focused(outside), "the focus goes back")
	})
}

func TestAModalsButtonClosesItWithItsValue(t *testing.T) {
	onEachModal(t, func(t *testing.T, build liner) {
		quit := ui.Element(
			"x-press",
			ui.Press(),
			ui.Attr("formmethod", "dialog"),
			ui.Value("quit"),
			ui.Text("Quit"),
		)
		n := build(quit)
		l := modalDoc(t, n)
		l.doc.ShowModal(n)
		l.frames(2)

		l.clickAt(quit)

		require.Len(t, l.closed, 1)
		assert.Equal(t, "quit", l.closed[0].Value)
	})
}

func TestShowLeavesThePageLiveRoundIt(t *testing.T) {
	onEachModal(t, func(t *testing.T, build liner) {
		outside := html.Button(ui.Text("Outside"))
		n := build(css.Style("position: static"), html.P(ui.Text("Layers")))
		l := modalDoc(t, outside, n)

		l.doc.Show(n)
		l.frames(2)
		l.clickAt(outside)
		l.key(input.KeyEscape)

		assert.Equal(t, []*ui.Node{outside}, l.clicks)
		assert.True(t, l.doc.Open(n), "Escape closes only a modal")

		l.doc.Close(n, "done")
		l.frames(1)
		require.Len(t, l.closed, 1)
		assert.Equal(t, "done", l.closed[0].Value)
	})
}

func TestTheOpenAttributeOpensAndClosesIt(t *testing.T) {
	onEachModal(t, func(t *testing.T, build liner) {
		n := build(ui.Attr("open", ""))
		l := modalDoc(t, n)
		assert.True(t, l.doc.Open(n))

		n.RemoveAttr("open")
		l.frames(2)

		assert.False(t, l.doc.Open(n))
		assert.Empty(t, l.closed, "as HTML, without a Closed")
	})
}

func TestAModalWithNothingToFocusTakesTheFocusItself(t *testing.T) {
	onEachModal(t, func(t *testing.T, build liner) {
		n := build(html.P(ui.Text("Paused")))
		l := modalDoc(t, n)

		l.doc.ShowModal(n)
		l.frames(2)

		assert.True(t, l.doc.Focused(n))
	})
}

func TestTheInnerOfTwoModalsClosesFirst(t *testing.T) {
	onEachModal(t, func(t *testing.T, build liner) {
		sure := build(html.Button(ui.Text("Sure")))
		n := build(html.Button(ui.Text("Quit")), sure)
		l := modalDoc(t, n)
		l.doc.ShowModal(n)
		l.frames(2)
		l.doc.ShowModal(sure)
		l.frames(2)

		l.key(input.KeyEscape)
		assert.False(t, l.doc.Open(sure))
		assert.True(t, l.doc.Open(n))

		l.key(input.KeyEscape)
		assert.False(t, l.doc.Open(n))
	})
}

func TestModalReadsBack(t *testing.T) {
	assert.Equal(t, ui.BehaviourOf(html.Dialog()), ui.BehaviourOf(neutralModal()))
	assert.Equal(t, "modal", ui.BehaviourOf(neutralModal()).String())
}

// A closed modal is the engine's to hide: no style shows it, and none is needed.
func TestAClosedModalIsHiddenWhateverItsStyleSays(t *testing.T) {
	shown := css.CSS(".shown { display: flex !important }")
	typed := ui.Styled(style.Display(style.DisplayFlex))
	for name, n := range map[string]*ui.Node{
		"with no style":        ui.Element("x-panel", ui.Modal(), ui.Text("Quit?")),
		"shown by a sheet":     ui.Element("x-panel", ui.Modal(), ui.Class("shown"), ui.Text("Quit?")),
		"shown by its own":     ui.Element("x-panel", ui.Modal(), typed, ui.Text("Quit?")),
		"on a div of HTML too": html.Div(ui.Modal(), ui.Text("Quit?")),
	} {
		t.Run(name, func(t *testing.T) {
			l := liveDocWith(t, []ui.DocumentOption{shown}, n)
			l.frames(1)
			assert.Zero(t, l.doc.BorderBox(n), "closed")

			l.doc.Show(n)
			l.frames(1)
			assert.NotZero(t, l.doc.BorderBox(n), "open")

			l.doc.Close(n, "")
			l.frames(1)
			assert.Zero(t, l.doc.BorderBox(n), "closed again")
		})
	}
}

// Shown as a popover it has no open attribute, and shows all the same: with a look that
// asks whether a popover is shown, and with none.
func TestAModalShownAsAPopoverShows(t *testing.T) {
	for name, d := range map[string]*ui.Document{
		"in the usual look": usual.Document(),
		"in none":           ui.NewDocument(ui.Defaults()),
	} {
		t.Run(name, func(t *testing.T) {
			n := ui.Element("x-panel", ui.Modal(), ui.Attr("popover", ""), ui.Text("Quit?"))
			d.Body().Append(n)
			shown := func() bool {
				d.Layout(geom.V2(400, 300))

				return d.BorderBox(n) != geom.Rect{}
			}
			assert.False(t, shown())

			d.ShowPopover(n, nil)
			assert.True(t, shown())

			d.HidePopover(n)
			assert.False(t, shown())
		})
	}
}

// A page shows a closed dialog by its sheet, as in Chrome.
func TestAClosedDialogOfHTMLIsItsSheetsToHide(t *testing.T) {
	dialog := html.Dialog(ui.Text("Quit?"))
	l := liveDocWith(t, []ui.DocumentOption{css.CSS("dialog { display: block }")}, dialog)
	l.frames(1)

	assert.NotZero(t, l.doc.BorderBox(dialog))
}
