package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// askedBelow is what the styles of a node's children asked of it (rules.OfParent), with
// what it answered. When an answer turns, its children are styled again (turnedBelow), so a
// change none of them asks about costs them nothing.
type askedBelow struct {
	answers []parentAnswer
}

type parentAnswer struct {
	asked *rules.ParentCondition
	holds bool
}

func askedBelowOf(n *dom.Node) *askedBelow {
	asked, _ := dom.Data(n).AskedBelow().(*askedBelow)

	return asked
}

// holdsOn reports whether n is what c asks, and has its parent remember what it is asked.
func holdsOn(n *dom.Node, c rules.Condition) bool {
	if !c.HoldsAlone(n) {
		return false
	}
	for _, asked := range c.Parents {
		if !parentHolds(dom.ParentOf(n), asked) {
			return false
		}
	}

	return true
}

func parentHolds(parent *dom.Node, asked *rules.ParentCondition) bool {
	if parent == nil {
		return false
	}
	holds := holdsOn(parent, asked.Condition)
	rememberAsked(parent, asked, holds)

	return holds
}

// rememberAsked keeps the first answer to what is asked: the children styled by it are
// still to be told when it turns, whoever asks in between.
func rememberAsked(parent *dom.Node, asked *rules.ParentCondition, holds bool) {
	kept := askedBelowOf(parent)
	if kept == nil {
		kept = &askedBelow{}
		dom.Data(parent).SetAskedBelow(kept)
	}
	known := slices.ContainsFunc(kept.answers, func(a parentAnswer) bool { return a.asked.Same(asked) })
	if known {
		return
	}

	kept.answers = append(kept.answers, parentAnswer{
		asked: asked,
		holds: holds,
	})
}

// turnedBelow reports whether n now answers otherwise to something its children asked,
// and forgets the answers then, for its children to ask again. It asks only an n marked
// dirty for its state, its attributes or its place, or one that force has styled again: no
// other can answer otherwise, and each frame goes by all the rows of a long table.
func turnedBelow(n *dom.Node, dirty dom.Dirty, force bool) bool {
	if !force && dirty&(dom.DirtyStyle|dom.DirtyTree|dom.DirtyState) == 0 {
		return false
	}

	kept := askedBelowOf(n)
	if kept == nil {
		return false
	}
	turned := slices.ContainsFunc(kept.answers, func(a parentAnswer) bool {
		return holdsOn(n, a.asked.Condition) != a.holds
	})
	if turned {
		clear(kept.answers)
		kept.answers = kept.answers[:0]
	}

	return turned
}
