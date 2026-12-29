package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// The page is numbered whole (count), and only when something that numbers came, went, or is
// styled otherwise in what the numbering reads. Of most changes of a page nothing is: a word, a
// menu, a width.

// numbered has the page numbered again where the element n, styled as old until now, nil for a
// new one, takes part in that otherwise than before.
func (r *restyler) numbered(n *dom.Node, data *dom.Pipeline, old *computed.Computed) {
	if takesPart(n, data) {
		dom.Number(n)
	}
	if !dom.Numbering(n) {
		return
	}

	r.recount = r.recount || old == nil || !numbersAlike(old, data.Style)
}

// takesPart reports whether the element n takes part in the numbering of the page: a list, an
// item, a counter, or a box of generated content that does. So does what opens a details, a
// summary or an element made to act as one: the first of them is drawn first.
func takesPart(n *dom.Node, data *dom.Pipeline) bool {
	if isList(dom.TagOf(n)) || dom.BehaviourOf(n) == dom.Discloser || numbersAsBox(data.Style) {
		return true
	}

	return data.Before != nil && numbersAsBox(dom.Data(data.Before).Style) ||
		data.After != nil && numbersAsBox(dom.Data(data.After).Style)
}

// numbersAsBox reports whether a box of style st numbers something, or shows a number or a
// quote.
func numbersAsBox(st *computed.Computed) bool {
	return st.ListItem || st.Content.Dynamic() ||
		len(st.CounterReset)+len(st.CounterIncrement)+len(st.CounterSet) > 0
}

// numbersAlike reports whether all that the numbering reads of an element's style is the same
// in a and b.
func numbersAlike(a, b *computed.Computed) bool {
	hides := func(st *computed.Computed) bool { return st.Display == computed.DisplayNone }

	return hides(a) == hides(b) &&
		containsStyle(a) == containsStyle(b) &&
		a.ListItem == b.ListItem && a.ListStyle == b.ListStyle && a.ListName == b.ListName &&
		slices.Equal(a.CounterReset, b.CounterReset) &&
		slices.Equal(a.CounterIncrement, b.CounterIncrement) &&
		slices.Equal(a.CounterSet, b.CounterSet)
}
