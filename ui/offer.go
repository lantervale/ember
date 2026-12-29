package ui

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

// offer is what a select offered as it was last looked at: its options, the node of each and
// whether its selected attribute marks it.
type offer struct {
	// at is the revision of the trees then.
	at      uint64
	options []control.Option
	groups  []control.Group
	nodes   []*Node
	marked  []bool
}

// stands reports whether the select n still offers o.
func (o *offer) stands(n *Node) bool {
	option, group, same := 0, 0, true
	dom.WalkOptions(n, func(node, of *Node) {
		switch {
		case !same:
		case node == nil:
			same = group < len(o.groups) && o.holdsGroup(group, of, option)
			group++
		default:
			same = option < len(o.nodes) && o.holdsOption(option, node, of, group)
			option++
		}
	})

	return same && option == len(o.nodes) && group == len(o.groups)
}

func (o *offer) holdsGroup(at int, group *Node, before int) bool {
	known := o.groups[at]
	label, _ := group.Attr("label")

	return known.Label == label && known.Disabled == has(group, "disabled") && known.At == before
}

// holdsOption reports whether the option at a place of o is node, in the last of so many groups
// where of is one.
func (o *offer) holdsOption(at int, node, of *Node, groups int) bool {
	known := o.options[at]
	in, off := 0, false
	if of != nil {
		in, off = groups, has(of, "disabled")
	}
	value, valued := node.Attr("value")

	return o.nodes[at] == node && known.Group == in && known.Disabled == (off || has(node, "disabled")) &&
		known.Value == value && known.Valued == valued && o.marked[at] == has(node, "selected") &&
		labelled(node, known.Label)
}

// labelled reports whether the text of the option n is label: most hold one text alone, which
// is there to be compared.
func labelled(n *Node, label string) bool {
	first := dom.FirstChild(n)
	if first != nil && first.IsText() && dom.NextSibling(first) == nil {
		return first.Text() == label
	}

	return n.Text() == label
}

// places answers where each node was in o, -1 for none, asked of the nodes of a later offer in
// their order: most are where the one before them leads to.
func (o *offer) places() func(node *Node) int {
	next, inStep := 0, true
	var all map[*Node]int

	return func(node *Node) int {
		if next < len(o.nodes) && o.nodes[next] == node {
			next++
			return next - 1
		}
		if inStep && next == len(o.nodes) {
			return -1
		}

		inStep = false
		if all == nil {
			all = make(map[*Node]int, len(o.nodes))
			for at, known := range o.nodes {
				all[known] = at
			}
		}
		at, known := all[node]
		if !known {
			return -1
		}
		next = at + 1

		return at
	}
}

// followOffer has s, the machine of the select n, offer the options n holds now. What is chosen
// stays with its option, as in a browser, wherever that moves to.
func (d *Document) followOffer(n *Node, s *control.Select) {
	data := dom.Data(n)
	was, _ := data.Offer().(*offer)
	if was != nil && was.at == dom.Revision() {
		return
	}

	if was == nil {
		data.SetOffer(offerOf(n))
		return
	}

	s.SetListBox(dom.ListBox(n), has(n, "multiple"), dom.ListBoxRows(n))
	if was.stands(n) {
		was.at = dom.Revision()
		return
	}
	now := offerOf(n)
	data.SetOffer(now)

	chosen := now.chosenSince(was, n, s)
	highlight, active := now.moved(was, s.Highlight), now.moved(was, s.Active)
	s.Options, s.Groups = slices.Clone(now.options), slices.Clone(now.groups)
	s.SetPicked(chosen...)
	if s.Open && highlight >= 0 {
		s.Highlight = highlight
	}
	if s.ListBox && active >= 0 {
		s.Active, s.Anchor = active, active
	}
}

// moved is where the option at place of was is now, -1 for one that is gone.
func (o *offer) moved(was *offer, place int) int {
	if place < 0 || place >= len(was.nodes) {
		return -1
	}

	return slices.Index(o.nodes, was.nodes[place])
}

// chosenSince are the options chosen of o, by their places: those that s had chosen of was, and
// those marked since, which take the place of the others where one alone is chosen. A pop-up
// list left without a choice chooses its first enabled option, but one that had none, as a
// script may leave it, keeps none while its options are the same ones.
func (o *offer) chosenSince(was *offer, n *Node, s *control.Select) []int {
	picked := pickedOf(s)
	byMarks := slices.Equal(picked, was.markedOf(s.Multiple))
	leftWithNone := len(picked) == 0 && slices.Equal(o.nodes, was.nodes)
	placeBefore := was.places()
	var chosen, marked []int
	for at, node := range o.nodes {
		before := placeBefore(node)
		fresh := o.marked[at] && (before < 0 || !was.marked[before])
		unmarked := byMarks && before >= 0 && was.marked[before] && !o.marked[at]
		switch {
		case fresh:
			chosen, marked = append(chosen, at), append(marked, at)
		case before >= 0 && s.Picked(before) && !unmarked:
			chosen = append(chosen, at)
		}
	}

	switch {
	case !s.Multiple && len(marked) > 0:
		return marked[len(marked)-1:]
	case len(chosen) == 0 && !leftWithNone && !s.ListBox && !has(n, "placeholder"):
		return o.firstEnabled()
	default:
		return chosen
	}
}

func pickedOf(s *control.Select) []int {
	var picked []int
	for at := range s.Options {
		if s.Picked(at) {
			picked = append(picked, at)
		}
	}

	return picked
}

// markedOf are the options that o's marks choose, the last alone without several.
func (o *offer) markedOf(several bool) []int {
	var marked []int
	for at, on := range o.marked {
		if on {
			marked = append(marked, at)
		}
	}
	if !several && len(marked) > 1 {
		return marked[len(marked)-1:]
	}

	return marked
}

func (o *offer) firstEnabled() []int {
	at := slices.IndexFunc(o.options, func(option control.Option) bool { return !option.Disabled })
	if at < 0 {
		return nil
	}

	return []int{at}
}
