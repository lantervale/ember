package ui

import (
	"slices"
	"unicode"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/world"
)

// KeysFirst has OnKey hear every key pressed or repeated on the focused
// element, else the open modal dialog, else the body, before ui acts on it, as a
// page's keydown comes before the browser's own action: a focus move by
// Tab or the arrows, an activation by Enter or Space, Back by Escape.
// e.PreventDefault() keeps ui from acting on the key. Text fields always
// do so (decision 0142). Those keys emit no KeyPressed. The modifiers are
// heard as they go down too.
func KeysFirst() DocumentOption { return func(d *Document) { d.keysFirst = true } }

// heardFirst hands the keys pressed this frame to n's OnKey handlers
// before ui acts on them, when d hears keys first. Each key told is taken,
// so it goes on as no KeyPressed; it returns those a handler prevented, and
// the text left without what they typed.
func (d *Document) heardFirst(
	c *twod.Canvas,
	f inputfeed.Feed,
	in *input.State,
	n *Node,
	taken *keySet,
) (keySet, []rune) {
	var prevented keySet
	typed := in.Text()
	if !d.keysFirst || c == nil || c.World() == nil {
		return prevented, typed
	}
	n = d.keysGoTo(n)
	if n == nil || !d.heardKeys(n, EventKey) {
		return prevented, typed
	}

	return d.tellStrokes(c.World(), f, n, typed, func(k input.Key) bool {
		taken.add(k)

		return true
	})
}

// stroke is a key that went down, or is repeated, and the character it typed: text is its place
// in what was typed this frame, -1 for none.
type stroke struct {
	key  input.Key
	text int
}

// strokesOf are the keys pressed or repeated this frame: the modifiers, then those that typed, in
// the order of their characters, then the others. A slow frame may hold several characters: each
// goes with the key that is named after it, else with the next one that types.
func strokesOf(f inputfeed.Feed, typed []rune) []stroke {
	var modifiers, typing, others []input.Key
	for k := input.Key(0); k <= input.KeyMenu; k++ {
		switch {
		case !f.RawPressed(int(k)) && !f.RawRepeated(int(k)):
		case modifier(k):
			modifiers = append(modifiers, k)
		case types(k):
			typing = append(typing, k)
		default:
			others = append(others, k)
		}
	}

	strokes := make([]stroke, 0, len(modifiers)+len(typing)+len(others)+len(typed))
	for _, k := range modifiers {
		strokes = append(strokes, stroke{k, -1})
	}
	strokes = append(strokes, typedBy(typing, typed)...)
	for _, k := range others {
		strokes = append(strokes, stroke{k, -1})
	}

	return strokes
}

// typedBy are the strokes of the keys typing, which typed the characters typed: one each, or
// several of a key that went down more than once in the frame.
func typedBy(typing []input.Key, typed []rune) []stroke {
	if len(typing) == 0 {
		return nil
	}

	var strokes []stroke
	left := slices.Clone(typing)
	for at, character := range typed {
		k := keyTyping(character, left, typing)
		if used := slices.Index(left, k); used >= 0 {
			left = slices.Delete(left, used, used+1)
		}
		strokes = append(strokes, stroke{k, at})
	}
	for _, k := range left {
		strokes = append(strokes, stroke{k, -1})
	}

	return strokes
}

// keyTyping is the key of typing that typed the character: the one named after it, else the first
// of those left that typed nothing yet, else the last.
func keyTyping(character rune, left, typing []input.Key) input.Key {
	named := input.Key(unicode.ToUpper(character))
	switch {
	case slices.Contains(typing, named):
		return named
	case len(left) > 0:
		return left[0]
	default:
		return typing[len(typing)-1]
	}
}

// types reports whether k types a character.
func types(k input.Key) bool {
	return k < input.KeyEscape || k >= input.KeyPad0 && k <= input.KeyPadEqual && k != input.KeyPadEnter
}

