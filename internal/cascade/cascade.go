package cascade

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// buckets hold selectors by their rightmost compound's id, else a class,
// else its type, else :root, so an element only tries selectors that can
// match it (decision 0316).
type buckets struct {
	// byID, byClass and byAttr are keyed by dom.NameHash of the id, the
	// class and the attribute's name, as the elements carry them: two
	// names sharing a hash share a bucket, and the selector tells them
	// apart.
	byID, byClass map[uint32][]entry
	byTag         map[dom.Tag][]entry
	// byAttr holds, by the name of its first attribute, a selector whose
	// subject has no id, class or type: an element tries those of the
	// attributes it has.
	byAttr map[uint32][]entry
	// root holds the selectors of the root element alone, any those every
	// element must try.
	root, any []entry
}

// flatBuckets files every selector under any: the tests hold the buckets
// to the flat list (FlatBuckets).
//
//nolint:gochecknoglobals // a test's switch
var flatBuckets bool

// FlatBuckets has every selector filed under the bucket every element
// tries, so that a test may hold the buckets to it: the indexes made while
// it is on stay flat. It returns what puts the buckets back.
func FlatBuckets() func() {
	flatBuckets = true

	return func() { flatBuckets = false }
}

func (b *buckets) add(sel selectors.Selector, e entry) {
	last := selectors.SubjectCompound(sel)
	if flatBuckets {
		b.any = append(b.any, e)
		return
	}
	if b.file(last, e) {
		return
	}
	if alternatives := alternativesOf(last); alternatives != nil {
		e.split = true
		for _, a := range alternatives {
			b.file(selectors.SubjectCompound(a), e)
		}
		return
	}
	b.any = append(b.any, e)
}

// file puts e in the bucket c's own key names, its first id, class or
// type, :root or its first attribute, and reports it did: false for a
// compound of no key, which every element must try.
func (b *buckets) file(c *selectors.Compound, e entry) bool {
	switch {
	case len(c.IDs()) > 0:
		if b.byID == nil {
			b.byID = map[uint32][]entry{}
		}
		key := dom.NameHash('i', c.IDs()[0])
		b.byID[key] = append(b.byID[key], e)
	case len(c.Classes()) > 0:
		if b.byClass == nil {
			b.byClass = map[uint32][]entry{}
		}
		key := dom.NameHash('c', c.Classes()[0])
		b.byClass[key] = append(b.byClass[key], e)
	case selectors.TagOf(c) != dom.TextTag:
		if b.byTag == nil {
			b.byTag = make(map[dom.Tag][]entry)
		}
		b.byTag[selectors.TagOf(c)] = append(b.byTag[selectors.TagOf(c)], e)
	case asksRoot(c):
		b.root = append(b.root, e)
	case bucketAttribute(c) != "":
		if b.byAttr == nil {
			b.byAttr = map[uint32][]entry{}
		}
		key := dom.NameHash('a', bucketAttribute(c))
		b.byAttr[key] = append(b.byAttr[key], e)
	default:
		return false
	}

	return true
}

// alternativesOf are the selectors of the first :is() or :where() of c,
// a subject of no key of its own, when each of them has one at its
// subject: the selector is then filed under each, an element matching
// it meeting it in one of the buckets it tries. Nil when some
// alternative has no key, or nests the parent's selector.
func alternativesOf(c *selectors.Compound) []selectors.Selector {
	for _, p := range selectors.PseudoClasses(c) {
		if p.Kind() != selectors.KindIs && p.Kind() != selectors.KindWhere {
			continue
		}
		alternatives := p.Selectors()
		for _, a := range alternatives {
			subject := selectors.SubjectCompound(a)
			if selectors.Nests(subject) || !keyed(subject) {
				return nil
			}
		}

		return alternatives
	}

	return nil
}

// keyed reports whether c has a key of its own, one file puts it under.
func keyed(c *selectors.Compound) bool {
	return len(c.IDs()) > 0 || len(c.Classes()) > 0 || selectors.TagOf(c) != dom.TextTag ||
		asksRoot(c) || bucketAttribute(c) != ""
}

// The attributes an element holds apart from the rest: by a field, not in
// its list.
const (
	attrID    = "id"
	attrClass = "class"
	attrStyle = "style"
)

// bucketAttribute is the name of c's first attribute selector, empty when
// c has none or when the first is id, class or style, which an element
// holds apart from its attributes.
func bucketAttribute(c *selectors.Compound) string {
	attrs := selectors.Attributes(c)
	if len(attrs) == 0 {
		return ""
	}
	switch name := attrs[0].Name(); name {
	case attrID, attrClass, attrStyle:
		return ""
	default:
		return name
	}
}

// asksRoot reports whether c holds :root, which the root element alone
// matches.
func asksRoot(c *selectors.Compound) bool {
	for _, p := range selectors.PseudoClasses(c) {
		if p.Kind() == selectors.KindRoot {
			return true
		}
	}

	return false
}

