package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// keysHeard is the keys an OnKey keysHeard, preventing those in prevent.
type keysHeard struct {
	keys    []input.Key
	prevent map[input.Key]bool
}

func (h *keysHeard) handler() ui.Arg {
	return ui.OnKey(func(e ui.Event) {
		h.keys = append(h.keys, e.Key)
		if h.prevent[e.Key] {
			e.PreventDefault()
		}
	})
}

func keysFirstDoc(t *testing.T, h *keysHeard, nodes ...*ui.Node) *live {
	t.Helper()
	l := liveDocWith(t, []ui.DocumentOption{ui.KeysFirst()}, nodes...)
	h.handler().Apply(l.doc.Body())
	return l
}

// A page hearing keys first hears Tab on its focused button before the
// focus moves, which it moves still.
func TestAPageHearingKeysFirstHearsTabBeforeTheFocusMoves(t *testing.T) {
	h := &keysHeard{}
	a := ui.Button(ui.Text("A"))
	b := ui.Button(ui.Text("B"))
	l := keysFirstDoc(t, h, a, b)
	l.doc.Focus(a)
	l.frames(1)

	l.key(input.KeyTab)

	assert.Equal(t, []input.Key{input.KeyTab}, h.keys)
	assert.True(t, l.doc.Focused(b), "the focus moves")
}

// Prevented, Tab leaves the focus where it was and Enter presses nothing.
func TestAPreventedKeyKeepsUIFromActing(t *testing.T) {
	h := &keysHeard{prevent: map[input.Key]bool{input.KeyTab: true, input.KeyEnter: true}}
	a := ui.Button(ui.Text("A"))
	b := ui.Button(ui.Text("B"))
	l := keysFirstDoc(t, h, a, b)
	l.doc.Focus(a)
	l.frames(1)

	l.key(input.KeyTab)
	l.key(input.KeyEnter)

	assert.Equal(t, []input.Key{input.KeyTab, input.KeyEnter}, h.keys)
	assert.True(t, l.doc.Focused(a), "the focus stays")
	assert.Empty(t, l.clicks, "nothing is pressed")
}

// Enter not prevented presses the button, and the key keysHeard first goes
// on as no KeyPressed.
func TestAKeyHeardFirstIsNoKeyPressed(t *testing.T) {
	h := &keysHeard{}
	a := ui.Button(ui.Text("A"))
	l := keysFirstDoc(t, h, a)
	l.doc.Focus(a)
	l.frames(1)
	var pressed world.Reader[ui.KeyPressed]
	pressed.Read(l.w)

	l.key(input.KeyEnter)
	l.key(input.KeyA)

	assert.Equal(t, []input.Key{input.KeyEnter, input.KeyA}, h.keys, "each once")
	assert.Equal(t, []*ui.Node{a}, l.clicks)
	assert.Zero(t, pressed.Count(l.w))
}

// Escape on a modal dialog's control is keysHeard first: prevented, it
// closes nothing, as a page's keydown prevented keeps its close request.
func TestAPreventedEscapeKeepsAModalOpen(t *testing.T) {
	h := &keysHeard{prevent: map[input.Key]bool{input.KeyEscape: true}}
	dlg := ui.Dialog(ui.Button(ui.Text("OK")))
	l := keysFirstDoc(t, h, dlg)
	l.doc.ShowModal(dlg)
	l.frames(2)

	l.key(input.KeyEscape)

	assert.Equal(t, []input.Key{input.KeyEscape}, h.keys)
	assert.True(t, l.doc.Open(dlg))
	assert.Empty(t, l.closed)
}

// With nothing focused the body hears the keys first.
func TestWithNothingFocusedTheBodyHearsTheKeysFirst(t *testing.T) {
	h := &keysHeard{}
	l := keysFirstDoc(t, h, ui.P(ui.Text("Page")))

	l.key(input.KeyDown)

	assert.Equal(t, []input.Key{input.KeyDown}, h.keys)
}

// Without KeysFirst a Document's OnKey hears only the keys ui leaves.
func TestWithoutKeysFirstTabIsTheFocusMoveAlone(t *testing.T) {
	h := &keysHeard{}
	a := ui.Button(ui.Text("A"))
	b := ui.Button(ui.Text("B"))
	l := liveDoc(t, a, b)
	h.handler().Apply(l.doc.Body())
	l.doc.Focus(a)
	l.frames(1)

	l.key(input.KeyTab)

	require.True(t, l.doc.Focused(b))
	assert.Empty(t, h.keys)
}