// tellStrokes tells the OnKey callbacks of n each key pressed this frame, and goes on while told,
// which hears of each but the modifiers once they did, says so. It returns the keys that a
// callback prevented, and what was typed without the characters of those.
func (d *Document) tellStrokes(
	w *world.World,
	f inputfeed.Feed,
	n *Node,
	typed []rune,
	told func(k input.Key) bool,
) (keySet, []rune) {
	var prevented keySet
	var refused []int
	for _, s := range strokesOf(f, typed) {
		if modifier(s.key) {
			if d.keysFirst {
				d.dispatch(w, d.keyPressed(f, n, s.key, ""))
			}
			continue
		}

		text := ""
		if s.text >= 0 {
			text = string(typed[s.text])
		}
		if d.dispatch(w, d.keyPressed(f, n, s.key, text)) {
			prevented.add(s.key)
			refused = append(refused, s.text)
		}
		if !told(s.key) {
			break
		}
	}
	if len(refused) == 0 {
		return prevented, typed
	}

	var kept []rune
	for at, character := range typed {
		if !slices.Contains(refused, at) {
			kept = append(kept, character)
		}
	}

	return prevented, kept
}

// keysGoTo is where a key goes with n focused, nil for nothing: n, else the open modal dialog,
// else the body.
func (d *Document) keysGoTo(n *Node) *Node {
	switch {
	case n != nil:
		return n
	case len(d.modals) > 0:
		return d.modals[len(d.modals)-1]
	default:
		return d.unfocused()
	}
}

// keyReleased is a key let go of with Node focused, as KeyPressed is one pressed: the callbacks
// alone are told, and no World event.
type keyReleased struct {
	Node    *Node
	Key     input.Key
	Command bool
	Shift   bool
	Alt     bool
	Control bool
	Super   bool
}

// keysUp tells the OnKeyUp callbacks of the keys let go of this frame, n focused, and has Space
// click what it went down on, unless one prevented it.
func (d *Document) keysUp(c *twod.Canvas, f inputfeed.Feed, n *Node) {
	if !f.Changed() {
		return
	}
	n = d.keysGoTo(n)
	hears := n != nil && c != nil && c.World() != nil && d.heardKeys(n, EventKeyUp)

	for k := input.Key(0); k <= input.KeyMenu; k++ {
		if !f.RawReleased(int(k)) {
			continue
		}
		prevented := hears && d.dispatch(c.World(), releaseOf(d.keyPressed(f, n, k, "")))
		if k == input.KeySpace {
			d.spaceUp(prevented)
		}
	}
}

func releaseOf(e KeyPressed) keyReleased {
	return keyReleased{
		Node:    e.Node,
		Key:     e.Key,
		Command: e.Command,
		Shift:   e.Shift,
		Alt:     e.Alt,
		Control: e.Control,
		Super:   e.Super,
	}
}

// spaceDown has Space hold n down, in a page for browsers, where it clicks as it comes up. It
// reports whether n is one that it clicks.
func (d *Document) spaceDown(n *Node) bool {
	if !presses(n) && !checks(n) && !toggles(n) && !d.radioInput(n) {
		return false
	}
	d.spaced = ancestry(d.spaced[:0], n)

	return true
}

// spaceUp clicks what Space holds down, where it still has the focus and no callback prevented it.
func (d *Document) spaceUp(prevented bool) {
	d.forgetSpace()
	if len(d.spaced) == 0 {
		return
	}
	n := d.spaced[0]
	d.spaced = d.spaced[:0]
	if !prevented {
		d.intent(n, d.machine(n), control.Activate)
	}
}

// forgetSpace lets go of what Space holds down once the focus left it, for another element, out of
// the page or with the window: it is not clicked then, though the focus came back.
func (d *Document) forgetSpace() {
	if len(d.spaced) > 0 && (d.focused() != d.spaced[0] || !d.keyed() || d.inactive) {
		d.spaced = d.spaced[:0]
	}
}