// may reports whether some selector of b can match e, by its bucket.
func (b *buckets) may(e *dom.Node) bool {
	if len(b.any) > 0 || len(b.byTag[e.Tag()]) > 0 {
		return true
	}
	if e.Parent() == nil && len(b.root) > 0 {
		return true
	}
	if e.ID() != "" && len(b.byID[e.IDHash()]) > 0 {
		return true
	}
	if len(b.byClass) > 0 {
		for _, c := range e.ClassHashes() {
			if len(b.byClass[c]) > 0 {
				return true
			}
		}
	}
	if len(b.byAttr) > 0 {
		for _, a := range e.AttrHashes() {
			if len(b.byAttr[a]) > 0 {
				return true
			}
		}
	}
	return false
}

// index is a sheet's selectors in buckets: the elements' own, and each
// pseudo-element's apart, so an element never tries a pseudo-element's.
type index struct {
	buckets
	// hinting is what attributes say by its hints, nil for a sheet of none.
	hinting *hinting
	// pseudos are the selectors of each pseudo-element its rules name.
	pseudos map[string]*buckets
	// inherited are the longhands that aren't inherited and that some
	// declaration sets to inherit, itself or through its shorthand;
	// inherits is set when a name it can't read so is (all).
	inherited []string
	inherits  bool
	// above are the classes, ids and attributes read above an element
	// whose change restyles everything under it, keyed as
	// dom.Pipeline.Changed: those @scope and :has() read, and the class or
	// the id read as a string. subjects are the others a selector reads in
	// a compound above its subject, each with what can match those
	// subjects: a change of one restyles those alone under it.
	above    map[string]bool
	subjects map[string]*subjects
	// beside are those some selector reads before a sibling combinator: a
	// change of one on an element can restyle the elements after it.
	// siblings is set once a selector has such a combinator.
	beside   map[string]bool
	siblings bool
	// places are the reads of a child's place among its siblings
	// (:nth-child(), :last-child…) the selectors make above their
	// subjects: adding or removing a child then restyles the subtrees of
	// the siblings whose place they read moved.
	places selectors.Places
	// lastOn are what the elements can be whose being the last child a
	// selector reads above its subject (:last-child): a child added
	// after one of those restyles its subtree.
	lastOn subjects
	// reads are the states the selectors read away from their subjects,
	// aboveStates those read above one and besideStates before one.
	reads                     []stateRead
	aboveStates, besideStates dom.State
	// has are the selectors' :has() pseudo-classes, hasKeys the classes,
	// ids and attributes their selectors read, keyed as
	// dom.Pipeline.Changed, and hasStates the states: a change of one
	// below or after an element can turn that element's :has().
	has       []hasRead
	hasKeys   map[string]bool
	hasStates dom.State
	// hasAway and hasAwayStates are those of them read through an :is(),
	// a :not() or a :where() on an element other than that selector's
	// subject, which may stand above or beside the element the :has() is
	// on: a change of one may turn the :has() of any element round it.
	hasAway       map[string]bool
	hasAwayStates dom.State
	// empty is set once a selector reads :empty.
	empty bool
}

// hasRead is a :has() of a rule: an element having what on names may
// match it or stop matching after a change below it, or after it when
// beside, of one of the states or the classes, ids and attributes it
// reads (keys, as dom.Pipeline.Changed).
type hasRead struct {
	on     []*selectors.Compound
	beside bool
	rule   int
	states dom.State
	keys   map[string]bool
}

// turning is what changed on an element for the :has() round it: its
// children (kids), its states (moved) or its classes, id and attributes
// (changed, as dom.Pipeline.Changed).
type turning struct {
	kids    bool
	moved   dom.State
	changed []string
}

// turnedBy reports whether t can turn h: a child added or removed may be
// anything h reads; otherwise one of h's states moved or one of its keys
// changed.
func (h *hasRead) turnedBy(t turning) bool {
	if t.kids || h.states&t.moved != 0 {
		return true
	}

	return slices.ContainsFunc(t.changed, func(k string) bool { return h.keys[k] })
}

// names reports whether e has what the compounds holding the :has() name.
func (h *hasRead) names(e *dom.Node) bool {
	return !slices.ContainsFunc(h.on, func(c *selectors.Compound) bool { return !selectors.Names(c, e) })
}

// stateRead is a state a selector reads on an element other than its
// subject, :not(), :is() and :where() included: a change of it there may
// change what the selector matches.
type stateRead struct {
	states dom.State
	// on is the compound that reads it, after those holding it in a
	// pseudo-class of theirs on the same element, and subject the
	// selector's last.
	on      []*selectors.Compound
	subject *selectors.Compound
	// beside is set when the first combinator from on toward the subject
	// is a sibling's: the selector then matches among the elements after
	// the one in the state and under them, else under that one.
	beside bool
	rule   int
}

// names reports whether e has what the compounds reading the state name.
func (r *stateRead) names(e *dom.Node) bool {
	return !slices.ContainsFunc(r.on, func(c *selectors.Compound) bool { return !selectors.Names(c, e) })
}

// inheritedAttrs are the attributes whose value an element's descendants read
// as their own, keyed as dom.Pipeline.Changed: the pseudo-classes reading
// them read them above their subject.
//
//nolint:gochecknoglobals // lookup table
var inheritedAttrs = map[string]bool{
	selectors.LangChanged:          true,
	"[contenteditable":             true,
	"[dir":                         true,
	selectors.HeadingOffsetChanged: true,
	selectors.HeadingResetChanged:  true,
}

