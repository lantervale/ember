package ui

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// kana is にほん being composed, its caret at its end.
func kana() input.Composition { return input.Composition{Text: "にほん", From: 3, To: 3} }

// composes has the input method show c.
func composes(w *world.World, in *input.State, c input.Composition) {
	in.SetComposition(c)
	w.RunFrames(1)
}

// finish ends the composition as text, as an input method does.
func finish(w *world.World, in *input.State, text string) {
	in.SetComposition(input.Composition{})
	for _, r := range text {
		in.AddText(r)
	}
	w.RunFrames(1)
}

// drawnText is what field shows.
func drawnText(field *Node) string { return dom.Data(field).Shadow().Text() }

// tellings are what the frames to come tell of field.
func tellings(w *world.World) *[]string {
	var told []string
	w.AddSystems(&teller{told: &told})

	return &told
}

type teller struct {
	told    *[]string
	edited  world.Reader[Edited]
	changed world.Reader[Changed]
}

func (s *teller) Phase() world.Phase { return world.Update }
func (s *teller) Priority() int      { return -100 }

func (s *teller) Update(f world.Frame) {
	for range s.edited.Read(f.World) {
		*s.told = append(*s.told, "edited")
	}
	for range s.changed.Read(f.World) {
		*s.told = append(*s.told, "changed")
	}
}

func TestAFieldShowsWhatIsComposedAtItsCaret(t *testing.T) {
	cases := map[string]*Node{
		"an input":    Input(Value("ab")),
		"a text area": Textarea(Text("ab")),
	}
	for name, field := range cases {
		t.Run(name, func(t *testing.T) {
			d, w, in := typed(t, field)
			told := tellings(w)
			d.SetSelectionRange(field, 1, 1)

			composes(w, in, kana())

			assert.Equal(t, "aにほんb", drawnText(field))
			assert.Equal(t, "ab", d.Value(field), "it is no part of the value")

			finish(w, in, "日本")
			w.RunFrames(1)

			assert.Equal(t, "a日本b", drawnText(field))
			assert.Equal(t, "a日本b", d.Value(field))
			assert.NotContains(t, *told, "changed")
			assert.Contains(t, *told, "edited")
		})
	}
}

func TestACompositionStandsForTheSelection(t *testing.T) {
	field := Input(Value("one two"))
	d, w, in := typed(t, field)
	d.SetSelectionRange(field, 4, 7)

	composes(w, in, kana())
	assert.Equal(t, "one にほん", drawnText(field))

	finish(w, in, "日本")
	assert.Equal(t, "one 日本", d.Value(field))
}

func TestACompositionGivenUpTakesTheSelectionItStoodFor(t *testing.T) {
	field := Input(Value("one two"))
	d, w, in := typed(t, field)
	d.SetSelectionRange(field, 4, 7)
	composes(w, in, kana())
	require.Equal(t, "one two", d.Value(field))

	composes(w, in, input.Composition{})

	assert.Equal(t, "one ", d.Value(field))
	assert.Equal(t, "one ", drawnText(field))
}

func TestTheCaretStandsInTheComposition(t *testing.T) {
	field := Input(Value("ab"))
	d, w, in := typed(t, field)
	d.SetSelectionRange(field, 1, 1)
	field1 := textOf(d.machine(field))
	before := field1.Layout.X(field1.Caret())

	composes(w, in, input.Composition{Text: "にほん", From: 2, To: 2})

	assert.Equal(t, 3, field1.Caret())
	assert.Greater(t, field1.Layout.X(field1.Caret()), before+10, "past the two kana before it")
}

func TestThePlaceholderGivesWayToAComposition(t *testing.T) {
	field := Input(Placeholder("Name"))
	d, w, in := typed(t, field)
	require.True(t, dom.StateOf(field).Has(dom.PlaceholderShown))

	composes(w, in, kana())
	w.RunFrames(1)

	assert.Equal(t, "にほん", drawnText(field))
	assert.False(t, dom.StateOf(field).Has(dom.PlaceholderShown))
	assert.Empty(t, d.Value(field))

	composes(w, in, input.Composition{})
	w.RunFrames(1)
	assert.Equal(t, "Name", drawnText(field))
}

func TestAPasswordHidesWhatIsComposed(t *testing.T) {
	field := Input(Type("password"), Value("ab"))
	_, w, in := typed(t, field)

	composes(w, in, kana())

	assert.Equal(t, "•••••", drawnText(field))
}

