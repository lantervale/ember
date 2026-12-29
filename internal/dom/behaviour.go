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
	// EditLine holds a line of text the user edits.
	EditLine
	// EditText holds text of several lines the user edits.
	EditText
	// OpensModal is closed until the program opens it, over the page, which
	// it holds the focus and the pointer from while it is modal.
	OpensModal
	// Choice offers the options inside it, in a list that opens or as rows.
	Choice
	// Offered is what a choice above it offers: an option of its list.
	Offered
	// Disclosure shows what is inside it only while it is open.
	Disclosure
	// Discloser opens and closes the disclosure it is a child of.
	Discloser
	// ShowsProgress says how far something is, out of its max.
	ShowsProgress
	// ShowsPicture shows the picture its src names in place of its children.
	ShowsPicture
	behaviourCount
)

//nolint:gochecknoglobals // lookup table
var behaviourNames = [behaviourCount]string{
	Press:         "press",
	Check:         "check",
	Range:         "range",
	Labels:        "label",
	EditLine:      "edit-line",
	EditText:      "edit-text",
	OpensModal:    "modal",
	Choice:        "choice",
	Offered:       "option",
	Disclosure:    "disclosure",
	Discloser:     "discloser",
	ShowsProgress: "progress",
	ShowsPicture:  "picture",
}

// String is the behaviour's name, "" for none.
func (b Behaviour) String() string { return behaviourNames[b] }

// EditsText reports whether an element of b holds text the user edits, on
// one line or several.
func (b Behaviour) EditsText() bool { return b == EditLine || b == EditText }

// tagBehaviours is the behaviour each tag asks for, an input's being its
// type's (inputBehaviours): the one place that maps a tag to what it does.
//
//nolint:gochecknoglobals // lookup table
var tagBehaviours = [tagCount]Behaviour{
	Button:   Press,
	Label:    Labels,
	Textarea: EditText,
	Dialog:   OpensModal,
	Select:   Choice,
	Option:   Offered,
	Details:  Disclosure,
	Summary:  Discloser,
	Progress: ShowsProgress,
	Img:      ShowsPicture,
}

// inputBehaviours is the behaviour each type of input asks for. A type
// that isn't here is a line of text, as HTML reads one it doesn't know;
// those of no behaviour have a control only an input has.
//
//nolint:gochecknoglobals // lookup table
var inputBehaviours = map[string]Behaviour{
	"button":         Press,
	"submit":         Press,
	"reset":          Press,
	"checkbox":       Check,
	"range":          Range,
	"color":          NoBehaviour,
	"date":           NoBehaviour,
	"datetime-local": NoBehaviour,
	"file":           NoBehaviour,
	"hidden":         NoBehaviour,
	"image":          NoBehaviour,
	"month":          NoBehaviour,
	"radio":          NoBehaviour,
	"time":           NoBehaviour,
	"week":           NoBehaviour,
}

// BehaviourOf is what n does: what it was given (SetBehaviour), else what
// its tag asks for.
func BehaviourOf(n *Node) Behaviour {
	if n.behaviour != NoBehaviour {
		return n.behaviour
	}
	if n.tag == Input {
		return inputBehaviour(n)
	}

	return tagBehaviours[n.tag]
}

// inputBehaviour is what the input n does, by its type.
func inputBehaviour(n *Node) Behaviour {
	kind, _ := n.Attr("type")
	b, known := inputBehaviours[strings.ToLower(kind)]
	if !known {
		return EditLine
	}

	return b
}

// SetBehaviour gives n a behaviour, in place of its tag's.
func SetBehaviour(n *Node, b Behaviour) {
	if n.behaviour == b {
		return
	}

	n.behaviour = b
	n.changed(Behaves)
	n.mark(DirtyStyle | DirtyTree | DirtyLayout)
}

// ClosedModal reports an element given a dialog's behaviour, no dialog of HTML, that is
// closed: the engine hides it, where a page may show a closed dialog. One shown as a popover
// is not closed.
func ClosedModal(n *Node) bool {
	if BehaviourOf(n) != OpensModal || TagOf(n) == Dialog || StateOf(n).Has(PopoverOpen) {
		return false
	}
	_, open := n.Attr("open")

	return !open
}
