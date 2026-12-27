package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// keys are the ids, classes and tags of compounds: a key of an element
// is one it has.
type keys struct {
	ids, classes map[string]bool
	tags         map[dom.Tag]bool
}

// add keys c by its first id, else its first class, else its tag, as the
// sheets' buckets do, and reports whether c has one.
func (k *keys) add(c selectors.Compound) bool {
	switch {
	case len(c.IDs()) > 0:
		if k.ids == nil {
			k.ids = map[string]bool{}
		}
		k.ids[c.IDs()[0]] = true
	case len(c.Classes()) > 0:
		if k.classes == nil {
			k.classes = map[string]bool{}
		}
		k.classes[c.Classes()[0]] = true
	case selectors.TagOf(&c) != dom.TextTag:
		if k.tags == nil {
			k.tags = make(map[dom.Tag]bool)
		}
		k.tags[selectors.TagOf(&c)] = true
	default:
		return false
	}
	return true
}

// of reports whether n has one of k.
func (k *keys) of(n *dom.Node) bool {
	if k.tags[n.Tag()] || n.ID() != "" && k.ids[n.ID()] {
		return true
	}
	return len(k.classes) > 0 && slices.ContainsFunc(n.Classes(), func(c string) bool { return k.classes[c] })
}

// reach is what a sheet added or removed can restyle: the elements its
// rules' subjects key, the subtrees of those a compound above a subject
// keys, the elements after those a compound before a sibling combinator
// keys and their subtrees, and the elements that run its @keyframes.
// full is set when it reaches further: the whole page restyles.
type reach struct {
	subject, under, after keys
	frames                map[string]bool
	full                  bool
}

// reachOf is s's reach.
func reachOf(s *rules.Sheet) reach {
	var r reach
	if len(s.Layers) > 0 || s.Importing || len(s.Faces) > 0 || len(s.Palettes) > 0 ||
		len(s.CounterStyles) > 0 || len(s.PositionTries) > 0 || s.Definitions != nil ||
		len(indexed(s).has) > 0 {
		return reach{full: true}
	}
	for _, k := range s.Keyframes {
		if r.frames == nil {
			r.frames = map[string]bool{}
		}
		r.frames[k.Name()] = true
	}
	for _, rule := range s.Rules {
		if rule.Starting() || len(rule.Containers()) > 0 || rule.Scope() != nil {
			return reach{full: true}
		}
		for _, sel := range rule.Selectors() {
			if !r.keyed(sel) {
				return reach{full: true}
			}
		}
	}
	return r
}

// keyed keys sel in r and reports whether it could: by an id or a class
// of its subject; else by the nearest compound above or before it with
// one, whose subtree or later siblings then restyle; else by its
// subject's tag, else the nearest tag above or before it. An id or a
// class anywhere narrows more than a tag: .menu a keys .menu, not every
// link.
func (r *reach) keyed(sel selectors.Selector) bool {
	if sel.PseudoElement() == "slotted" || sel.PseudoElement() == "part" ||
		slices.ContainsFunc(sel.Compounds(), func(c selectors.Compound) bool { return selectors.Nests(&c) }) {
		return false
	}
	last := len(sel.Compounds()) - 1
	named := func(c selectors.Compound) bool { return len(c.IDs()) > 0 || len(c.Classes()) > 0 }
	above := func(i int) *keys {
		if sel.Combinators()[i].Sibling() {
			return &r.after
		}
		return &r.under
	}
	if named(sel.Compounds()[last]) {
		return r.subject.add(sel.Compounds()[last])
	}
	for i := last - 1; i >= 0; i-- {
		if named(sel.Compounds()[i]) {
			return above(i).add(sel.Compounds()[i])
		}
	}
	if r.subject.add(sel.Compounds()[last]) {
		return true
	}
	for i := last - 1; i >= 0; i-- {
		if above(i).add(sel.Compounds()[i]) {
			return true
		}
	}
	return false
}

// keyedBySubject keys sel in r by its subject alone and reports whether
// it could: for a walk that starts below the root, where a compound
// above or before the subject may stand outside the walk.
func (r *reach) keyedBySubject(sel selectors.Selector) bool {
	if sel.PseudoElement() == "slotted" || sel.PseudoElement() == "part" ||
		slices.ContainsFunc(sel.Compounds(), func(c selectors.Compound) bool { return selectors.Nests(&c) }) {
		return false
	}
	return r.subject.add(subjectOf(sel))
}

// sheetsReach is what changing the sheets from old to now can restyle,
// one reach a sheet added or removed; false when the change reaches the
// whole page: a sheet's own reach, or the sheets both keep in another
// order, which moves the cascade of every rule they hold.
func sheetsReach(old, now []*rules.Sheet) ([]reach, bool) {
	kept := func(of, in []*rules.Sheet) []*rules.Sheet {
		var out []*rules.Sheet
		for _, s := range of {
			if slices.Contains(in, s) {
				out = append(out, s)
			}
		}
		return out
	}
	if !slices.Equal(kept(old, now), kept(now, old)) {
		return nil, false
	}
	var out []reach
	for _, s := range slices.Concat(old, now) {
		if slices.Contains(old, s) && slices.Contains(now, s) {
			continue
		}
		r := reachOf(s)
		if r.full {
			return nil, false
		}
		out = append(out, r)
	}
	return out, true
}

// flippedReach is what the rules a change of the media turned on or off
// can restyle, old and now the rules off before and after: one reach a
// sheet with a flipped rule, keyed by the flipped rules alone, as a sheet
// added is by all of its rules. It is false when a flipped rule reaches
// further, a container or scope rule or a selector without a key: the
// whole page restyles then.
func flippedReach(sheets []*rules.Sheet, old, now [][]bool) ([]reach, bool) {
	var out []reach
	for si, s := range sheets {
		var r reach
		flipped := false
		for ri := range s.Rules {
			if offAt(old, si, ri) == offAt(now, si, ri) {
				continue
			}
			rule := &s.Rules[ri]
			if len(rule.Containers()) > 0 || rule.Scope() != nil {
				return nil, false
			}
			for _, sel := range rule.Selectors() {
				if !r.keyed(sel) {
					return nil, false
				}
			}
			flipped = true
		}
		if flipped {
			out = append(out, r)
		}
	}
	return out, true
}

// offAt reports whether rule ri of sheet si is off in off, a table with
// no row for a sheet without media.
func offAt(off [][]bool, si, ri int) bool {
	return si < len(off) && ri < len(off[si]) && off[si][ri]
}

// invalidate flags for restyling the elements under root that reaches can
// restyle.
func invalidate(root *dom.Node, reaches []reach) {
	all := func(n *dom.Node) {
		n.Walk(func(d *dom.Node) bool {
			if !d.IsText() {
				restyle(d)
			}
			return true
		})
	}
	root.Walk(func(n *dom.Node) bool {
		if n.IsText() {
			return true
		}
		for i := range reaches {
			r := &reaches[i]
			if r.subject.of(n) || runs(n, r.frames) {
				restyle(n)
			}
			if r.under.of(n) {
				all(n)
			}
			if r.after.of(n) && n.Parent() != nil {
				kids := n.Parent().Children()
				for _, later := range kids[slices.Index(kids, n)+1:] {
					all(later)
				}
			}
		}
		return true
	})
}

// runs reports whether n's style names one of frames for an animation.
func runs(n *dom.Node, frames map[string]bool) bool {
	st := dom.Data(n).Style
	if len(frames) == 0 || st == nil {
		return false
	}
	return slices.ContainsFunc(st.Animations, func(a computed.Animation) bool { return frames[a.Name] })
}
