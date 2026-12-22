package dom

import "strings"

// Behaviour is what an element does, whatever its tag: the control behind
// it, the focus, keys and clicks it takes (decision 0300). How it looks is
// its tag's and its style's.
type Behaviour uint8

const (
	// NoBehaviour is an element that does nothing of its own.
	NoBehaviour Behaviour = iota
	// Press is clicked by the pointer, the keys, a pad or automation.
	Press
	// Check is checked and unchecked by a click, the keys or automation.
	Check
	// Range holds a number between two bounds, dragged, stepped or set.
	Range
	// Labels passes its click to the control it names, and names it.
	Labels
	behaviourCount
)

//nolint:gochecknoglobals // lookup table
var behaviourNames = [behaviourCount]string{
	Press:  "press",
	Check:  "check",
	Range:  "range",
	Labels: "label",
}

// String is the behaviour's name, "" for none.
func (b Behaviour) String() string { return behaviourNames[b] }

// tagBehaviours is the behaviour each tag asks for, an input's being its
// type's (inputBehaviours): the one place that maps a tag to what it does.
//
//nolint:gochecknoglobals // lookup table
var tagBehaviours = [tagCount]Behaviour{
	Button: Press,
	Label:  Labels,
}

//nolint:gochecknoglobals // lookup table
var inputBehaviours = map[string]Behaviour{
	"button":   Press,
	"submit":   Press,
	"reset":    Press,
	"checkbox": Check,
	"range":    Range,
}

// Behaviour is what n does: what it was given (SetBehaviour), else what
// its tag asks for.
func (n *Node) Behaviour() Behaviour {
	if n.behaviour != NoBehaviour {
		return n.behaviour
	}
	if n.tag == Input {
		kind, _ := n.Attr("type")

		return inputBehaviours[strings.ToLower(kind)]
	}

	return tagBehaviours[n.tag]
}

// SetBehaviour gives n a behaviour, in place of its tag's.
func (n *Node) SetBehaviour(b Behaviour) {
	if n.behaviour == b {
		return
	}

	n.behaviour = b
	n.mark(DirtyStyle | DirtyTree | DirtyLayout)
}
