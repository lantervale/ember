package cascade

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// keys are what compounds name: ids, classes, tags, attributes by their
// name, the root, and the subjects an :is() or a :where() holds. A key
// of an element is one it has.
type keys struct {
	ids, classes, attributes map[string]bool
	tags                     map[dom.Tag]bool
	root                     bool
}

// add keys c by its first id, else its first class, else its tag, as the
// sheets' buckets do; else by the name of its first attribute, else by
// the root for :root, else by the subjects of the selectors its :is() or
// :where() holds, each keyed in turn. It reports whether c has a key.
func (k *keys) add(c selectors.Compound) bool {
	switch {
	case len(c.IDs()) > 0:
		k.ids = marked(k.ids, c.IDs()[0])
	case len(c.Classes()) > 0:
		k.classes = marked(k.classes, c.Classes()[0])
	case selectors.TagOf(&c) != dom.TextTag:
		k.tags = marked(k.tags, selectors.TagOf(&c))
	case len(c.Attributes()) > 0 && !selectors.IsEverywhere(c.Attributes()[0]):
		k.attributes = marked(k.attributes, c.Attributes()[0].Name())
	case isRoot(c):
		k.root = true
	default:
		return k.addHeld(c)
	}
	return true
}

// addHeld keys c by the subjects of the selectors its :is() and :where()
// hold, and reports whether it holds one and each subject has a key: an
// element c matches is one of those subjects.
func (k *keys) addHeld(c selectors.Compound) bool {
	subjects, held := heldSubjects(c)
	if !held {
		return false
	}
	for _, subject := range subjects {
		if !k.add(subject) {
			return false
		}
	}
	return true
}

// marked is m with key set, made where m is nil.
func marked[K comparable](m map[K]bool, key K) map[K]bool {
	if m == nil {
		m = map[K]bool{}
	}
	m[key] = true
	return m
}

// isRoot reports whether c asks for the root element, :root.
func isRoot(c selectors.Compound) bool {
	return slices.ContainsFunc(selectors.PseudoClasses(&c), func(p selectors.PseudoClass) bool {
		return p.Kind() == selectors.KindRoot
	})
}

// heldSubjects are the subjects of the selectors c's :is() and :where()
// hold, and whether c holds one.
func heldSubjects(c selectors.Compound) ([]selectors.Compound, bool) {
	var subjects []selectors.Compound
	held := false
	for _, p := range selectors.PseudoClasses(&c) {
		if p.Kind() != selectors.KindIs && p.Kind() != selectors.KindWhere {
			continue
		}
		held = true
		for _, sel := range p.Selectors() {
			subjects = append(subjects, subjectOf(sel))
		}
	}
	return subjects, held
}

// subjectOf is the compound an element sel matches is, its last.
func subjectOf(sel selectors.Selector) selectors.Compound {
	compounds := sel.Compounds()
	return compounds[len(compounds)-1]
}

// named reports whether c narrows to an id or a class, itself or through
// every subject its :is() or :where() holds: a key narrower than a tag or
// an attribute.
func named(c selectors.Compound) bool {
	if len(c.IDs()) > 0 || len(c.Classes()) > 0 {
		return true
	}
	subjects, held := heldSubjects(c)
	if !held {
		return false
	}
	for _, subject := range subjects {
		if !named(subject) {
			return false
		}
	}
	return true
}

// of reports whether n has one of k.
func (k *keys) of(n *dom.Node) bool {
	if named, foreign := dom.TagByName(n); foreign && k.tags[named] {
		return true
	}
	if k.tags[dom.TagOf(n)] || n.ID() != "" && k.ids[n.ID()] || k.root && dom.ParentOf(n) == nil {
		return true
	}
	if len(k.classes) > 0 && slices.ContainsFunc(dom.ClassesOf(n), func(c dom.Class) bool { return k.classes[c.Name] }) {
		return true
	}
	for name := range k.attributes {
		if _, has := dom.SheetAttr(n, name); has {
			return true
		}
	}
	return false
}

// lost reports whether changed, the keys of what changed on an element
// (dom.Pipeline.Changed), has one of k: the element may have had it.
func (k *keys) lost(changed []string) bool {
	return slices.ContainsFunc(changed, func(key string) bool {
		if id, ok := strings.CutPrefix(key, "#"); ok {
			return k.ids[id]
		}
		if class, ok := strings.CutPrefix(key, "."); ok {
			return k.classes[class]
		}
		attribute, ok := strings.CutPrefix(key, "[")

		return ok && k.attributes[attribute]
	})
}

