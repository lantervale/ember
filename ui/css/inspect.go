package css

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/internal/selectors"
	"github.com/lantervale/ember/ui/internal/values"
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
	in.m.hints = hints(n)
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
	for i := range in.inline {
		d := &in.inline[i]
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

func mapKeys(m map[int]ranked) func(yield func(int) bool) {
	return func(yield func(int) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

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

// inlinifiedFixed writes the display of a box a ruby inlinified, c its
// style, as it computes there: block as inline-block, flex, grid and
// table as their inline forms.
func inlinifiedFixed(out map[string]cascadedValue, c *computed.Computed) {
	v, asked := out[propDisplay]
	if !asked {
		return
	}
	inline := map[string]computed.Display{
		kwBlock:   computed.InlineBlock,
		kwFlex:    computed.InlineFlex,
		shortGrid: computed.InlineGrid,
		"table":   computed.InlineBlock,
	}
	if d, ok := inline[v.text]; ok && c.Display == d {
		out[propDisplay] = cascadedValue{text: "inline-" + v.text, declared: v.declared}
	}
}

// topLayerFixed writes the display and position of an element of the top
// layer, or of a ::backdrop, as they compute there: display: contents as
// block, a static, relative or sticky position as absolute.
func topLayerFixed(out map[string]cascadedValue) {
	if v, asked := out[propDisplay]; asked && v.text == "contents" {
		out[propDisplay] = cascadedValue{text: kwBlock}
	}
	if v, asked := out["position"]; asked {
		switch v.text {
		case kwStatic, "relative", "sticky":
			out["position"] = cascadedValue{text: "absolute"}
		}
	}
}

// markerFixed are the values a ::marker computes to whatever its list
// item's: Chrome neither inherits them nor lets a rule set them.
//
//nolint:gochecknoglobals // lookup table
var markerFixed = map[string]string{propTextIndent: zeroPx, propTextAlign: kwStart}

// valuesOf is the value of each of names that casc's declarations give
// the style x computes, and the names of those that inherit instead.
func valuesOf(x *ctx, casc cascaded, names []string) (map[string]cascadedValue, []string) {
	c := x.c
	out := make(map[string]cascadedValue, len(names))
	var inherited []string
	for _, name := range names {
		d := casc.longhands[orderIndex[name]]
		v, kw := x.declaredValue(name, d)
		switch {
		case kw == kwInherit, kw == kwUnset && properties[name].inherited:
			inherited = append(inherited, name)
		case borderSides[name] != nil:
			width := borderSides[name](c)
			out[name] = cascadedValue{text: pixels(float64(width)), declared: kw == ""}
		case kw != "" && isAlignLonghand(name):
			out[name] = cascadedValue{text: alignComputed(properties[name].initial)}
		case kw != "" && colored[name] && properties[name].initial == kwCurrentColor:
			out[name] = cascadedValue{text: elementColour(c)}
		case kw != "":
			out[name] = cascadedValue{text: x.env.initialText(name)}
		case name == propFontSize:
			out[name] = cascadedValue{text: pixels(float64(c.Font.Size)), declared: true}
		case name == propOutlineWidth:
			// snapped to device pixels as a border's, a width under one to one
			longhands[orderIndex[name]].prop.readAndPlace(x, v)
			out[name] = cascadedValue{text: pixels(float64(x.env.snap(c.OutlineWidth, true))), declared: true}
		case name == propFlexWrap:
			out[name] = cascadedValue{text: flexWrapText[flexWrapOf(v)], declared: true}
		case name == propFlexLineCount:
			count, _ := readWhole(v[0])
			out[name] = cascadedValue{text: strconv.Itoa(x.resolveLineCount(count)), declared: true}
		case percentRandom(v) && !colored[name]:
			// a random() left for a percentage, as Chrome keeps it
			out[name] = cascadedValue{text: x.randomComputedText(v), declared: true}
		case writtenFromStyle[name] && colored[name]:
			inItsScheme := inScheme(v, c.Dark)
			out[name] = cascadedValue{text: x.fromStyle(name, inItsScheme), declared: true}
		case writtenFromStyle[name]:
			out[name] = cascadedValue{text: x.fromStyle(name, v), declared: true}
		case colored[name]:
			current := currentColourOf(c)
			inItsScheme := inScheme(v, c.Dark)
			resolved := computedColours(withCurrentColour(inItsScheme, current))
			out[name] = cascadedValue{text: x.written(resolved), declared: true}
		case isAlignLonghand(name):
			out[name] = cascadedValue{text: alignComputed(x.written(v)), declared: true}
		default:
			out[name] = cascadedValue{text: x.computedText(name, v), declared: true}
		}
	}
	return out, inherited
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

// declaredValue is the value d gives the longhand name, as ctx.apply
// reads it, or the global keyword that stands in its place: unset for
// no declaration and for a value that cannot be read.
func (x *ctx) declaredValue(name string, d *Declaration) ([]Component, string) {
	if d == nil {
		return nil, kwUnset
	}
	v, ok := x.valueOf(name, d)
	if !ok || len(items(v)) == 0 {
		return nil, kwUnset
	}
	v = items(v)
	if kw := globalKeyword(v); kw != "" {
		return nil, kw
	}
	if hasVar(sourceOf(d).value) {
		if chk := checks[name]; chk != nil && chk(v) != nil {
			return nil, kwUnset
		}
	}
	return v, ""
}

// elementColour is the colour of the element whose style s is, in
// hexadecimal: what currentcolor computes to.
func elementColour(s *computed.Computed) string {
	write := colourOf(textColorOf)
	return write(s)
}

// currentColourOf is elementColour as a hash component.
func currentColourOf(s *computed.Computed) Component {
	written := elementColour(s)
	digits := strings.TrimPrefix(written, "#")
	return Component{Token: Token{Kind: Hash, Text: digits}}
}

// withCurrentColour is v with current, the element's colour, in place of
// each currentcolor among its components, and within a relative colour,
// at any depth, whose colour it then makes.
func withCurrentColour(v []Component, current Component) []Component {
	out := make([]Component, len(v))
	for i, c := range v {
		out[i] = c
		if isWord(c, kwCurrentColor) {
			out[i] = current
		}
		if c.Kind == Function && hasWord(c.Args, "from") {
			out[i].Args = withCurrentColourDeep(c.Args, current)
		}
	}
	return out
}

// withCurrentColourDeep is withCurrentColour into every function of v.
func withCurrentColourDeep(v []Component, current Component) []Component {
	out := withCurrentColour(v, current)
	for i, c := range out {
		if c.Kind == Function {
			out[i].Args = withCurrentColourDeep(c.Args, current)
		}
	}
	return out
}

// computedColours is v with each colour given as its computed value: one
// of sRGB's legacy syntax (a named colour, transparent, rgb(), hsl() or
// hwb()) in hexadecimal, one of another space (lab(), lch(), oklab(),
// oklch(), color()) written in it. A legacy colour with a channel left
// none, and a colour relative to another, stay as written. The colours
// in a gap rule's repeat() are computed alike.
func computedColours(v []Component) []Component {
	out := make([]Component, len(v))
	for i, c := range v {
		out[i] = c
		if isRepeat(c) {
			out[i].Args = computedColours(c.Args)
		}
		if hex, ok := legacyHex(c); ok {
			out[i] = hex
		}
		if written, ok := ownSpace(c); ok {
			out[i] = written
		}
		if mixed, ok := mixedColour(c); ok {
			out[i] = mixed
		}
		if hex, ok := contrastHex(c); ok {
			out[i] = hex
		}
		if made, ok := relativeColour(c); ok {
			out[i] = made
		}
	}
	return out
}

// mixedColour is a color-mix() as its colour computes: in color(srgb)
// when mixed in sRGB, hsl or hwb, else in the function of the space it is
// mixed in. A mix of currentcolor stays as written, as the element's
// colour is not known here.
func mixedColour(c Component) (Component, bool) {
	if c.Kind != Function || !strings.EqualFold(c.Text, "color-mix") {
		return Component{}, false
	}
	written := strings.ToLower(c.String())
	if strings.Contains(written, kwCurrentColor) {
		return Component{}, false
	}
	col, err := colourParser{}.read(c)
	if err != nil {
		return Component{}, false
	}
	if col.Space == spaceHSL || col.Space == spaceHWB {
		col = col.To(spaceSRGB)
	}
	mixed := Component{Token: Token{Kind: Ident, Text: computedColourText(col)}}
	return mixed, true
}

// relativeColour is a relative colour (a function's from) as the colour
// it makes computes: one of rgb(), hsl() or hwb() as legacyComputed
// writes it, one of another function or of color() in it. A colour made
// from currentcolor stays as written, the element's colour not given.
func relativeColour(c Component) (Component, bool) {
	if c.Kind != Function || !hasWord(c.Args, "from") {
		return Component{}, false
	}
	written := strings.ToLower(c.String())
	if strings.Contains(written, kwCurrentColor) {
		return Component{}, false
	}
	col, err := colourParser{}.read(c)
	if err != nil {
		return Component{}, false
	}
	text := computedColourText(col)
	if legacyColorFunction(strings.ToLower(c.Text)) {
		text = legacyComputedText(col)
	}
	made := Component{Token: Token{Kind: Ident, Text: text}}
	return made, true
}

func ownSpace(c Component) (Component, bool) {
	if c.Kind != Function || !modernColorFunction(strings.ToLower(c.Text)) {
		return Component{}, false
	}
	if hasWord(c.Args, "from") {
		return Component{}, false
	}
	col, err := colourParser{}.read(c)
	if err != nil {
		return Component{}, false
	}
	written := Component{Token: Token{Kind: Ident, Text: computedColourText(col)}}
	return written, true
}

func legacyHex(c Component) (Component, bool) {
	switch {
	case c.Kind == Ident && !isNamedColour(c.Text):
		return Component{}, false
	case c.Kind == Function && !legacyColorFunction(strings.ToLower(c.Text)):
		return Component{}, false
	case c.Kind == Function && hasWord(c.Args, "none", "from"):
		return Component{}, false
	case c.Kind != Ident && c.Kind != Function:
		return Component{}, false
	}
	col, err := parseColor(c)
	if err != nil {
		return Component{}, false
	}
	hex := Component{Token: Token{Kind: Hash, Text: hexDigits(col)}}
	return hex, true
}

func isNamedColour(name string) bool {
	lower := strings.ToLower(name)
	if lower == "transparent" {
		return true
	}
	_, ok := values.NamedColour(lower)
	return ok
}

func hasWord(args []Component, words ...string) bool {
	for _, a := range args {
		if isWord(a, words...) {
			return true
		}
	}
	return false
}

// hexDigits is col in hexadecimal, its alpha only when it is not opaque.
func hexDigits(col Color) string {
	channel := func(v float64) int {
		clamped := math.Min(1, math.Max(0, v))
		return eightBit(clamped)
	}
	rgb := fmt.Sprintf("%02x%02x%02x", channel(col.R), channel(col.G), channel(col.B))
	if col.A >= 1 {
		return rgb
	}
	return rgb + fmt.Sprintf("%02x", channel(col.A))
}

// computedText is v, the value of the property name, as getComputedStyle
// writes it.
func (x *ctx) computedText(name string, v []Component) string {
	if name == propPositionArea {
		return areaText(v, true)
	}
	if name == propTemplateAreas {
		return areasSpecified(v)
	}
	if len(v) == 1 && v[0].Kind == Ident {
		if width, ok := keywordWidth(name, v[0].Text); ok {
			return width
		}
	}
	if name == kwContent {
		v = x.attrStrings(v)
	}
	if name == propColumnRuleWidth || name == propRowRuleWidth {
		return x.writtenWidths(name, v)
	}
	if len(v) == 1 {
		if text, ok := x.mathValueText(name, v[0]); ok {
			return text
		}
	}
	return x.written(zeroAsLength(name, v))
}

// attrStrings is content's value v with each attr() of a name alone,
// which content reads itself as it is generated, written as the string
// of the element's attribute, as Chrome's computed value has it.
func (x *ctx) attrStrings(v []Component) []Component {
	if x.node == nil {
		return v
	}
	out := make([]Component, len(v))
	for i, c := range v {
		out[i] = c
		args := trim(c.Args)
		if c.Kind != Function || !strings.EqualFold(c.Text, "attr") || len(args) != 1 || args[0].Kind != Ident {
			continue
		}
		text, _ := x.node.Attr(args[0].Text)
		out[i] = Component{Token: Token{Kind: String, Text: text}}
	}
	return out
}

// initialText is initialText with the Document's own initial
// font-family.
func (m *measures) initialText(name string) string {
	if name == propFontFamily && m.initial != nil {
		return FontFamily(m.initial.Font.Family)
	}
	return initialText(name)
}

// initialText is the longhand name's initial value as getComputedStyle
// writes it.
func initialText(name string) string {
	initial := properties[name].initial
	if initial == "0" && takesLength(name) {
		return zeroPx
	}
	if width, ok := keywordWidth(name, initial); ok {
		return width
	}
	return initial
}

// borderSides read each physical border width, top, right, bottom and
// left as border-width names them, as used: 0 where its style is none,
// as Chrome computes it.
//
//nolint:gochecknoglobals // lookup table
var borderSides = func() map[string]func(*computed.Computed) float32 {
	sides := []func(*computed.Computed) float32{
		func(c *computed.Computed) float32 { return c.Border.Top },
		func(c *computed.Computed) float32 { return c.Border.Right },
		func(c *computed.Computed) float32 { return c.Border.Bottom },
		func(c *computed.Computed) float32 { return c.Border.Left },
	}
	out := map[string]func(*computed.Computed) float32{}
	for i, name := range shorthands["border-width"] {
		out[name] = sides[i]
	}
	return out
}()

// widthKeywords are the lengths thin, medium and thick compute to.
//
//nolint:gochecknoglobals // lookup table
var widthKeywords = map[string]string{kwThin: "1px", kwMedium: "3px", kwThick: "5px"}

// ruleWidths are the line widths besides a border's.
//
//nolint:gochecknoglobals // lookup table
var ruleWidths = map[string]bool{propOutlineWidth: true, propColumnRuleWidth: true, propRowRuleWidth: true}

// keywordWidth is the length a width keyword word computes to for the
// line width longhand name, false for another word or longhand.
func keywordWidth(name, word string) (string, bool) {
	border := strings.HasPrefix(name, "border-") && strings.HasSuffix(name, "-width") && name != propBorderImageWidth
	if !border && !ruleWidths[name] {
		return "", false
	}
	width, ok := widthKeywords[strings.ToLower(word)]
	return width, ok
}

// zeroAsLength is v with a bare 0 given as 0px where the longhand name
// takes a length, as a computed length is written.
func zeroAsLength(name string, v []Component) []Component {
	if len(v) != 1 || v[0].Kind != Number || v[0].Num != 0 || !takesLength(name) {
		return v
	}
	zero := Component{Token: Token{Kind: Dimension, Text: "0", Num: 0, Unit: "px"}}
	return []Component{zero}
}

// writtenWidths is written for the longhand name's list of widths, as a
// gap rule's: a keyword or a calculation of lengths in it is its px as
// well, never under 0, inside a repeat() too, as Chrome computes it.
func (x *ctx) writtenWidths(name string, v []Component) string {
	resolved := make([]Component, len(v))
	for i, c := range v {
		resolved[i] = x.resolvedWidth(name, c)
	}

	return x.written(resolved)
}

// resolvedWidth is c with a keyword or a calculation of lengths worked out
// to its px, never under 0, itself or in its repeat().
func (x *ctx) resolvedWidth(name string, c Component) Component {
	if c.Kind == Ident {
		if width, ok := keywordWidth(name, c.Text); ok {
			c.Text = width
		}
		return c
	}
	if c.Kind != Function {
		return c
	}
	if strings.EqualFold(c.Text, kwRepeat) {
		c.Text = kwRepeat + "(" + x.writtenWidths(name, items(c.Args)) + ")"
		c.Kind = Ident
		return c
	}
	d, err := parseDim(c)
	if err != nil || d.Type() != typeLength || d.HasPercent() {
		return c
	}
	px := max(d.Absolute(x.units(&d)).Px, 0)

	return Component{Token: Token{Kind: Dimension, Text: decimal(float32(px)), Num: px, Unit: "px"}}
}

// written is v as CSS, its lengths in px.
func (x *ctx) written(v []Component) string {
	var b strings.Builder
	for i, c := range v {
		if i > 0 && c.Kind != Comma {
			b.WriteByte(' ')
		}
		if c.Kind == Dimension {
			if d, err := parseDim(c); err == nil && !d.IsFlex() {
				b.WriteString(pixels(d.Absolute(x.units(&d)).Px))
				continue
			}
		}
		b.WriteString(c.String())
	}
	return b.String()
}

// pixels writes a computed length in px as Chrome does, six significant
// digits.
func pixels(px float64) string {
	return decimal(float32(px)) + "px"
}