func TestAReadOnlyFieldShowsNoComposition(t *testing.T) {
	field := Input(Value("ab"), Attr("readonly", ""))
	_, w, in := typed(t, field)

	composes(w, in, kana())

	assert.Equal(t, "ab", drawnText(field))
	_, writing := inputfeed.Of(in).TextCaret()
	assert.False(t, writing)
}

func TestKeysAreTheInputMethodsWhileItComposes(t *testing.T) {
	field := Input(Value("ab"))
	d, w, in := typed(t, field)
	composes(w, in, kana())

	hit(w, in, input.KeyBackspace)
	hit(w, in, input.KeyTab)
	hit(w, in, input.KeyEscape)

	assert.Equal(t, "ab", d.Value(field))
	assert.Same(t, field, d.focused())
	assert.Equal(t, "abにほん", drawnText(field))
}

func TestAFieldLeftKeepsWhatWasComposed(t *testing.T) {
	field := Input(Value("ab"))
	other := Input()
	d, w, in := typed(t, field)
	d.Body().Append(other)
	w.RunFrames(1)
	told := tellings(w)
	composes(w, in, kana())

	d.Focus(other)
	w.RunFrames(2)

	assert.Equal(t, "abにほん", d.Value(field))
	assert.Empty(t, d.Value(other))
	assert.Empty(t, drawnText(other), "it does not go on there")
	assert.Zero(t, in.Composition())
	assert.True(t, inputfeed.Of(in).CompositionDropped(), "the input method is told")
	assert.Equal(t, []string{"edited", "changed"}, *told)
}

func TestAPressInTheFieldKeepsWhatWasComposed(t *testing.T) {
	field := Input(Value("ab"))
	d, w, in := typed(t, field)
	composes(w, in, kana())
	box := d.BorderBox(field)

	in.SetMouse(geom.V2(box.X+3, box.Center().Y))
	w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, true)
	w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, false)
	w.RunFrames(1)

	assert.Equal(t, "abにほん", d.Value(field))
	assert.Zero(t, in.Composition())
	from, to := d.SelectionRange(field)
	assert.Equal(t, [2]int{0, 0}, [2]int{from, to}, "the caret goes where the press fell")
}

func TestAValueTheProgramSetsEndsTheComposition(t *testing.T) {
	field := Input(Value("ab"))
	d, w, in := typed(t, field)
	composes(w, in, kana())

	d.SetValue(field, "new")
	w.RunFrames(2)

	assert.Equal(t, "new", d.Value(field))
	assert.Equal(t, "new", drawnText(field))
	assert.Zero(t, in.Composition())
}

// TestAPagesWriteUnderTypingEndsTheCompositionWhereItChangesTheText writes to a field of a page for
// browsers, where the reader typed a letter and composes the next.
func TestAPagesWriteUnderTypingEndsTheCompositionWhereItChangesTheText(t *testing.T) {
	for written, goesOn := range map[string]bool{"abc": true, "new": false} {
		field := Input(Value("ab"))
		d, w, in := typed(t, field)
		d.browserSheets, d.scrollingViewport = true, true
		in.AddText('c')
		w.RunFrames(1)
		composes(w, in, kana())

		d.SetValue(field, written)
		w.RunFrames(1)

		assert.Equal(t, written, d.Value(field))
		assert.Equal(t, goesOn, in.Composition().Text != "", "it goes on")
	}
}

func TestTheWindowIsToldWhereTheCaretIs(t *testing.T) {
	field := Input(Value("ab"))
	d, w, in := typed(t, field)
	d.SetZoom(2)
	w.RunFrames(2)

	at, writing := inputfeed.Of(in).TextCaret()
	require.True(t, writing)
	box := d.toWindow(d.BorderBox(field))
	assert.True(t, box.Contains(at.Center()), "%v in %v", at, box)

	composes(w, in, kana())
	moved, _ := inputfeed.Of(in).TextCaret()
	assert.Greater(t, moved.X, at.X+20, "it goes with the composition")
	assert.InDelta(t, at.Y, moved.Y, 2)

	d.Blur()
	w.RunFrames(3)
	_, writing = inputfeed.Of(in).TextCaret()
	assert.False(t, writing)
}
