package control

import "slices"

// composing is text an input method has not finished: a field draws it in place of its
// selection, and its value has none of it. from and to are the part being converted.
type composing struct {
	text     []rune
	from, to int
}

// Compose shows text as being composed, the part from up to to being converted, and
// reports whether that changes what the field shows; no text ends it. A read-only field
// composes nothing.
func (t *Text) Compose(text string, from, to int) bool {
	next := composing{
		text: []rune(text),
		from: from,
		to:   to,
	}
	if t.Editor.ReadOnly || text == "" {
		next = composing{}
	}
	if slices.Equal(next.text, t.composing.text) && next.from == t.composing.from && next.to == t.composing.to {
		return false
	}
	t.composing = next

	return true
}

// Composes reports whether the field shows text being composed.
func (t *Text) Composes() bool { return len(t.composing.text) > 0 }

// TakeComposed ends the composition and returns what it held.
func (t *Text) TakeComposed() string {
	text := string(t.composing.text)
	t.composing = composing{}

	return text
}

// Drawn is the text the field draws: its value, with what is composed in place of its
// selection.
func (t *Text) Drawn() []rune {
	value := t.Editor.Runes()
	if !t.Composes() {
		return value
	}
	from, to := t.Editor.Selection()

	return slices.Concat(value[:from], t.composing.text, value[to:])
}

// Blank reports whether the field draws no text of its own, where its placeholder shows.
func (t *Text) Blank() bool { return t.Empty() && !t.Composes() }

// Caret is where the caret stands in Drawn.
func (t *Text) Caret() int {
	if !t.Composes() {
		return t.Editor.Caret()
	}
	from, _ := t.Editor.Selection()

	return from + t.composing.to
}

// Selection is what Drawn shows selected, nothing while a composition stands for it.
func (t *Text) Selection() (int, int) {
	if !t.Composes() {
		return t.Editor.Selection()
	}
	caret := t.Caret()

	return caret, caret
}

// Composed is where Drawn holds what is composed, and the part of it being converted.
func (t *Text) Composed() (whole, converted [2]int) {
	from, _ := t.Editor.Selection()
	whole = [2]int{from, from + len(t.composing.text)}
	converted = [2]int{from + t.composing.from, from + t.composing.to}

	return whole, converted
}