// indexHas notes in x what the :has() pseudo-classes of sel, a selector of
// the rule ri, read, and what its other pseudo-classes read away from the
// element they are on. A :has() above the subject turns what sel's subject
// can be under its element, as a class read above does (indexAbove); one
// before it, the elements after.
func (x *index) indexHas(sel selectors.Selector, ri int) {
	subject := selectors.SubjectCompound(sel)
	selectors.HasReads(sel, func(on []*selectors.Compound, rels []selectors.Selector, away, beside bool) {
		switch {
		case away && beside:
			x.beside[":has"], x.siblings = true, true
		case away:
			x.subjectsOf(":has").add(subject)
		}
		for _, r := range rels {
			h := hasRead{on: on, beside: r.Combinators()[0].Sibling(), rule: ri}
			selectors.Walk(r, func(c *selectors.Compound) {
				selectors.Keys(*c, func(k string) {
					x.hasKeys[k] = true
					h.keys = addTo(h.keys, k)
				})
				for i := range selectors.PseudoClasses(c) {
					h.states |= selectors.PseudoClasses(c)[i].StatesRead()
				}
			})
			for i := range r.Compounds() {
				for _, p := range selectors.PseudoClasses(&r.Compounds()[i]) {
					for _, n := range p.Nested() {
						selectors.AwayReads(n, func(k string) {
							x.hasAway[k] = true
							h.keys = addTo(h.keys, k)
						}, func(s dom.State) {
							x.hasAwayStates |= s
							h.states |= s
						})
					}
				}
			}
			x.hasStates |= h.states
			x.has = append(x.has, h)
		}
	})
	selectors.Walk(sel, func(c *selectors.Compound) {
		for i := range selectors.PseudoClasses(c) {
			p := &selectors.PseudoClasses(c)[i]
			x.empty = x.empty || p.Kind() == selectors.KindState && p.State()&dom.Empty != 0
			for _, k := range p.AttributesRead() {
				if inheritedAttrs[k] {
					x.above[k] = true
				}
			}
		}
	})
}

// indexScope notes in x what the @scope rules r, the rule ri, stands in
// read: their roots and ends stand above the elements r styles, so a
// change of what they read restyles those under it.
func (x *index) indexScope(r *rules.Rule, ri int) {
	for _, s := range rules.ScopeChain(r.Scope()) {
		for _, sel := range rules.ScopeSelectors(s) {
			selectors.Walk(sel, func(c *selectors.Compound) {
				selectors.Keys(*c, func(k string) { x.above[k] = true })
				var states dom.State
				for i := range selectors.PseudoClasses(c) {
					states |= selectors.PseudoClasses(c)[i].StatesRead()
				}
				if states == 0 {
					return
				}
				x.aboveStates |= states
				for i := range r.Selectors() {
					subject := selectors.SubjectCompound(r.Selectors()[i])
					x.reads = append(x.reads, stateRead{states: states, on: []*selectors.Compound{c}, subject: subject, rule: ri})
				}
			})
		}
	}
}

type entry struct {
	rule, sel int
	// anc are the names the selector requires of its subject's
	// ancestors (ancestorHashes).
	anc []uint32
	// split is set on the copies of a selector filed under each
	// alternative of its subject's :is(): an element tries it once.
	split bool
}

// indexesOf is the index of each of the sheets, kept from one element to
// the next while the slice is the same one: the sheets a Transitions holds
// are a new slice each time they are set, never changed in place, and
// holding first keeps the array it points into from being another's.
func (m *matcher) indexesOf(sheets []*rules.Sheet) []*index {
	if len(sheets) == 0 {
		return nil
	}
	if len(m.indexes) == len(sheets) && m.first == &sheets[0] {
		return m.indexes
	}

	m.indexes = m.indexes[:0]
	for _, s := range sheets {
		m.indexes = append(m.indexes, indexed(s))
	}
	m.first = &sheets[0]

	return m.indexes
}

// indexed is what the cascade finds the rules of s by, made once.
func indexed(s *rules.Sheet) *index {
	made, _ := s.Index(newIndex).(*index)

	return made
}