// some reports whether k holds a key.
func (k *keys) some() bool {
	return k.root || len(k.ids) > 0 || len(k.classes) > 0 || len(k.attributes) > 0 || len(k.tags) > 0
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

// reachOf is s's reach. A rule with a :has() keys as any: the element it
// matches is its subject, tested when it is restyled. A sheet's layers
// are the change's to weigh (layersKept).
func reachOf(s *rules.Sheet) reach {
	var r reach
	if s.Importing || len(s.Faces) > 0 || len(s.Palettes) > 0 ||
		len(s.CounterStyles) > 0 || len(s.PositionTries) > 0 || s.Definitions != nil {
		return reach{full: true}
	}
	for _, k := range s.Keyframes {
		if r.frames == nil {
			r.frames = map[string]bool{}
		}
		r.frames[k.Name()] = true
	}
	for _, rule := range s.Rules {
		if rule.Starting() {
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
// subject's tag, attribute or root, else the nearest above or before it.
// An id or a class anywhere narrows more than a tag: .menu a keys .menu,
// not every link. A rule of an @container or an @scope keys as any: what
// it matches is among what its selectors alone match.
func (r *reach) keyed(sel selectors.Selector) bool {
	if sel.PseudoElement() == "slotted" || sel.PseudoElement() == "part" ||
		slices.ContainsFunc(sel.Compounds(), func(c selectors.Compound) bool { return selectors.Nests(&c) }) {
		return false
	}
	last := len(sel.Compounds()) - 1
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
// whole page: a sheet's own reach, the sheets both keep in another
// order, or their cascade layers in another order, which moves the
// cascade of every rule they hold.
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
	if !slices.Equal(kept(old, now), kept(now, old)) || !layersKept(old, now) {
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

// layersKept reports whether the sheets kept from old to now keep the
// order of their cascade layers: a layer the sheets added or removed name
// after theirs, or among them in the order they have, moves no rule of
// theirs; one named before them does.
func layersKept(old, now []*rules.Sheet) bool {
	type ranked struct{ was, is int32 }
	before, after := LayerRanks(old), LayerRanks(now)
	var layers []ranked
	for si, s := range old {
		ni := slices.Index(now, s)
		if ni < 0 {
			continue
		}
		for li := range s.Layers {
			layers = append(layers, ranked{was: before[si][li], is: after[ni][li]})
		}
	}
	slices.SortFunc(layers, func(a, b ranked) int { return int(a.was - b.was) })
	for i := 1; i < len(layers); i++ {
		if layers[i-1].is > layers[i].is {
			return false
		}
	}
	return true
}

// flippedReach is what the rules a change of the media turned on or off
// can restyle, old and now the rules off before and after: one reach a
// sheet with a flipped rule, keyed by the flipped rules alone, as a sheet
// added is by all of its rules. It is false when a flipped rule reaches
// further, a selector without a key: the whole page restyles then.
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
// restyle. What changed on an element since the last restyle counts too: a
// sheet that went styled the page as it was, by a name lost since, or
// after an element taken out since.
func invalidate(root *dom.Node, reaches []reach) {
	all := func(n *dom.Node) {
		dom.WalkStyled(n, func(d *dom.Node) bool {
			if !d.IsText() {
				restyle(d)
			}
			return true
		})
	}
	allFrom := func(first *dom.Node) {
		for n := first; n != nil; n = dom.NextSibling(n) {
			all(n)
		}
	}
	dom.WalkStyled(root, func(n *dom.Node) bool {
		if n.IsText() {
			return true
		}
		data := dom.Data(n)
		taken := slices.Contains(data.Changed, dom.Children)
		for i := range reaches {
			r := &reaches[i]
			if r.subject.of(n) || r.subject.lost(data.Changed) || runs(n, r.frames) {
				restyle(n)
			}
			if r.under.of(n) || r.under.lost(data.Changed) {
				all(n)
			}
			if r.after.of(n) || r.after.lost(data.Changed) {
				allFrom(dom.NextSibling(n))
			}
			if taken && r.after.some() {
				allFrom(dom.ChildAt(n, int(data.FirstMoved)))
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
