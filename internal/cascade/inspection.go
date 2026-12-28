package cascade

import (
	"maps"
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// Found is one declaration that applies, with the rule it is from.
type Found struct {
	applied
	Sheet *rules.Sheet
	Rule  int
	Hint  bool
	// Agent is set for a rule of a sheet at the default's rank, and BaseStyle for a
	// declaration of a base style of the element.
	Agent, BaseStyle bool
}

// inspection is the cascade of one element, worked out again off the
// frame's own.
type inspection struct {
	t      *Transitions
	m      matcher
	inline []rules.Declaration
}

// ready reports whether n is an element the last Compute styled, or left without a style
// under one that hides it.
func (t *Transitions) ready(n *dom.Node) bool {
	if n == nil || n.IsText() || dom.Generated(n) || t.all == nil {
		return false
	}

	return dom.Data(n).Style != nil || t.hidingAbove(n) != nil
}

// measuring is what a style is measured against: a copy for an answer on the side, whose
// notes nothing reads.
func (t *Transitions) measuring() *measures {
	if t.aside.lending {
		return &t.aside.env
	}

	return &t.env
}

func (t *Transitions) inspect(n *dom.Node) *inspection {
	in := &inspection{t: t, m: matcher{
		defaults: t.defaultCount,
		off:      t.off,
		ranks:    t.ranks,
		env:      t.measuring(),
		best:     map[int]ranked{},
	}}
	if src := n.Style(); src != "" {
		in.inline, _ = StyleReaderPlug.Declared(src, t.browser)
	}
	in.m.hints = appendHints(nil, n, t.hintings, nil)
	if st := dom.Data(n).Style; st != nil {
		// As the restyler matched n: the rules of the native look left out once its
		// appearance is none, the base-select rules in for a select of that appearance.
		in.m.bare = !st.Appearance.Native()
		in.m.baseSelect = n.Tag() == dom.Select && st.Appearance == computed.AppearanceBaseSelect
	}
	return in
}

// found lists the declarations that apply to n as matcher.matched does,
// least important first, each with its rule.
func (in *inspection) found(n *dom.Node) []Found {
	var out []Found
	order := 0
	add := func(f Found) {
		f.order = order
		out = append(out, f)
		order++
	}
	m := &in.m
	for _, d := range appendBaseStyles(nil, n, "") {
		add(Found{applied: applied{Decl: d, level: agentNormal, Inline: true}, BaseStyle: true, Rule: -1})
	}
	for _, hint := range m.hints {
		add(Found{applied: applied{Decl: hint, level: authorNormal, layer: hintLayer}, Hint: true, Rule: -1})
	}
	for si, s := range in.t.all {
		x := &indexed(s).buckets
		m.nextSheet()
		var off []bool
		if m.off != nil {
			off = m.off[si]
		}
		m.tryBuckets(s, x, n, off)
		for _, r := range slices.Sorted(maps.Keys(m.best)) {
			var layer int32
			if l := s.Rules[r].Layer; l > 0 && m.ranks != nil {
				layer = m.ranks[si][l-1]
			}
			decls := s.Rules[r].Declarations()
			for di := range decls {
				d := &decls[di]
				rank := levelOf(si < m.defaults, d.Important())
				won := applied{Decl: d, level: rank, layer: layer, spec: m.best[r].spec, near: m.best[r].near}
				add(Found{applied: won, Sheet: s, Rule: r, Agent: si < m.defaults})
			}
		}
	}
	for _, d := range appendOwn(nil, n, in.inline) {
		add(Found{applied: applied{Decl: d, level: levelOf(false, d.Important()), Inline: true}, Rule: -1})
	}
	slices.SortStableFunc(out, func(a, b Found) int {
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

// InspectedElement is what reading an element's computed values starts from: the
// rules it matches, its cascade, and its custom properties worked out, the most
// of a read on a page with many. Each read starts from a copy of it.
type InspectedElement struct {
	x     ctx
	c     *computed.Computed
	casc  cascaded
	above StyledElement
}

// Read is the element to read values back on, whose style is a copy: a read places
// values in it.
func (s *InspectedElement) Read() ElementRead {
	x := s.x
	x.c = s.c.Clone()

	return readOf(&x)
}

// Declaration is the one that gives the longhand name, nil for none.
func (s *InspectedElement) Declaration(name string) *rules.Declaration {
	return s.casc.longhands[properties.Index[name]]
}

// InheritsFrom is the element whose values it takes where it inherits, no element
// for a root.
func (s *InspectedElement) InheritsFrom() StyledElement { return s.above }

// TakesCurrentColour reports whether the longhand name, which it inherits, is currentcolor on
// the element it inherits from: it is its own colour then, whatever that element's is.
func (s *InspectedElement) TakesCurrentColour(name string) bool {
	shown := dom.Data(s.above.n).Shown
	if shown == nil {
		return false
	}
	if name == "-webkit-text-fill-color" {
		return !shown.TextFilled
	}

	return shown.CurrentColor&longhands[properties.Index[name]].prop.anim.current != 0
}

// OwnInitial is the initial style its document gave itself, nil where it keeps the
// engine's.
func (s *InspectedElement) OwnInitial() *computed.Computed { return s.x.env.ownInitial() }

// InTopLayer reports whether it shows above its document.
func (s *InspectedElement) InTopLayer() bool { return inTopLayer(s.x.node) }

// inspectElement is n inspected, again once the tree or what t holds changed.
func (t *Transitions) inspectElement(n *dom.Node) *InspectedElement {
	if at := [2]uint64{dom.Changes(), t.changes}; at != t.setUpAt || t.setUps == nil {
		t.setUps, t.setUpAt = map[*dom.Node]*InspectedElement{}, at
	}
	if set := t.setUps[n]; set != nil {
		return set
	}
	t.inspected++
	in := t.inspect(n)
	parent := t.env.initialStyle()
	var above StyledElement
	if p := n.Parent(); p != nil && dom.Data(p).Style != nil {
		above = StyledElement{t: t, n: p}
		parent = above.Style()
	}
	casc := in.m.cascade(in.m.matched(n, t.all, in.inline), parent)
	root := n
	for root.Parent() != nil && dom.Data(root.Parent()).Style != nil {
		root = root.Parent()
	}
	set := &InspectedElement{c: dom.Data(n).Style.Clone(), casc: casc, above: above}
	readInColour(set.c, dom.Data(n).Shown)
	x := &set.x
	*x = ctx{c: set.c, parent: parent, em: parent.Font.Size, rem: dom.Data(root).Style.Font.Size, env: in.m.env,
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

// readInColour gives c, a copy of a style to read values of, the colour of shown, the style
// its element shows: what it has as currentcolor is read in it.
func readInColour(c, shown *computed.Computed) {
	if shown == nil || shown.Color == c.Color {
		return
	}
	c.OwnText()
	c.Color = shown.Color
	followCurrent(c, shown.Color)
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
func (t *Transitions) inspectPseudo(n *dom.Node, pseudo string) *InspectedElement {
	in := t.inspect(n)
	// The restyler matches a pseudo-element with the native look's rules in, whatever
	// its element's appearance.
	in.m.bare = false
	parent := dom.Data(n).Style
	root := n
	for root.Parent() != nil && dom.Data(root.Parent()).Style != nil {
		root = root.Parent()
	}
	rem := dom.Data(root).Style.Font.Size

	of := &ctx{c: parent, em: parent.Font.Size, rem: rem, env: in.m.env, sized: true, lined: true}
	boxed := pseudo == "before" || pseudo == "after"
	base := parent
	if boxed {
		// A ::before or ::after starts from a blank style, as the pipeline has it
		// (generated); a marker, a placeholder or a selection from its element's.
		base = computed.Bare()
		base.Start(initial, parent)
	}
	own, styled := of.pseudoFrom(&in.m, n, t.all, pseudo, nil, base)
	if !styled {
		// What no rule styles reads as the blank style, its borders of no style
		// zero as on a box (usedBorders).
		own = base
		usedBorders(own)
	}
	if boxed {
		// The box is blockified as an element's would be, which the pipeline does
		// for it in finish; one that makes no box is read as if it did, as
		// getComputedStyle does.
		box := ctx{c: own, parent: parent, env: in.m.env, node: n, self: true}
		box.display(false)
	}
	set := &InspectedElement{c: own.Clone(), above: StyledElement{t: t, n: n}}
	if own.ColorInherited {
		readInColour(set.c, dom.Data(n).Shown)
	}

	set.casc = in.m.cascadeFor(in.m.matchedFor(n, t.all, nil, pseudo), pseudo, parent)
	set.x = ctx{
		c:      set.c,
		parent: parent,
		em:     parent.Font.Size,
		rem:    rem,
		env:    in.m.env,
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
func (t *Transitions) Declared(n *dom.Node) ([]*rules.Declaration, []*rules.Declaration) {
	if !t.ready(n) {
		return nil, nil
	}
	var found []Found
	t.placing(n, func() { found = t.inspect(n).found(n) })

	var rules, inline []*rules.Declaration
	for _, f := range found {
		switch {
		case f.Hint:
		case f.BaseStyle:
			rules = append(rules, f.Decl)
		case f.Inline:
			inline = append(inline, f.Decl)
		default:
			rules = append(rules, f.Decl)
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

// moving reports whether a transition or an animation of n, or one it takes
// the value of from above, moves the longhand at place i of longhands.
func (t *Transitions) moving(n *dom.Node, i int) bool {
	if t.animated(n, i) {
		return true
	}
	a := t.nodes[n]
	return a != nil && (a.runs[i] != nil || a.carried&paintBits[i] != 0)
}
