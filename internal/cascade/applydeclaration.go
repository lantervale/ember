package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// customs sets the element's custom properties: the parent's, the
// registered ones that don't inherit at their initial values, then what
// its animations and transitions set and its own, each with its var()
// references substituted, so its own read those. A cycle or a missing
// reference without fallback leaves an unregistered property unset; a
// registered one computes as its syntax says.
func (x *ctx) customs(casc cascaded) {
	x.list = casc.list
	if x.shown != nil {
		x.c.Customs = *x.shown
		return
	}

	x.inherited = x.parent.Customs
	if x.env.props != nil {
		x.inherited = x.env.props.InheritedCustoms(x.parent.Customs, x.root)
	}
	x.varsKeyed = false
	x.font.SizeCycle, x.font.LineCycle = false, false

	decls, start := x.standing(casc.custom)
	x.c.Customs = start
	x.c.SetsCustoms = len(decls) > 0 || start.Identity() != x.inherited.Identity()
	if shared, ok := x.sharedVars(decls); ok {
		x.c.Customs = shared.customs
		x.reads = append(x.reads, shared.reads...)
	} else if len(decls) > 0 {
		x.ownVars(casc, decls)
	}
}

// apply computes one longhand from its winning declaration, or from
// inheritance or its initial value when it has none.
func (x *ctx) apply(l *longhand, d *rules.Declaration) {
	name := l.name
	if d == nil && l.inherited && !x.root && !applyEvery {
		x.unsetInherited(name)
		return
	}
	if l.inherited {
		x.c.OwnText()
	}
	if name == computed.PropFontSize {
		x.c.Font.Keyword, x.c.Font.Absolute = x.parent.Font.Keyword, x.parent.Font.Absolute
		if x.root {
			x.c.Font.Keyword, x.c.Font.Absolute = initial.Font.Keyword, initial.Font.Absolute
		}
		defer x.monospaced()
	}
	if d == nil {
		if l.inherited {
			x.inherit(l)
			x.c.ColorInherited = x.c.ColorInherited || name == computed.PropColor
		} else {
			x.reset(l)
		}
		return
	}
	x.base = d.Origin()
	x.place(l, d)
	if x.asked || x.c.MixesCurrent != 0 {
		x.noteMixed(l)
	}
}

// applyKeyword computes l as keyword of the cascade says: the parent's value,
// or the initial one. A color notes whether it is inherited, which a value says
// itself, as it is stored.
func (x *ctx) applyKeyword(l *longhand, keyword rules.Keyword) {
	inherits := keyword == rules.Inherit || keyword == rules.Unset && l.inherited
	if inherits {
		x.inherit(l)
		x.takesPaint(l)
		x.asked = !x.root && x.parent.MixesCurrent&mixBits[l.at] != 0
	} else {
		x.reset(l)
	}
	if l.name == computed.PropColor {
		x.c.ColorInherited = inherits
	}
}

// place computes l from its declaration d: the keyword of the cascade d is, the
// value read of it, or what its late value settles to on the element, which may give
// it up for what is left under it. A longhand in a cycle is unset, as is a value that
// is invalid here.
func (x *ctx) place(l *longhand, d *rules.Declaration) {
	if x.font.inCycle(l.name) {
		x.applyKeyword(l, rules.Unset)
		return
	}
	if specified, read := d.SpecifiedFor(x.keyOf(l.name, d)); read {
		l.prop.place(x, specified)
		return
	}
	if keyword := d.Keyword(); keyword != rules.NoKeyword {
		x.applyKeyword(l, keyword)
		return
	}
	late := d.Late()
	if late == nil {
		x.applyKeyword(l, rules.Unset)
		return
	}

	settled := x.settledFor(l, d, late)
	switch {
	case !settled.Ok:
		x.applyKeyword(l, rules.Unset)
	case settled.Keyword.RollsBack():
		x.rollBack(l, d, settled.Keyword)
	case settled.Keyword != rules.NoKeyword:
		x.applyKeyword(l, settled.Keyword)
	default:
		l.prop.place(x, settled.Specified)
	}
}

