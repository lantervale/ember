package input

import (
	"unicode/utf8"

	"github.com/lantervale/ember/geom"
)

// Composition is text an input method has not finished: kana before they become kanji, or
// an accent waiting for its letter. From and To are the part it is converting, counted in
// characters of Text; its caret where they are equal.
type Composition struct {
	Text     string
	From, To int
}

// Composition is the text being composed, for a text field to show at its caret and leave
// out of its value; the zero Composition when there is none. The finished text comes
// through Text, as the composition goes.
func (s *State) Composition() Composition { return s.composition }

// SetComposition changes the text being composed, seen from the next frame; the zero
// Composition ends it.
func (s *State) SetComposition(c Composition) { s.liveComposition = c.within() }

// within is c with its part inside its text, in order.
func (c Composition) within() Composition {
	length := utf8.RuneCountInString(c.Text)
	from := min(max(c.From, 0), length)
	to := min(max(c.To, 0), length)

	return Composition{
		Text: c.Text,
		From: min(from, to),
		To:   max(from, to),
	}
}

// beginComposition shows the frame what is composed and where text is written.
func (s *State) beginComposition() {
	s.prevComposition, s.composition = s.composition, s.liveComposition
	s.textCaret, s.nextTextCaret = s.nextTextCaret, textCaret{}
}

func (s *State) compositionChanged() bool { return s.composition != s.prevComposition }

// textCaret is where the text field with the keyboard has its caret, if there is one.
type textCaret struct {
	at      geom.Rect
	writing bool
}

func (f feed) SetTextCaret(caret geom.Rect) {
	said := textCaret{
		at:      caret,
		writing: true,
	}
	f.s.textCaret, f.s.nextTextCaret = said, said
}

func (f feed) TextCaret() (geom.Rect, bool) { return f.s.textCaret.at, f.s.textCaret.writing }

func (f feed) DropComposition() {
	if f.s.liveComposition == (Composition{}) {
		return
	}

	f.s.composition = Composition{}
	f.s.liveComposition = Composition{}
	f.s.compositionDropped = true
}

func (f feed) CompositionDropped() bool {
	dropped := f.s.compositionDropped
	f.s.compositionDropped = false

	return dropped
}