// newIndex is the index of s.
func newIndex(s *rules.Sheet) any {
	x := &index{pseudos: map[string]*buckets{}, above: map[string]bool{}, subjects: map[string]*subjects{},
		beside: map[string]bool{}, hasKeys: map[string]bool{}, hasAway: map[string]bool{}, hinting: newHinting(s.Hints)}
	for ri, r := range s.Rules {
		for si, sel := range r.Selectors() {
			e := entry{rule: ri, sel: si, anc: ancestorHashes(sel)}
			x.indexAbove(sel)
			x.places |= selectors.PlacesAbove(sel)
			selectors.LastAbove(sel, x.lastOn.add)
			x.indexHas(sel, ri)
			if selectors.HasSiblings(sel) {
				x.siblings = true
				selectors.BesideKeys(sel, func(k string) { x.beside[k] = true })
			}
			subject := selectors.SubjectCompound(sel)
			selectors.StateReads(sel, func(on []*selectors.Compound, states dom.State, beside bool) {
				x.reads = append(x.reads, stateRead{states: states, on: on, subject: subject, beside: beside, rule: ri})
				if beside {
					x.besideStates |= states
				} else {
					x.aboveStates |= states
				}
			})
			into := &x.buckets
			if sel.PseudoElement() != "" {
				into = x.pseudos[sel.PseudoElement()]
				if into == nil {
					into = &buckets{}
					x.pseudos[sel.PseudoElement()] = into
				}
			}
			into.add(sel, e)
		}
		x.indexScope(&r.Rule, ri)
		for _, d := range r.Declarations() {
			p, ok := properties.Known[d.Name()]
			if ok && p.Inherited || !d.MayInherit() {
				continue
			}
			x.inheritFrom(d.Name())
		}
	}

	return x
}

// inheritFrom notes that a declaration sets name to inherit: the
// longhands of a shorthand, each that isn't inherited; nothing for a
// custom property, which always is; anything for a name none of those.
func (x *index) inheritFrom(name string) {
	_, long := engineProps[name]
	switch {
	case strings.HasPrefix(name, "--"):
	case long:
		if !properties.Known[name].Inherited && !slices.Contains(x.inherited, name) {
			x.inherited = append(x.inherited, name)
		}
	case properties.Shorthands[name] != nil:
		for _, long := range properties.Shorthands[name] {
			x.inheritFrom(long)
		}
	default:
		x.inherits = true
	}
}

// level is a declaration's place in the cascade by origin and importance.
type level uint8

const (
	agentNormal level = iota
	authorNormal
	authorImportant
	agentImportant
)

// applied is one declaration that applies to an element, with what ranks
// it against the others.
type applied struct {
	Decl   *rules.Declaration
	level  level
	Inline bool
	// layer is how far below the rules in no layer its cascade layer
	// stands: 0 in none, 1 the last layer named.
	layer int32
	spec  selectors.Specificity
	// near ranks an @scope rule's declaration by how close to its root the
	// element is, higher the closer; 0 out of any @scope.
	near  int32
	order int
}

// ranked is how a rule's most specific selector matching an element
// weighs: its specificity, then how near its @scope's root it matched.
type ranked struct {
	spec selectors.Specificity
	near int32
}

// rankOf is the near of an element n generations under its @scope's
// root.
func rankOf(n int) int32 { return math.MaxInt32 - int32(min(n, math.MaxInt32-1)) } //nolint:gosec // bounded above

func (a applied) less(b applied) bool {
	if a.level != b.level {
		return a.level < b.level
	}
	if a.Inline != b.Inline {
		return b.Inline
	}
	if a.layer != b.layer {
		// A later layer wins, and no layer over any; !important turns
		// the layers round.
		return (a.layer > b.layer) != (a.level == authorImportant)
	}
	if a.spec != b.spec {
		return a.spec.Less(b.spec)
	}
	if a.near != b.near {
		return a.near < b.near
	}
	return a.order < b.order
}

// matcher keeps the buffers matching and cascading use from one element
// to the next, so a restyle allocates per changed style, not per step.
type matcher struct {
	// defaults is how many of the sheets matched, the first ones, stand at
	// the default's rank: the user agent's, then those given (AddDefault).
	defaults int
	best     map[int]ranked
	// tried are the split selectors tried for the element in the sheet.
	tried map[[2]int]bool
	rules []int
	out   []applied
	// groups are the matched declarations by what they share, decls those of all the
	// groups in a row.
	groups []group
	decls  []*rules.Declaration
	long   []*rules.Declaration
	custom []*rules.Declaration
	// off are, sheet by sheet, the rules whose @media rules don't hold
	// (mediaOff), and ranks each sheet's layers' depths (LayerRanks);
	// both nil when no sheet has any.
	off   [][]bool
	ranks [][]int32
	// at is, for each longhand of the last cascade, where its winner
	// stands in the matched list.
	at []int
	// env holds the containers' sizes @container rules are answered
	// for, and self is set while a pseudo-element is matched, whose
	// container may be its element.
	env  *measures
	self bool
	// hints are the declarations the element's own attributes stand for,
	// an img's width and height: the author's, under every rule of the
	// sheets.
	hints []*rules.Declaration
	// own is the list of matchedFor of what the element alone is given.
	own []*rules.Declaration
	// part is the state of the scrollbar part being matched: a selector
	// asking for states it is not in holds nothing.
	part selectors.PartState
	// bare leaves out the rules of a control's own look, for one whose
	// appearance is none; native is set once such a rule matched.
	bare, native bool
	// baseSelect takes in the rules of a select of appearance base-select,
	// left out otherwise.
	baseSelect bool
	// indexes are the indexes of the sheets last matched against, read
	// once for the slice (indexesOf): a restyle asks for the same sheets
	// element after element.
	indexes []*index
	first   **rules.Sheet
	// anc, set while a restyle walks the tree, holds the names of the
	// ancestors of the children of its top: a selector naming one none of
	// them has is turned down before it is matched.
	anc *ancestors
}