// rollBack computes l from what is left under its declaration d, which came to keyword,
// a revert or a revert-layer, through a variable: unset where nothing is.
func (x *ctx) rollBack(l *longhand, d *rules.Declaration, keyword rules.Keyword) {
	left := x.LeftUnder(l.name, d, keyword)
	if left == nil {
		x.applyKeyword(l, rules.Unset)
		return
	}
	x.base = left.Origin()
	x.place(l, left)
}

// LeftUnder is the declaration of the longhand or custom property name that wins once d,
// which gives it, is rolled back by keyword: nil for none, and for a d the cascade does
// not have, as a keyframe's. What is under a declaration is the element's own, so no
// other of the same declarations shares its style or its custom properties.
func (x *ctx) LeftUnder(name string, d *rules.Declaration, keyword rules.Keyword) *rules.Declaration {
	x.perNode = true
	x.varsKeyed = false
	for at, a := range slices.Backward(x.list) {
		if a.Decl == d {
			left, _ := rolledBackBy(x.list, at, name, keyword)

			return left
		}
	}

	return nil
}

// settledFor is what d's late value settles to for l on the element: d's own
// value, or l's share of it when d is a shorthand.
func (x *ctx) settledFor(l *longhand, d *rules.Declaration, late any) LateEntry {
	ofShorthand, shorthand := late.(*rules.Late[Shares])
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
	case computed.PropFontSize:
		x.monospaced()
	case computed.PropColor:
		x.c.ColorInherited = true
	}
}

// FontReads is what working out an element's custom properties says of its font:
// whether a registered one read a unit of it, and lh among them, so that the font
// is worked out before them; and whether font-size or line-height is in a cycle
// with one, which leaves it unset.
type FontReads struct {
	Size, Line           bool
	SizeCycle, LineCycle bool
}

func (f FontReads) with(more FontReads) FontReads {
	return FontReads{
		Size:      f.Size || more.Size,
		Line:      f.Line || more.Line,
		SizeCycle: f.SizeCycle || more.SizeCycle,
		LineCycle: f.LineCycle || more.LineCycle,
	}
}

func (f FontReads) inCycle(name string) bool {
	return f.SizeCycle && name == computed.PropFontSize || f.LineCycle && name == computed.PropLineHeight
}

// ownVars works out the custom properties decls set on the element over the
// inherited ones, kept for the elements alike (keepVars).
func (x *ctx) ownVars(casc cascaded, decls []*rules.Declaration) {
	perNodeBefore, from := x.perNode, len(x.reads)
	if left := x.setVariables(casc, decls); len(left) > 0 {
		customs, font, refused := CustomsWorkerPlug.Declared(x, left, x.fontDeclared(casc), x.c.Customs)
		x.font = x.font.with(font)
		x.refused = refused
		x.c.Customs = customs
	}
	x.keepVars(decls, perNodeBefore, x.c.Customs, slices.Clone(x.reads[from:]))
}

// fontDeclared are the element's font-size and line-height, for the cycles a
// registered custom property makes with them: none where none is registered.
func (x *ctx) fontDeclared(casc cascaded) FontDeclarations {
	if x.env.props == nil {
		return FontDeclarations{}
	}

	return FontDeclarations{
		Size:       casc.longhands[properties.Index[computed.PropFontSize]],
		LineHeight: casc.longhands[properties.Index[computed.PropLineHeight]],
	}
}

// keyOf is the longhand d gives name the value of: the other side's
// when d is of an inline side and the element's direction rtl.
func (x *ctx) keyOf(name string, d *rules.Declaration) string {
	return x.flow.Key(name, d)
}

// inherit gives a longhand its parent's value; the root's is its initial
// value.
func (x *ctx) inherit(l *longhand) {
	if x.root {
		x.reset(l)
		return
	}
	if l.prop.inheritIn != nil {
		l.prop.inheritIn(x)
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
