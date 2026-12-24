//ember:token-free
package css

import (
	"maps"
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// found is one declaration that applies, with the rule it is from.
type found struct {
	applied
	sheet *Sheet
	rule  int
	hint  bool
	// agent is set for a rule of a sheet at the default's rank.
	agent bool
}

// inspection is the cascade of one element, worked out again off the
// frame's own.
type inspection struct {
	t      *Transitions
	m      matcher
	inline []Declaration
}

// ready reports whether n is an element the last Compute styled.
func (t *Transitions) ready(n *dom.Node) bool {
	return n != nil && !n.IsText() && !n.Generated() && t.all != nil && dom.Data(n).Style != nil
}

// applying lists the declarations that apply to n, least important first, none for
// what the last Compute has not styled.
func (t *Transitions) applying(n *dom.Node) []found {
	if !t.ready(n) {
		return nil
	}

	return t.inspect(n).found(n)
}

func (t *Transitions) inspect(n *dom.Node) *inspection {
	in := &inspection{t: t, m: matcher{
		defaults: t.defaultCount(),
		off:      t.off,
		ranks:    t.ranks,
		env:      &t.env,
		best:     map[int]ranked{},
	}}
	if src := n.Style(); src != "" {
		in.inline, _ = styleReaderPlug.declared(src, t.browser)
	}
	in.m.hints = appendHints(nil, n, t.hintings, nil)
	if st := dom.Data(n).Style; st != nil && n.Tag() == dom.Select {
		in.m.baseSelect = st.Appearance == computed.AppearanceBaseSelect
	}
	return in
}

// found lists the declarations that apply to n as matcher.matched does,
// least important first, each with its rule.
func (in *inspection) found(n *dom.Node) []found {
	var out []found
	order := 0
	add := func(f found) {
		f.order = order
		out = append(out, f)
		order++
	}
	m := &in.m
	for _, hint := range m.hints {
		add(found{applied: applied{decl: hint, level: authorNormal, layer: hintLayer}, hint: true, rule: -1})
	}
	for si, s := range in.t.all {
		x := &indexed(s).buckets
		clear(m.best)
		var off []bool
		if m.off != nil {
			off = m.off[si]
		}
		if id := n.ID(); id != "" {
			m.try(s, x.byID[id], n, off)
		}
		for _, c := range n.Classes() {
			m.try(s, x.byClass[c], n, off)
		}
		m.try(s, x.byTag[n.Tag()], n, off)
		m.try(s, x.any, n, off)
		for _, r := range slices.Sorted(maps.Keys(m.best)) {
			var layer int32
			if l := s.Rules[r].Layer; l > 0 && m.ranks != nil {
				layer = m.ranks[si][l-1]
			}
			decls := s.Rules[r].Declarations()
			for di := range decls {
				d := &decls[di]
				rank := levelOf(si < m.defaults, d.Important())
				won := applied{decl: d, level: rank, layer: layer, spec: m.best[r].spec, near: m.best[r].near}
				add(found{applied: won, sheet: s, rule: r, agent: si < m.defaults})
			}
		}
	}
	for _, d := range appendOwn(nil, n, in.inline) {
		add(found{applied: applied{decl: d, level: levelOf(false, d.Important()), inline: true}, rule: -1})
	}
	slices.SortStableFunc(out, func(a, b found) int {
		switch {
		case a.less(b.applied):
			return -1
		case b.less(a.applied):
			return 1
		}
		return 0
	})
	return out
}

// hintLayer is the layer presentational hints stand in: under every
// other.
const hintLayer = int32(1<<31 - 1)

// inspectedElement is what reading an element's computed values starts from: the
// rules it matches, its cascade, and its custom properties worked out, the most
// of a read on a page with many. Each read starts from a copy of it.
type inspectedElement struct {
	x     ctx
	c     *computed.Computed
	casc  cascaded
	above *dom.Node
}

// read is the element to read values back on, whose style is a copy: a read places
// values in it.
func (s *inspectedElement) read() elementRead {
	x := s.x
	x.c = s.c.Clone()

	return readOf(&x)
}

// declaration is the one that gives the longhand name, nil for none.
func (s *inspectedElement) declaration(name string) *Declaration {
	return s.casc.longhands[orderIndex[name]]
}

// inheritsFrom is the element whose values it takes where it inherits, nil for a
// root.
func (s *inspectedElement) inheritsFrom() *dom.Node { return s.above }

// ownInitial is the initial style its document gave itself, nil where it keeps the
// engine's.
func (s *inspectedElement) ownInitial() *computed.Computed { return s.x.env.ownInitial() }

// inTopLayer reports whether it shows above its document.
func (s *inspectedElement) inTopLayer() bool { return inTopLayer(s.x.node) }

// inspectElement is n inspected, again once the tree or what t holds changed.
func (t *Transitions) inspectElement(n *dom.Node) *inspectedElement {
	if at := [2]uint64{dom.Changes(), t.changes}; at != t.setUpAt || t.setUps == nil {
		t.setUps, t.setUpAt = map[*dom.Node]*inspectedElement{}, at
	}
	if set := t.setUps[n]; set != nil {
		return set
	}
	t.inspected++
	in := t.inspect(n)
	parent := t.env.initialStyle()
	above := n.Parent()
	if above != nil && dom.Data(above).Style != nil {
		parent = dom.Data(above).Style
	} else {
		above = nil
	}
	casc := in.m.cascade(in.m.matched(n, t.all, in.inline), parent)
	root := n
	for root.Parent() != nil && dom.Data(root.Parent()).Style != nil {
		root = root.Parent()
	}
	set := &inspectedElement{c: dom.Data(n).Style.Clone(), casc: casc, above: above}
	x := &set.x
	*x = ctx{c: set.c, parent: parent, em: parent.Font.Size, rem: dom.Data(root).Style.Font.Size, env: &t.env,
		root: root == n, node: n, flow: casc.flow}
	x.customs(casc)
	if over := shownCustoms(x.c, dom.Data(n).Shown); len(over) > 0 {
		x.over = over
		x.customs(casc)
	}
	x.em, x.sized, x.lined = set.c.Font.Size, true, true
	t.setUps[n] = set
	return set
}

// shownCustoms are the custom properties shown, the style n shows,
// holds otherwise than c, its declarations' style: as its animations
// and transitions move them, so the longhands reading them read what is
// shown.
func shownCustoms(c, shown *computed.Computed) []override {
	if shown == nil {
		return nil
	}
	var over []override
	for name, value := range shown.Customs.All() {
		have, ok := c.Customs.Get(name)
		if ok && have == value {
			continue
		}
		over = append(over, override{index: -1, custom: name, value: value.Value, tainted: value.Tainted})
	}
	for name := range c.Customs.Names() {
		if _, ok := shown.Customs.Get(name); !ok {
			over = append(over, override{index: -1, custom: name, unset: true})
		}
	}
	return over
}

// inspectPseudo is inspectElement for n's pseudo-element pseudo, whose parent is n.
// It is not kept.
func (t *Transitions) inspectPseudo(n *dom.Node, pseudo string) *inspectedElement {
	in := t.inspect(n)
	parent := dom.Data(n).Style
	root := n
	for root.Parent() != nil && dom.Data(root.Parent()).Style != nil {
		root = root.Parent()
	}
	rem := dom.Data(root).Style.Font.Size

	of := &ctx{c: parent, em: parent.Font.Size, rem: rem, env: &t.env, sized: true, lined: true}
	own, styled := of.pseudo(&in.m, n, t.all, pseudo, nil)
	if !styled {
		own = parent
	}
	set := &inspectedElement{c: own.Clone(), above: n}

	set.casc = in.m.cascadeFor(in.m.matchedFor(n, t.all, nil, pseudo), pseudo, parent)
	set.x = ctx{
		c:      set.c,
		parent: parent,
		em:     parent.Font.Size,
		rem:    rem,
		env:    &t.env,
		node:   n,
		flow:   set.casc.flow,
	}
	set.x.customs(set.casc)
	set.x.em, set.x.sized, set.x.lined = set.c.Font.Size, true, true

	return set
}

// Declared is what the rules that match the element n declare, ember's
// own and the Document's, and what its style attribute declares, each
// declaration as the cascade found it: the rules' from the weakest, the
// hints out, custom properties in. It is what Chrome's copy merges into
// an element's style attribute (DeclaredOf folds a list as that block),
// where ember's own sheet stands for the page's: a paste knows nothing of
// it. The declarations are the sheets' own: read them before the next
// change of a sheet, never write them, never keep them. Both are nil for
// a text node and for an element not yet styled.
func (t *Transitions) Declared(n *dom.Node) ([]*Declaration, []*Declaration) {
	if !t.ready(n) {
		return nil, nil
	}
	var rules, inline []*Declaration
	for _, f := range t.inspect(n).found(n) {
		switch {
		case f.hint:
		case f.inline:
			inline = append(inline, f.decl)
		default:
			rules = append(rules, f.decl)
		}
	}

	return rules, inline
}

// shownOf is the style n shows, its transitions and animations in it.
func shownOf(n *dom.Node) *computed.Computed {
	data := dom.Data(n)
	if data.Shown != nil {
		return data.Shown
	}

	return data.Style
}

// movingStyle is the style n shows while a transition or an animation of it moves
// the longhand name, false while none does.
func (t *Transitions) movingStyle(n *dom.Node, name string) (*computed.Computed, bool) {
	place, known := orderIndex[name]
	if !known || !t.moving(n, place) {
		return nil, false
	}

	return shownOf(n), true
}

// moving reports whether a transition or an animation of n moves the
// longhand at place i of longhands.
func (t *Transitions) moving(n *dom.Node, i int) bool {
	if t.animated(n, i) {
		return true
	}
	a := t.nodes[n]
	return a != nil && a.runs[i] != nil
}