// matched lists the declarations that apply to e, least important first.
// The first m.defaults of sheets are the default's. The list lives until the next call.
func (m *matcher) matched(e *dom.Node, sheets []*rules.Sheet, inline []rules.Declaration) []applied {
	return m.matchedFor(e, sheets, inline, "")
}

// matchedFor is matched for the element's pseudo-element pseudo ("" for the element
// itself); a pseudo-element takes no inline declarations.
func (m *matcher) matchedFor(e *dom.Node, sheets []*rules.Sheet, inline []rules.Declaration, pseudo string) []applied {
	if m.best == nil {
		m.best = map[int]ranked{}
	}
	m.out, m.groups, m.decls = m.out[:0], m.groups[:0], m.decls[:0]
	m.self, m.native = pseudo != "", false
	if pseudo == "" {
		m.grouped(m.hints, applied{level: authorNormal, layer: math.MaxInt32})
	}
	xs := m.indexesOf(sheets)
	for si, s := range sheets {
		x := &xs[si].buckets
		if pseudo != "" {
			if x = xs[si].pseudos[pseudo]; x == nil {
				continue
			}
		}
		m.nextSheet()
		var off []bool
		if m.off != nil {
			off = m.off[si]
		}
		m.tryBuckets(s, x, e, off)
		m.rules = m.rules[:0]
		for r := range m.best {
			m.rules = append(m.rules, r)
		}
		slices.Sort(m.rules)
		for _, r := range m.rules {
			var layer int32
			if l := s.Rules[r].Layer; l > 0 && m.ranks != nil {
				layer = m.ranks[si][l-1]
			}
			rank := applied{layer: layer, spec: m.best[r].spec, near: m.best[r].near}
			m.groupedByLevel(s.Rules[r].Declarations(), si < m.defaults, rank)
		}
	}
	if pseudo == "" {
		m.own = appendOwn(m.own[:0], e, inline)
		m.ownByLevel(m.own, applied{Inline: true})
	}
	slices.SortFunc(m.groups, func(a, b group) int {
		switch {
		case a.rank.less(b.rank):
			return -1
		case b.rank.less(a.rank):
			return 1
		}
		return 0
	})
	for _, g := range m.groups {
		for _, d := range m.decls[g.from:g.to] {
			one := g.rank
			one.Decl = d
			m.out = append(m.out, one)
		}
	}
	return m.out
}

// group is the declarations of one source that apply to an element and rank alike:
// those of one rule at one level, the hints, or the element's own at one level. The
// matcher sorts the groups, few against many declarations, then lays their
// declarations out, each group in its own order.
type group struct {
	// rank is what the declarations share, its Decl nil.
	rank     applied
	from, to int
}

// grouped adds decls to the matched as one group of rank, in their order; nothing for
// none.
func (m *matcher) grouped(decls []*rules.Declaration, rank applied) {
	if len(decls) == 0 {
		return
	}
	from := len(m.decls)
	m.decls = append(m.decls, decls...)
	m.group(from, rank)
}

// group closes the group of the declarations added since from, of rank; nothing for
// none.
func (m *matcher) group(from int, rank applied) {
	if from == len(m.decls) {
		return
	}
	rank.order = len(m.groups)
	m.groups = append(m.groups, group{rank: rank, from: from, to: len(m.decls)})
}

// groupedByLevel adds the declarations of one rule as a group a level: the normal
// ones, then those !important, each in their order, each written to the matched once.
// The sheet's being the default's (agent) says which levels.
func (m *matcher) groupedByLevel(decls []rules.Declaration, agent bool, rank applied) {
	for _, important := range [2]bool{false, true} {
		from := len(m.decls)
		for i := range decls {
			if decls[i].Important() == important {
				m.decls = append(m.decls, &decls[i])
			}
		}
		rank.level = levelOf(agent, important)
		m.group(from, rank)
	}
}

// ownByLevel adds the element's own declarations as groupedByLevel adds a rule's.
func (m *matcher) ownByLevel(decls []*rules.Declaration, rank applied) {
	for _, important := range [2]bool{false, true} {
		from := len(m.decls)
		for _, d := range decls {
			if d.Important() == important {
				m.decls = append(m.decls, d)
			}
		}
		rank.level = levelOf(false, important)
		m.group(from, rank)
	}
}

// appendOwn adds to list the declarations n alone is given, in the order they
// were written: those of its style attribute (text) among the typed ones
// (rules.Styled), without any whose property does not take its value.
func appendOwn(list []*rules.Declaration, n *dom.Node, text []rules.Declaration) []*rules.Declaration {
	before, after := rules.Styled(n)

	list = appendTaken(list, before)
	for i := range text {
		list = append(list, &text[i])
	}

	return appendTaken(list, after)
}

// appendTaken adds to list the typed declarations their property takes.
func appendTaken(list, typed []*rules.Declaration) []*rules.Declaration {
	for together := range keptTogether(typed) {
		if refusedOf(together) == nil {
			list = append(list, together...)
		}
	}

	return list
}

