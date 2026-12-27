package selectors

import "github.com/lantervale/ember/internal/dom"

// Compound is a compound selector: a type (TextTag for any) with ids,
// classes, attributes and pseudo-classes, all of which must match.
type Compound struct {
	tag     dom.Tag
	ids     []string
	classes []string
	// classHashes are dom.NameHash of the classes, compared before them.
	classHashes []uint32
	attributes  []Attribute
	pseudos     []PseudoClass
	// written is the compound as CSSOM writes it, empty for one built in Go.
	written string
	// name is the element name a type selector of dom.Unknown matches: one
	// ui has no tag for, in lower case.
	name string
	// nesting is set when & stands in the compound: the nesting selector,
	// read to write a nested rule's selectors as CSSOM does; the rule
	// matches by its resolved selectors, this compound nothing.
	nesting bool
}

// Parts are what a compound selector is made of. Type is the element's name,
// empty for any. Written is the compound as CSSOM writes it, which the parts
// can't give back: their order, a vendor's name.
type Parts struct {
	Type          string
	IDs, Classes  []string
	Attributes    []Attribute
	PseudoClasses []PseudoClass
	Nesting       bool
	Written       string
}

// NewCompound is the compound selector of the parts p.
func NewCompound(p Parts) Compound {
	c := Compound{
		ids:         p.IDs,
		classes:     p.Classes,
		classHashes: hashesOf(p.Classes),
		attributes:  p.Attributes,
		pseudos:     p.PseudoClasses,
		written:     p.Written,
		nesting:     p.Nesting,
	}
	if p.Type != "" {
		c.setType(p.Type)
	}

	return c
}

// hashesOf is dom.NameHash of each class.
func hashesOf(classes []string) []uint32 {
	if len(classes) == 0 {
		return nil
	}
	hashes := make([]uint32, len(classes))
	for i, class := range classes {
		hashes[i] = dom.NameHash('c', class)
	}

	return hashes
}

func (c *Compound) setType(name string) {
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

// Names reports whether e has c's type, ids, classes and attributes: all
// of c but its pseudo-classes, so what no state of e changes.
func Names(c *Compound, e *dom.Node) bool {
	if c.nesting || c.tag != dom.TextTag && c.tag != e.Tag() {
		return false
	}
	if c.tag == dom.Unknown && c.name != e.TagName() {
		return false
	}
	for _, id := range c.ids {
		if e.ID() != id {
			return false
		}
	}
	for i, cl := range c.classes {
		if !e.HasClassHashed(c.classHashes[i], cl) {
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
			var most Specificity
			for _, s := range p.sels {
				if most.Less(s.specificity) {
					most = s.specificity
				}
			}
			sp = sp.add(most)
		case KindState, KindFirstChild, KindLastChild, KindRoot, KindNthChild, KindLink, KindVisited,
			KindShadow,
			KindEnabled, KindOnlyChild, KindNthLastChild, KindFirstOfType, KindLastOfType, KindOnlyOfType,
			KindNthOfType, KindNthLastOfType, KindLang, KindReadOnly, KindReadWrite, KindIndeterminate,
			KindRequired, KindOptional, KindDir, KindListBox, KindHeading:
			sp[1]++
		}
	}
	return sp
}
