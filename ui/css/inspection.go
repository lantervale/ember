//ember:token-free
package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// Origin is where the declarations of a Match come from.
type Origin uint8

const (
	// Author is a rule of one of the Document's sheets.
	Author Origin = iota
	// Agent is a rule of ember's own sheet.
	Agent
	// Inline is the element's style attribute.
	Inline
	// Hint is what the element's presentational attributes stand for, a
	// picture's width and height.
	Hint
)

// Match is one source of declarations that apply to an element: a rule
// one of whose selectors matches it, its style attribute, or its
// presentational attributes.
type Match struct {
	Origin Origin
	// Sheet is the rule's sheet, the one an @import brought it from for
	// an imported rule, nil for what is no rule.
	Sheet *Sheet
	// Selector is the rule's selectors as CSS, "" for what is no rule.
	Selector string
	// Pos is where the rule opens in its sheet.
	Pos Pos
	// Media are the @media rules the rule stands in, the outermost
	// first, and Layer its cascade layer's full name, "" in none or in
	// one without a name.
	Media []string
	Layer string
	// Containers are the @container rules it stands in, the outermost
	// first, as written.
	Containers []string
	// Scopes are the preludes of the @scope rules it stands in, the
	// outermost first, as written.
	Scopes []string
	// Declarations are what it declares, in the order written.
	Declarations []MatchedDeclaration
}

// MatchedDeclaration is one declaration of a Match.
type MatchedDeclaration struct {
	Name string
	// Value is the value as written, a var() not replaced.
	Value     string
	Important bool
	Pos       Pos
	// Overridden is set when a stronger declaration sets every property
	// this one does.
	Overridden bool
}

// Property is one property of an element after the cascade.
type Property struct {
	Name string
	// Value is the winning declaration's value for the property, a
	// shorthand's part of it, with every var() replaced and its lengths
	// in px; the parent's where it inherits, the initial value otherwise.
	// Keywords, colours, percentages and functions stay as written.
	Value string
	// Declared is set when a declaration gave the value, on the element
	// or on the ancestor it inherits it from.
	Declared bool
}