// tryBuckets tries on e the selectors of every bucket of x that e can
// match: those of its id, its classes, its tag, the root's where it is the
// root, and every element's.
func (m *matcher) tryBuckets(s *rules.Sheet, x *buckets, e *dom.Node, off []bool) {
	if e.ID() != "" {
		m.try(s, x.byID[e.IDHash()], e, off)
	}
	if len(x.byClass) > 0 {
		for _, c := range e.ClassHashes() {
			m.try(s, x.byClass[c], e, off)
		}
	}
	m.try(s, x.byTag[e.Tag()], e, off)
	if e.Parent() == nil {
		m.try(s, x.root, e, off)
	}
	if len(x.byAttr) > 0 {
		for _, a := range e.AttrHashes() {
			m.try(s, x.byAttr[a], e, off)
		}
	}
	m.try(s, x.any, e, off)
}

// try keeps, for each rule of s with a selector among es matching e, its
// most specific matching selector; the rules off are left out, and those
// whose @container rules don't all hold for e.
func (m *matcher) try(s *rules.Sheet, es []entry, e *dom.Node, off []bool) {
	filtered := m.anc != nil && e.Parent() == m.anc.top
	for i := range es {
		en := &es[i]
		if off != nil && off[en.rule] || filtered && len(en.anc) > 0 && !m.anc.mayHave(en.anc) {
			continue
		}
		if en.split && m.triedBefore(en) {
			continue
		}
		r := &s.Rules[en.rule]
		sel := r.Selectors()[en.sel]
		if !m.active(sel, r.Look()) {
			continue
		}
		rank := ranked{spec: r.Weight(sel)}
		if r.Scope() != nil {
			n, ok := rules.MatchesInScope(r.Scope(), sel, e)
			if !ok {
				continue
			}
			rank.near = rankOf(n)
		} else if !sel.Matches(e) {
			continue
		}
		if len(r.Containers()) > 0 && !m.contained(&r.Rule, e) {
			continue
		}
		if was, ok := m.best[en.rule]; !ok || was.spec.Less(rank.spec) || was.spec == rank.spec && was.near < rank.near {
			m.best[en.rule] = rank
		}
		m.native = m.native || r.Look() == rules.NativeLook || selectors.OfNativeLook(sel)
	}
}

// nextSheet forgets what the matcher kept of the sheet before: the best
// rank of each rule, and the split selectors tried for the element.
func (m *matcher) nextSheet() {
	clear(m.best)
	if len(m.tried) > 0 {
		clear(m.tried)
	}
}

// triedBefore reports whether en, a selector filed under several buckets,
// was tried for the element already, and notes it otherwise.
func (m *matcher) triedBefore(en *entry) bool {
	key := [2]int{en.rule, en.sel}
	if m.tried[key] {
		return true
	}
	if m.tried == nil {
		m.tried = map[[2]int]bool{}
	}
	m.tried[key] = true

	return false
}

// active reports whether sel, of a rule that holds in look, holds as the
// control and the window stand: one with :window-inactive only while it is
// inactive, which the cascade then reads.
func (m *matcher) active(sel selectors.Selector, look rules.Look) bool {
	if selectors.PartStates(sel)&^m.part != 0 {
		return false
	}
	if m.bare && (look == rules.NativeLook || selectors.OfNativeLook(sel)) {
		return false
	}
	if !m.baseSelect && (look == rules.BaseSelectLook || selectors.OfBaseSelect(sel)) {
		return false
	}
	if !selectors.WhileInactive(sel) {
		return true
	}
	if m.env == nil {
		return false
	}
	m.env.inactiveRead = true
	return m.env.inactive
}

func (m *matcher) contained(r *rules.Rule, e *dom.Node) bool {
	for _, c := range r.Containers() {
		if !conditions.Contained(c, e, m.self, m.env) {
			return false
		}
	}
	return true
}

func levelOf(agent, important bool) level {
	switch {
	case agent && important:
		return agentImportant
	case agent:
		return agentNormal
	case important:
		return authorImportant
	}
	return authorNormal
}

// cascaded is each longhand's winning declaration, and the custom
// properties set on the element, in cascade order.
type cascaded struct {
	longhands []*rules.Declaration
	custom    []*rules.Declaration
	// flow is the element's writing-mode and direction: its logical
	// declarations stand for the physical longhands they give.
	flow properties.Flow
}

// cascade puts each longhand's winner at its place in order, under a
// parent of style parent. The result lives until the next call.
func (m *matcher) cascade(list []applied, parent *computed.Computed) cascaded {
	return m.cascadeFor(list, "", parent)
}

