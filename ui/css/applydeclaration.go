package css

import (
	"sync"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// parsedVar is an inherited custom property's text as components. The
// same few texts come back for every element, so they are parsed once;
// the components are shared and never changed.
func parsedVar(text string) []Component {
	varsMu.Lock()
	defer varsMu.Unlock()
	if v, ok := varsParsed[text]; ok {
		return v
	}
	v := componentsOf(text)
	if len(varsParsed) >= maxParsedVars {
		clear(varsParsed)
	}
	varsParsed[text] = v
	return v
}

// maxParsedVars bounds parsedVar's cache, which a page writing ever new
// values into style attributes would otherwise grow.
const maxParsedVars = 4096

//nolint:gochecknoglobals // the var() parse cache every Document shares
var (
	varsMu     sync.Mutex
	varsParsed = map[string][]Component{}
)

// customs sets the element's custom properties: the parent's, the
// registered ones that don't inherit at their initial values, then its
// own, each with its var() references substituted, and over them what
// its animations and transitions set. A cycle or a missing reference
// without fallback leaves an unregistered property unset; a registered
// one computes as its syntax says.
func (x *ctx) customs(casc cascaded) {
	decls := casc.custom
	x.inherited = x.parent.Customs
	if x.env.props != nil {
		x.inherited = x.env.props.inheritedCustoms(x.parent.Customs, x.root)
	}
	x.c.Customs = x.inherited
	x.varsKeyed = false
	x.reader().forgetCustoms()
	if shared, ok := x.sharedVars(decls); ok {
		x.c.Customs = shared.customs
	} else if len(decls) > 0 {
		x.ownVars(casc, decls)
	}
	var edit computed.Editing
	edited := false
	for _, o := range x.over {
		if o.custom == "" {
			continue
		}
		if !edited {
			edited = true
			edit = x.c.Customs.Edit(1)
		}
		if o.unset {
			edit.Unset(o.custom)
		} else {
			edit.Set(o.custom, computed.Custom{Value: o.value, Tainted: o.tainted})
		}
		x.reader().overrideCustom(o)
	}
	if edited {
		x.c.Customs = edit.Customs()
	}
}

// apply computes one longhand from its winning declaration, or from
// inheritance or its initial value when it has none.
func (x *ctx) apply(l *longhand, d *Declaration) {
	name := l.name
	if d == nil && l.inherited && !x.root && !applyEvery {
		x.unsetInherited(name)
		return
	}
	if l.inherited {
		x.c.OwnText()
	}
	if name == propFontSize {
		x.c.Font.Keyword, x.c.Font.Absolute = x.parent.Font.Keyword, x.parent.Font.Absolute
		if x.root {
			x.c.Font.Keyword, x.c.Font.Absolute = initial.Font.Keyword, initial.Font.Absolute
		}
		defer x.monospaced()
	}
	if d == nil {
		if l.inherited {
			x.inherit(l)
			x.c.ColorInherited = x.c.ColorInherited || name == propColor
		} else {
			x.reset(l)
		}
		return
	}
	x.base = d.Origin()
	if x.placed(l, d) {
		return
	}
	if keyword := d.Keyword(); keyword != rules.NoKeyword && d.Source() == nil {
		x.applyValue(l, keyword.String(), nil)
		return
	}
	v, ok := x.valueOf(name, d)
	if ok {
		v = items(v)
		ok = len(v) > 0 && !x.reading.cyclic[name]
	}
	kw := ""
	if ok {
		kw = globalKeyword(v)
	}
	if ok && kw == "" && hasVar(sourceOf(d).value) {
		if chk := checks[name]; chk != nil && chk(v) != nil {
			ok = false
		}
	}
	if !ok {
		kw = kwUnset
	}
	x.applyValue(l, kw, v)
}

// applyValue is applyAs for what l's declaration gives it: a color given a
// keyword notes whether it is inherited, which a value says itself, as it is
// stored.
func (x *ctx) applyValue(l *longhand, kw string, v []Component) {
	x.applyAs(l, kw, v)
	if l.name == propColor && kw != "" {
		x.c.ColorInherited = kw == kwInherit || kw == kwUnset
	}
}

// applyAs computes a longhand as the keyword of the cascade kw says, or
// from its value v when kw is none.
func (x *ctx) applyAs(l *longhand, kw string, v []Component) {
	switch kw {
	case kwInherit:
		x.inherit(l)
	case kwInitial:
		x.reset(l)
	case kwUnset:
		if l.inherited {
			x.inherit(l)
		} else {
			x.reset(l)
		}
	default:
		x.placeRead(l, v)
	}
}

// placed computes l from what its declaration d holds besides tokens, and
// reports whether it did: the specified value d read at parse, placed; or
// d's late value, settled on the element, then placed, or applied as the
// keyword of the cascade it settled to, or unset where it is invalid here.
// A longhand in a cycle is left to the token path, which unsets it.
func (x *ctx) placed(l *longhand, d *Declaration) bool {
	p := l.prop
	if x.reading.cyclic[l.name] {
		return false
	}
	if specified, read := d.SpecifiedFor(x.keyOf(l.name, d)); read {
		p.place(x, specified)
		return true
	}
	late := d.Late()
	if late == nil {
		return false
	}
	settled := x.settledFor(l, d, late)
	switch {
	case !settled.ok:
		x.applyValue(l, kwUnset, nil)
	case settled.keyword != rules.NoKeyword:
		x.applyValue(l, settled.keyword.String(), nil)
	default:
		p.place(x, settled.specified)
	}

	return true
}

// settledFor is what d's late value settles to for l on the element: d's own
// value, or l's share of it when d is a shorthand.
func (x *ctx) settledFor(l *longhand, d *Declaration, late any) lateEntry {
	ofShorthand, shorthand := late.(*style.Late[shares])
	if shorthand {
		return x.settledShare(x.keyOf(l.name, d), d, ofShorthand)
	}

	settled, _ := x.settled(l.prop.settle, d, late)

	return settled
}

// unsetInherited is apply for an inherited longhand no declaration sets:
// its value is the parent's, held by the text group already, shared or
// copied. The font size still follows a change of the family's
// monospace (monospaced), and color notes it is inherited.
func (x *ctx) unsetInherited(name string) {
	switch name {
	case propFontSize:
		x.monospaced()
	case propColor:
		x.c.ColorInherited = true
	}
}

// ownVars works out the custom properties decls set on the element over the
// inherited ones, kept for the elements alike (keepVars).
func (x *ctx) ownVars(casc cascaded, decls []*Declaration) {
	perNodeBefore := x.perNode
	customs := x.reader().declaredCustoms(decls, x.fontDeclared(casc), x.inherited)
	x.c.Customs = customs
	x.keepVars(decls, perNodeBefore, customs)
}

// fontDeclared are the element's font-size and line-height, for the cycles a
// registered custom property makes with them: none where none is registered.
func (x *ctx) fontDeclared(casc cascaded) fontDeclarations {
	if x.env.props == nil {
		return fontDeclarations{}
	}

	return fontDeclarations{
		size:       casc.longhands[orderIndex[propFontSize]],
		lineHeight: casc.longhands[orderIndex[propLineHeight]],
	}
}

// customValue is the computed value css keeps of v, the value of the
// custom property d declares: its text. When v is d's value as written
// (no var() to substitute, no registration), it is worked out once and
// kept on d, which every element matched by the rule reads.
func customValue(d *Declaration, v []Component) any {
	src := sourceOf(d)
	asWritten := len(v) > 0 && len(src.value) == len(v) && &v[0] == &src.value[0]
	if !asWritten {
		return join(v)
	}
	if !src.hasComputed {
		src.computed, src.hasComputed = join(v), true
	}
	return src.computed
}

// valueOf is the value d gives the longhand name, its var()s substituted;
// false when they leave none.
func (x *ctx) valueOf(name string, d *Declaration) ([]Component, bool) {
	if d.Source() == nil {
		return x.valueInGo(name, d)
	}

	key := x.keyOf(name, d)
	src := sourceOf(d)
	switch {
	case src.longhands != nil:
		return src.longhands[key], true
	case d.Name() != key:
		long := x.expandedOf(d)
		return long[key], long != nil
	case src.vals != nil:
		return src.vals, true
	default:
		x.reading.inContent = name == kwContent
		v, ok, _ := x.substituted(d)
		x.reading.inContent = false
		if urlTainted(v, false) {
			return nil, false
		}
		return x.reader().elementMath(v, name), ok
	}
}

// valueInGo is valueOf for a declaration written in Go: the tokens its value is
// written as, a late one's once the element settled it.
func (x *ctx) valueInGo(name string, d *Declaration) ([]Component, bool) {
	late := d.Late()
	if late == nil {
		value := writtenValue(d)

		return value, len(value) > 0
	}

	settled := x.settledFor(&longhands[orderIndex[name]], d, late)
	if !settled.ok {
		return nil, false
	}
	text := settled.keyword.String()
	if settled.keyword == rules.NoKeyword {
		text = specifiedInGo(d.Name(), settled.specified)
	}

	return componentsOf(text), text != ""
}

// keyOf is the longhand d gives name the value of: the other side's
// when d is of an inline side and the element's direction rtl.
func (x *ctx) keyOf(name string, d *Declaration) string {
	return x.flow.key(name, d)
}

// inherit gives a longhand its parent's value; the root's is its initial
// value.
func (x *ctx) inherit(l *longhand) {
	if x.root {
		x.reset(l)
		return
	}
	l.prop.inherit(x.c, x.parent)
}

// reset gives a longhand its initial value: the initial style's, but for one
// the element decides (longhand.initial).
func (x *ctx) reset(l *longhand) {
	switch {
	case l.initial != nil:
		l.prop.place(x, l.initial)
	default:
		l.prop.inherit(x.c, x.env.initialStyle())
	}
}

// fromStyle is the value v gives the longhand name, written from the
// style it computes to, or as declared where its writer cannot write it.
func (x *ctx) fromStyle(name string, v []Component) string {
	i := orderIndex[name]
	x.placeRead(&longhands[i], v)
	write := movingText[name]
	text := write(x.c)
	if text == "" {
		return x.written(v)
	}
	return text
}