// found is one declaration that applies, with the rule it is from.
type found struct {
	applied
	sheet *Sheet
	rule  int
	hint  bool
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

func (t *Transitions) inspect(n *dom.Node) *inspection {
	in := &inspection{t: t, m: matcher{
		defaults: t.defaultCount(),
		off:      t.off,
		ranks:    t.ranks,
		env:      &t.env,
		best:     map[int]ranked{},
	}}
	if src := n.Style(); src != "" {
		p := parser{toks: Tokenize(src), browser: t.browser}
		in.inline, _ = p.inline()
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
		for _, r := range slices.Sorted(mapKeys(m.best)) {
			var layer int32
			if l := s.Rules[r].Layer; l > 0 && m.ranks != nil {
				layer = m.ranks[si][l-1]
			}
			decls := s.Rules[r].Declarations()
			for di := range decls {
				d := &decls[di]
				rank := levelOf(si < m.defaults, d.Important())
				won := applied{decl: d, level: rank, layer: layer, spec: m.best[r].spec, near: m.best[r].near}
				add(found{applied: won, sheet: s, rule: r})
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

// sets are the properties d sets: its longhands, or itself.
func sets(d *Declaration) []string {
	if long, ok := shorthands[d.Name()]; ok {
		return long
	}
	return []string{d.Name()}
}

// Matched is what applies to the element n as the last Compute found
// it, the strongest first: each rule of the sheets one of whose
// selectors matches it and whose @media rules hold, its style attribute
// and its presentational attributes, with the declarations a stronger
// one overrides marked. A rule's place is its strongest declaration's.
// It is empty for a text node and for an element Compute has not styled.
// Rules of pseudo-elements are left out.
func (t *Transitions) Matched(n *dom.Node) []Match {
	if !t.ready(n) {
		return nil
	}
	list := t.inspect(n).found(n)
	winner := map[string]*Declaration{}
	for _, f := range list {
		for _, name := range sets(f.decl) {
			winner[name] = f.decl
		}
	}
	type key struct {
		sheet        *Sheet
		rule         int
		inline, hint bool
	}
	at := map[key]int{}
	var out []Match
	for _, f := range slices.Backward(list) {
		k := key{f.sheet, f.rule, f.inline, f.hint}
		if _, seen := at[k]; seen {
			continue
		}
		at[k] = len(out)
		out = append(out, t.match(f))
	}
	for _, f := range list {
		m := &out[at[key{f.sheet, f.rule, f.inline, f.hint}]]
		d := f.decl
		m.Declarations = append(m.Declarations, MatchedDeclaration{
			Name: d.Name(), Value: declaredValue(d), Important: d.Important(), Pos: d.Pos(),
			Overridden: !slices.ContainsFunc(sets(d), func(name string) bool { return winner[name] == d }),
		})
	}
	for i := range out {
		slices.SortStableFunc(out[i].Declarations, func(a, b MatchedDeclaration) int {
			if a.Pos.Line != b.Pos.Line {
				return a.Pos.Line - b.Pos.Line
			}
			return a.Pos.Col - b.Pos.Col
		})
	}
	return out
}

// match is the Match f's declaration is of, without its declarations.
func (t *Transitions) match(f found) Match {
	switch {
	case f.inline:
		return Match{Origin: Inline}
	case f.hint:
		return Match{Origin: Hint}
	}
	s, r := f.sheet, &f.sheet.Rules[f.rule]
	m := Match{Sheet: s, Pos: r.Pos()}
	if r.In != nil {
		m.Sheet = r.In
	}
	if slices.Contains(t.all[:t.defaultCount()], s) {
		m.Origin = Agent
	}
	written := make([]string, len(r.Selectors()))
	for i, sel := range r.Selectors() {
		written[i] = selectorWritten(sel)
	}
	m.Selector = strings.Join(written, ", ")
	for _, i := range r.Media {
		m.Media = append(m.Media, s.Media[i].Written())
	}
	for _, c := range r.Containers() {
		m.Containers = append(m.Containers, c.Written())
	}
	for _, sc := range rules.ScopeChain(r.Scope()) {
		m.Scopes = append(m.Scopes, sc.Written())
	}
	if r.Layer > 0 && !strings.Contains(s.Layers[r.Layer-1], anonymous) {
		m.Layer = s.Layers[r.Layer-1]
	}
	return m
}

// longhandNames are the longhands by name.
//
//nolint:gochecknoglobals // derived from the properties
var longhandNames = slices.Sorted(func(yield func(string) bool) {
	for name := range properties {
		if !yield(name) {
			return
		}
	}
})

// Computed is every longhand of the element n after the cascade, by
// name, then its custom properties: see Property for what a value is.
// It is empty for a text node and for an element Compute has not styled.
func (t *Transitions) Computed(n *dom.Node) []Property {
	if !t.ready(n) {
		return nil
	}
	values := t.cascaded(n, longhandNames)
	out := make([]Property, 0, len(longhandNames))
	for _, name := range longhandNames {
		out = append(out, Property{Name: name, Value: values[name].text, Declared: values[name].declared})
	}
	customs := dom.Data(n).Style.Customs
	for _, name := range slices.Sorted(customs.Names()) {
		custom, _ := customs.Get(name)
		out = append(out, Property{Name: name, Value: customValueText(custom.Value), Declared: true})
	}
	return out
}

// plainName is the plain property a vendor's name stands for where the
// vendor reads it so (-webkit-appearance), name as it is otherwise.
func plainName(name string) string {
	v, rest := vendorOf(name)
	if v == nil {
		return name
	}
	plain, _ := v.property(rest)
	if plain == "" {
		return name
	}
	return plain
}

// ComputedValue is the one property name of Computed, a longhand or a
// custom property, a logical longhand being the physical one it stands
// for on n; false for another name and where Computed is empty.
// It costs the cascade of n alone unless the property is inherited.
func (t *Transitions) ComputedValue(n *dom.Node, name string) (string, bool) {
	if !t.ready(n) {
		return "", false
	}
	if strings.HasPrefix(name, "--") {
		v, ok := dom.Data(n).Style.Customs.Get(name)
		return customValueText(v.Value), ok
	}
	if _, ok := shorthandText[name]; ok {
		return t.shorthandValue(n, name)
	}
	name = plainName(name)
	if _, ok := logical[name]; ok {
		f := flowOf(dom.Data(n).Style)
		name = physical(name, f)
	}
	if _, ok := properties[name]; !ok {
		return "", false
	}
	return t.cascaded(n, []string{name})[name].text, true
}

type cascadedValue struct {
	text     string
	declared bool
}

// cascaded is the value of each of names on n: its own where a
// declaration of n gives one, its parent's where it inherits. One
// inspection is a pass of its own: a rule's :has() on an ancestor is
// answered once and the places of 50,000 siblings found once, as in a
// restyle, where getComputedStyle asks for one property.
func (t *Transitions) cascaded(n *dom.Node, names []string) map[string]cascadedValue {
	selectors.BeginPass()
	defer selectors.EndPass()

	set := t.setUp(n)
	x, c := set.x, set.c.Clone()
	x.c = c
	out, inherited := valuesOf(&x, set.casc, names)
	t.inherit(set.above, inherited, out)
	inlinifiedFixed(out, x.c)
	t.moved(n, names, out)
	if inTopLayer(n) {
		topLayerFixed(out)
	}
	return out
}

// setUp is what reading n's computed values starts from: the rules it
// matches, its cascade, and its custom properties worked out, the most
// of a read on a page with many. Each read starts from a copy of it.
type setUp struct {
	x     ctx
	c     *computed.Computed
	casc  cascaded
	above *dom.Node
}

// setUp is n's, set up again once the tree or what t holds changed.
func (t *Transitions) setUp(n *dom.Node) *setUp {
	if at := [2]uint64{dom.Changes(), t.changes}; at != t.setUpAt || t.setUps == nil {
		t.setUps, t.setUpAt = map[*dom.Node]*setUp{}, at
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
	set := &setUp{c: dom.Data(n).Style.Clone(), casc: casc, above: above}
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

// PseudoValue is ComputedValue for n's pseudo-element pseudo, named
// without its colons: what its own rules give the longhands it takes,
// the others n's where they inherit, initial otherwise. False for a
// pseudo-element ui does not know, a shorthand and a custom property.
func (t *Transitions) PseudoValue(n *dom.Node, pseudo, name string) (string, bool) {
	if _, known := pseudoElements[pseudo]; !known || !t.ready(n) {
		return "", false
	}
	name = plainName(name)
	if _, ok := properties[name]; !ok {
		return "", false
	}
	return t.pseudoCascaded(n, pseudo, []string{name})[name].text, true
}

// pseudoCascaded is cascaded for n's pseudo-element pseudo, whose
// parent is n.
func (t *Transitions) pseudoCascaded(n *dom.Node, pseudo string, names []string) map[string]cascadedValue {
	selectors.BeginPass()
	defer selectors.EndPass()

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
	c := own.Clone()

	casc := in.m.cascadeFor(in.m.matchedFor(n, t.all, nil, pseudo), pseudo, parent)
	x := &ctx{c: c, parent: parent, em: parent.Font.Size, rem: rem, env: &t.env, node: n, flow: casc.flow}
	x.customs(casc)
	x.em, x.sized, x.lined = c.Font.Size, true, true

	out, inherited := valuesOf(x, casc, names)
	t.inherit(n, inherited, out)
	if pseudo == kwMarker {
		for name, text := range markerFixed {
			if _, asked := out[name]; asked {
				out[name] = cascadedValue{text: text}
			}
		}
	}
	if pseudo == kwBackdrop {
		topLayerFixed(out)
	}
	return out
}

// inherit writes into out the value of each of names on above, the
// element they inherit from: their initial values where there is none.
func (t *Transitions) inherit(above *dom.Node, names []string, out map[string]cascadedValue) {
	switch {
	case len(names) == 0:
	case above == nil:
		for _, name := range names {
			out[name] = cascadedValue{text: t.env.initialText(name)}
			if isAlignLonghand(name) {
				out[name] = cascadedValue{text: alignComputed(properties[name].initial)}
			}
		}
	default:
		from := t.cascaded(above, names)
		for _, name := range names {
			out[name] = from[name]
		}
	}
}

// Declared is one property as a rule or a style attribute declares it,
// its value written as Chrome writes a declaration block's text: keywords
// in lower case, a length of 0 as 0px, a hex or functional colour as
// rgb(), commas and spaces as Chrome puts them. A shorthand of sides
// stands as its longhands, so that a block folds them back as Chrome
// does (decision 0224).
type Declared struct {
	Name, Value string
	Important   bool
	// Percent is set on a value that is one percentage, which a copy
	// writes as the element's computed value.
	Percent bool
}

// Declared is what the rules that match the element n declare, ember's
// own and the Document's, and what its style attribute declares: each
// property once, where its first declaration puts it, with the value of
// the last, the rules taken from the weakest. It is what Chrome's copy
// merges into an element's style attribute, where ember's own sheet
// stands for the page's: a paste knows nothing of it. Both are empty
// for a text node and for an element not yet styled.
func (t *Transitions) Declared(n *dom.Node) ([]Declared, []Declared) {
	if !t.ready(n) {
		return nil, nil
	}
	var rules, inline []Declared
	for _, f := range t.inspect(n).found(n) {
		switch {
		case f.hint:
		case f.inline:
			inline = declare(inline, f.decl)
		default:
			rules = declare(rules, f.decl)
		}
	}
	return rules, inline
}

// declare sets the longhands of d in list, in place where list has one,
// else after it.
func declare(list []Declared, d *Declaration) []Declared {
	if strings.HasPrefix(d.Name(), "--") {
		return list
	}
	for _, p := range declaredSides(d) {
		p.Important = d.Important()
		i := 0
		for i < len(list) && list[i].Name != p.Name {
			i++
		}
		if i == len(list) {
			list = append(list, p)
		} else {
			list[i] = p
		}
	}
	return list
}

// moved writes into out the value of each of names a transition or an
// animation of n moves.
func (t *Transitions) moved(n *dom.Node, names []string, out map[string]cascadedValue) {
	for _, name := range names {
		text, ok := t.movingValue(n, name)
		if ok {
			out[name] = cascadedValue{text: text, declared: true}
		}
	}
}

// movingValue is the value of the longhand name on n while a transition
// or an animation moves it, false while none does or it cannot be
// written.
func (t *Transitions) movingValue(n *dom.Node, name string) (string, bool) {
	i, ok := orderIndex[name]
	if !ok || !t.moving(n, i) {
		return "", false
	}
	write := movingText[name]
	if write == nil {
		write = func(c *computed.Computed) string { return writtenMoving(i, c) }
	}
	shown := dom.Data(n).Shown
	if shown == nil {
		shown = dom.Data(n).Style
	}
	text := write(shown)
	return text, text != ""
}

// writtenMoving is the value c holds of the longhand at place i as
// getComputedStyle writes it while the longhand moves, "" for one with no text.
func writtenMoving(i int, c *computed.Computed) string {
	value := longhands[i].prop.value
	if value == nil {
		return ""
	}

	return longhandLanguages[i].moving(value(c))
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