// cascadeFor is cascade for a pseudo-element, which leaves out the
// declarations of the properties it doesn't take.
func (m *matcher) cascadeFor(list []applied, pseudo string, parent *computed.Computed) cascaded {
	if m.long == nil {
		m.long = make([]*rules.Declaration, len(properties.Order))
	}
	clear(m.long)
	if m.at == nil {
		m.at = make([]int, len(properties.Order))
	}
	m.custom = m.custom[:0]
	f := properties.Flow{Mode: writingModeIn(list, parent.Mode), RTL: directionIn(list, parent.Dir) == computed.RTL}
	reverts := false
	for k, a := range list {
		d := a.Decl
		if strings.HasPrefix(d.Name(), "--") {
			m.custom = append(m.custom, d)
			continue
		}
		reverts = reverts || d.Keyword().RollsBack()
		if long, ok := properties.Shorthands[d.Name()]; ok {
			for _, l := range long {
				l = f.Place(l, d)
				if pseudo == "" || properties.TakesProperty(pseudo, l) {
					m.long[properties.Index[l]], m.at[properties.Index[l]] = d, k
				}
			}
			continue
		}
		name := f.Place(d.Name(), d)
		if pseudo == "" || properties.TakesProperty(pseudo, name) {
			m.long[properties.Index[name]], m.at[properties.Index[name]] = d, k
		}
	}
	if reverts {
		for i, d := range m.long {
			if d != nil && d.Keyword().RollsBack() {
				m.long[i] = rolledBack(list, m.at[i], properties.Order[i])
			}
		}
	}
	return cascaded{longhands: m.long, custom: m.custom, flow: f}
}

// writingModeIn is the writing-mode the last declaration of list sets,
// mode where none does or it inherits; a var() in it reads as inherit.
func writingModeIn(list []applied, mode computed.WritingMode) computed.WritingMode {
	for i := len(list) - 1; i >= 0; i-- {
		d := list[i].Decl
		if d.Name() != computed.PropWritingMode {
			continue
		}
		if d.Keyword() == rules.Initial {
			return computed.HorizontalTB
		}
		specified, _ := d.Specified()
		if given, read := specified.(computed.WritingMode); read {
			return given
		}
		return mode
	}
	return mode
}

// directionIn is the direction the last declaration of list sets, dir
// where none does or it inherits; a var() in it reads as inherit.
func directionIn(list []applied, dir computed.Direction) computed.Direction {
	for i := len(list) - 1; i >= 0; i-- {
		d := list[i].Decl
		if d.Name() != computed.PropDirection {
			continue
		}
		if d.Keyword() == rules.Initial {
			return computed.LTR
		}
		specified, _ := d.Specified()
		if given, read := specified.(computed.Direction); read {
			return given
		}
		return dir
	}
	return dir
}

// rolledBack is the declaration of the longhand name that wins once
// list[at], a revert or a revert-layer, is rolled back: the cascade of the
// user agent's origin under a revert of the author's, of the layers
// under its own for a revert-layer, nil when nothing is left, which
// leaves the longhand unset.
func rolledBack(list []applied, at int, name string) *rules.Declaration {
	a := list[at]
	for k := at - 1; k >= 0; k-- {
		b := list[k]
		if !setsLonghand(b.Decl, name) || !survives(a, b) {
			continue
		}
		if b.Decl.Keyword().RollsBack() {
			a = b
			continue
		}
		return b.Decl
	}
	return nil
}

// survives reports whether b, ranked under a, is left by a's rollback.
func survives(a, b applied) bool {
	if a.Decl.Keyword() == rules.RevertLayer && b.level == a.level && (b.layer != a.layer || b.Inline != a.Inline) {
		return true
	}
	return (a.level == authorNormal || a.level == authorImportant) && b.level == agentNormal
}

func setsLonghand(d *rules.Declaration, name string) bool {
	return d.Name() == name || slices.Contains(properties.Shorthands[d.Name()], name)
}

// declared reports whether the last cascade has a declaration of the
// longhand name.
func (m *matcher) declared(name string) bool { return m.long[properties.Index[name]] != nil }

// LayerRanks gives the cascade layers of sheets their depths, sheet by
// sheet in the order of Sheet.layers: 1 for the layer that wins over the
// others, more for each it wins over. Layers are ordered as they are
// first named across the sheets, a layer inside another under that
// one's own rules; nil when no sheet has a layer.
func LayerRanks(sheets []*rules.Sheet) [][]int32 {
	type node struct {
		kids []string
		rank int32
	}
	var tree map[string]*node
	name := func(si int, full string) string {
		return strings.ReplaceAll(full, rules.AnonymousLayer, fmt.Sprint(rules.AnonymousLayer, si, ":"))
	}
	for si, s := range sheets {
		for _, full := range s.Layers {
			if tree == nil {
				tree = map[string]*node{"": {}}
			}
			full = name(si, full)
			if tree[full] != nil {
				continue
			}
			tree[full] = &node{}
			parent := ""
			if dot := strings.LastIndexByte(full, '.'); dot >= 0 {
				parent = full[:dot]
			}
			tree[parent].kids = append(tree[parent].kids, full)
		}
	}
	if tree == nil {
		return nil
	}
	rank := int32(min(len(tree), math.MaxInt32))
	var walk func(full string)
	walk = func(full string) {
		for _, kid := range tree[full].kids {
			walk(kid)
		}
		rank--
		tree[full].rank = rank
	}
	walk("")
	ranks := make([][]int32, len(sheets))
	for si, s := range sheets {
		for _, full := range s.Layers {
			ranks[si] = append(ranks[si], tree[name(si, full)].rank)
		}
	}
	return ranks
}

