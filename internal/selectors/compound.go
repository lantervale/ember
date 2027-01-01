package selectors

import "github.com/lantervale/ember/internal/dom"

// Compound is a compound selector: a type (TextTag for any) with ids,
// classes, attributes and pseudo-classes, all of which must match.
type Compound struct {
	tag        dom.Tag
	ids        []string
	classes    []string
	attributes []Attribute
	pseudos    []PseudoClass
	// written is the compound as CSSOM writes it, empty for one built in Go.
	written string
	// name is the element name a type selector of dom.Unknown matches: one
	// ui has no tag for, in lower case.
	name string
	// asked is the element name as it was given, whose case counts outside HTML.
	asked string
	// everywhere is set for a type selector that asks for its name in every namespace, as
	// a sheet's does.
	everywhere bool
	// space is the namespace c asks for, nil for any.
	space *Space
	// nesting is set when & stands in the compound: the nesting selector,
	// read to write a nested rule's selectors as CSSOM does; the rule
	// matches by its resolved selectors, this compound nothing.
	nesting bool
}

// Parts are what a compound selector is made of. Type is the element's name,
// empty for any, of HTML alone unless Everywhere is set. Space is the
// namespace asked for, nil for any. Written is the compound as CSSOM writes
// it, which the parts can't give back: their order, a vendor's name.
type Parts struct {
	Type          string
	Everywhere    bool
	Space         *Space
	IDs, Classes  []string
	Attributes    []Attribute
	PseudoClasses []PseudoClass
	Nesting       bool
	Written       string
}

// NewCompound is the compound selector of the parts p.
func NewCompound(p Parts) Compound {
	c := Compound{
		ids:        p.IDs,
		classes:    p.Classes,
		attributes: p.Attributes,
		pseudos:    p.PseudoClasses,
		written:    p.Written,
		nesting:    p.Nesting,
		space:      p.Space,
	}
	if p.Type != "" {
		c.setType(p.Type)
		c.everywhere = p.Everywhere
	}

	return c
}

func (c *Compound) setType(name string) {
	c.asked = name
	name = ASCIILower(name)

	tag, known := dom.TagNamed(name)
	if known {
		c.tag = tag
		return
	}

	c.tag = dom.Unknown
	c.name = name
}

// Type is the element's name c asks for, in lower case, empty for any.
func (c Compound) Type() string {
	if c.tag == dom.TextTag {
		return ""
	}
	if c.tag == dom.Unknown {
		return c.name
	}

	return c.tag.String()
}

// IDs are the ids c asks for.
func (c Compound) IDs() []string { return c.ids }

// Classes are the classes c asks for.
func (c Compound) Classes() []string { return c.classes }

// Attributes are the attribute selectors of c.
func (c Compound) Attributes() []Attribute { return c.attributes }

// Written is c as CSSOM writes it, empty for one built in Go.
func (c Compound) Written() string { return c.written }

// TagOf is the tag c asks for: dom.TextTag for any, dom.Unknown for an element
// ui has no tag for, named by its Type.
func TagOf(c *Compound) dom.Tag { return c.tag }

// Nests reports whether the nesting selector, &, stands in c.
func Nests(c *Compound) bool { return c.nesting }

// PseudoClasses are the pseudo-classes of c.
func PseudoClasses(c *Compound) []PseudoClass { return c.pseudos }

// Attributes are c's attribute selectors, in their order.
func Attributes(c *Compound) []Attribute { return c.attributes }

func (c *Compound) matches(e, scope *dom.Node) bool {
	if !Names(c, e) {
		return false
	}
	for i := range c.pseudos {
		if !c.pseudos[i].matches(e, scope) {
			return false
		}
	}
	return true
}

// namesUnknown reports whether e, an element ember has no tag for, is of the element name c asks
// for. One of HTML has it in lower case, or in an XML document as it is written; one of another
// namespace has it in any case, as Chrome has it in a page of HTML.
func (c *Compound) namesUnknown(e *dom.Node) bool {
	if !dom.OfHTML(e) {
		return (c.everywhere || c.tag == dom.Unknown) && c.Type() == ASCIILower(e.TagName())
	}

	return c.tag == dom.Unknown && (c.name == e.TagName() || c.asked == e.TagName())
}

// Names reports whether e has c's type, ids, classes and attributes: all
// of c but its pseudo-classes, so what no state of e changes.
func Names(c *Compound, e *dom.Node) bool {
	if c.nesting || !c.space.holds(e) {
		return false
	}
	if c.tag != dom.TextTag {
		tag := dom.TagOf(e)
		if tag != dom.Unknown && tag != c.tag || tag == dom.Unknown && !c.namesUnknown(e) {
			return false
		}
	}
	for _, id := range c.ids {
		if e.ID() != id {
			return false
		}
	}
	for _, cl := range c.classes {
		if !e.HasClass(cl) {
			return false
		}
	}
	for _, a := range c.attributes {
		if !a.Matches(e) {
			return false
		}
	}
	for i := range c.pseudos {
		if !c.pseudos[i].namesOne(e) {
			return false
		}
	}
	return true
}

func (c *Compound) weight() Specificity {
	sp := Specificity{len(c.ids), len(c.classes) + len(c.attributes), 0}
	if c.tag != dom.TextTag {
		sp[2]++
	}
	for _, p := range c.pseudos {
		switch p.kind {
		case KindWhere:
		case KindScope:
			if p.named {
				sp[1]++
			}
		case KindNot, KindIs, KindHas:
			sp = sp.add(mostSpecific(p.sels))
		case KindNthChild, KindNthLastChild:
			sp[1]++
			sp = sp.add(mostSpecific(p.sels))
		case KindState, KindFirstChild, KindLastChild, KindRoot, KindLink, KindVisited, KindShadow,
			KindEnabled, KindOnlyChild, KindFirstOfType, KindLastOfType, KindOnlyOfType,
			KindNthOfType, KindNthLastOfType, KindLang, KindReadOnly, KindReadWrite, KindIndeterminate,
			KindRequired, KindOptional, KindDir, KindListBox, KindHeading, KindNever, KindDefined:
			sp[1]++
		}
	}
	return sp
}

// mostSpecific is the weight of the heaviest of sels, nothing for none.
func mostSpecific(sels []Selector) Specificity {
	var most Specificity
	for _, s := range sels {
		if most.Less(s.specificity) {
			most = s.specificity
		}
	}

	return most
}