// indexAbove notes in x the classes, ids and attributes sel reads above
// its subject, with what its subject can be; those read as a string,
// with what any element can be.
func (x *index) indexAbove(sel selectors.Selector) {
	subject := selectors.SubjectCompound(sel)
	selectors.AboveKeys(sel, func(k string) {
		if k == dom.ClassChanged || k == dom.IDChanged {
			x.above[k] = true
			return
		}
		x.subjectsOf(k).add(subject)
	})
}

// subjectsOf is what the subjects of the selectors reading k above them
// can be, made when the first such selector is indexed.
func (x *index) subjectsOf(k string) *subjects {
	s := x.subjects[k]
	if s == nil {
		s = &subjects{}
		x.subjects[k] = s
	}

	return s
}

// subjects are what the subjects of some selectors can be: any element,
// or one of those ids, classes and types. An element none of them names
// matches none of the selectors.
type subjects struct {
	any                 bool
	ids, classes, attrs map[string]bool
	tags                map[dom.Tag]bool
	names               map[string]bool
}

// add has s hold what c can be: one of its ids, else one of its classes,
// else its type, else an element with its first attribute (an id or a
// class the attribute names whole standing for that id or class), else
// what the subjects of an :is() or a :where() of it can each be; any
// element when it names none of those, or stands for the rule round it
// (&).
func (s *subjects) add(c *selectors.Compound) {
	switch {
	case s.any:
	case selectors.Nests(c):
		s.any = true
	case len(c.IDs()) > 0:
		s.ids = addTo(s.ids, c.IDs()[0])
	case len(c.Classes()) > 0:
		s.classes = addTo(s.classes, c.Classes()[0])
	case selectors.TagOf(c) == dom.Unknown:
		s.names = addTo(s.names, c.Type())
	case selectors.TagOf(c) != dom.TextTag:
		if s.tags == nil {
			s.tags = make(map[dom.Tag]bool)
		}
		s.tags[selectors.TagOf(c)] = true
	case len(c.Attributes()) > 0 && namesID(c.Attributes()[0]):
		s.ids = addTo(s.ids, c.Attributes()[0].Value())
	case len(c.Attributes()) > 0 && namesClass(c.Attributes()[0]):
		s.classes = addTo(s.classes, c.Attributes()[0].Value())
	case len(c.Attributes()) > 0 && c.Attributes()[0].Name() != attrClass && c.Attributes()[0].Name() != attrID:
		s.attrs = addTo(s.attrs, c.Attributes()[0].Name())
	case s.addAlternatives(c):
	default:
		s.any = true
	}
}

// namesID reports whether a is [id=value] as written: the element of that
// id, as #value names it.
func namesID(a selectors.Attribute) bool {
	return a.Name() == attrID && a.Comparison() == selectors.Equals && a.Case() != selectors.CaseInsensitive
}

// namesClass reports whether a is [class~=value] as written: the elements
// of that class, as .value names them.
func namesClass(a selectors.Attribute) bool {
	return a.Name() == attrClass && a.Comparison() == selectors.Word && a.Case() != selectors.CaseInsensitive
}

// addAlternatives has s hold what the subjects of an :is() or a :where()
// of c can be, when each of them names something, and reports whether
// one did.
func (s *subjects) addAlternatives(c *selectors.Compound) bool {
	for i := range selectors.PseudoClasses(c) {
		p := &selectors.PseudoClasses(c)[i]
		if p.Kind() != selectors.KindIs && p.Kind() != selectors.KindWhere {
			continue
		}
		alternatives := &subjects{}
		for _, sel := range p.Selectors() {
			alternatives.add(selectors.SubjectCompound(sel))
		}
		if alternatives.any {
			continue
		}
		s.merge(alternatives)
		return true
	}
	return false
}

// merge has s hold what o holds too.
func (s *subjects) merge(o *subjects) {
	for k := range o.ids {
		s.ids = addTo(s.ids, k)
	}
	for k := range o.classes {
		s.classes = addTo(s.classes, k)
	}
	for k := range o.attrs {
		s.attrs = addTo(s.attrs, k)
	}
	for k := range o.names {
		s.names = addTo(s.names, k)
	}
	for k := range o.tags {
		if s.tags == nil {
			s.tags = make(map[dom.Tag]bool)
		}
		s.tags[k] = true
	}
}

func addTo(set map[string]bool, k string) map[string]bool {
	if set == nil {
		set = map[string]bool{}
	}
	set[k] = true
	return set
}

// some reports whether s holds anything: an element can be one of the subjects.
func (s *subjects) some() bool {
	return s.any || len(s.ids) > 0 || len(s.classes) > 0 || len(s.attrs) > 0 || len(s.tags) > 0 || len(s.names) > 0
}

// holds reports whether e can be one of the subjects.
func (s *subjects) holds(e *dom.Node) bool {
	if s.any || s.ids[e.ID()] || s.tags[e.Tag()] {
		return true
	}
	if e.Tag() == dom.Unknown && s.names[e.TagName()] {
		return true
	}
	for name := range s.attrs {
		if _, ok := e.Attr(name); ok {
			return true
		}
	}
	return slices.ContainsFunc(e.Classes(), func(c string) bool { return s.classes[c] })
}
