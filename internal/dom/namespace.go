package dom

import (
	"slices"
	"strings"
)

// The addresses of the namespaces ember knows.
const (
	namespaceHTML   = "http://www.w3.org/1999/xhtml"
	namespaceSVG    = "http://www.w3.org/2000/svg"
	namespaceMathML = "http://www.w3.org/1998/Math/MathML"

	namespaceXML   = "http://www.w3.org/XML/1998/namespace"
	namespaceXMLNS = "http://www.w3.org/2000/xmlns/"
	namespaceXLink = "http://www.w3.org/1999/xlink"
)

// elementSpace is the namespace of an element, in one byte of its node.
type elementSpace uint8

const (
	inHTML elementSpace = iota
	// inXHTML is HTML too, on an element of an XML document (SetExactNames).
	inXHTML
	inSVG
	inMathML
	inNone
	// inOther is a namespace the node keeps the address of (Pipeline.Namespace).
	inOther
)

func elementSpaceOf(namespace string) elementSpace {
	switch namespace {
	case namespaceHTML:
		return inHTML
	case namespaceSVG:
		return inSVG
	case namespaceMathML:
		return inMathML
	case "":
		return inNone
	}

	return inOther
}

// NewElementNS is an element of the namespace of that address, "" for none, its name kept
// as it is given. One of HTML that ui has a tag for is of that tag, and an svg of SVG; any
// other is of tag Unknown, a title of SVG and a DIV in capitals too.
func NewElementNS(namespace, name string) *Node {
	space := elementSpaceOf(namespace)

	n := NewElement(tagIn(space, name))
	n.space = space
	if space == inOther {
		n.pipe.SetNamespace(namespace)
	}
	if n.tag == Unknown {
		n.text = name
		n.pipe.undrawn = space == inHTML && isUndrawnName(name)
	}

	return n
}

func tagIn(space elementSpace, name string) Tag {
	tag, known := TagNamed(name)
	if known && space == inHTML && tag != Svg || space == inSVG && tag == Svg {
		return tag
	}

	return Unknown
}

// NamespaceOf is the address of an element's namespace, "" for one of none and for a node
// that is no element.
func NamespaceOf(n *Node) string {
	if n.tag == TextTag {
		return ""
	}

	switch n.space {
	case inHTML, inXHTML:
		return namespaceHTML
	case inSVG:
		return namespaceSVG
	case inMathML:
		return namespaceMathML
	case inNone:
	case inOther:
		return n.pipe.Namespace()
	}

	return ""
}

// attributeSpaces are the namespaces of attributes ember knows, by the number an Attribute
// keeps: 0 for none, which nearly all have. The numbers past them are of the addresses the
// node itself keeps (Pipeline.Namespaces), in their order.
var attributeSpaces = [...]string{ //nolint:gochecknoglobals // a lookup table
	"", namespaceXML, namespaceXMLNS, namespaceXLink,
}

// attributeSpace is the number n has for the namespace of its attributes of that address,
// false for one none of them is of.
func (n *Node) attributeSpace(namespace string) (uint32, bool) {
	if at := slices.Index(attributeSpaces[:], namespace); at >= 0 {
		return uint32(at), true //nolint:gosec // one of four
	}
	if at := slices.Index(n.pipe.Namespaces(), namespace); at >= 0 {
		return uint32(len(attributeSpaces) + at), true //nolint:gosec // as many as its attributes had
	}

	return 0, false
}

// newAttributeSpace is attributeSpace, kept in n first where it has none.
func (n *Node) newAttributeSpace(namespace string) uint32 {
	space, known := n.attributeSpace(namespace)
	if known {
		return space
	}

	n.pipe.SetNamespaces(append(n.pipe.Namespaces(), namespace))
	space, _ = n.attributeSpace(namespace)

	return space
}

// AttributeNamespace is the address of the namespace of a, one of n's attributes: "" for
// none.
func AttributeNamespace(n *Node, a Attribute) string {
	if at := int(a.space) - len(attributeSpaces); at >= 0 {
		return n.pipe.Namespaces()[at]
	}

	return attributeSpaces[a.space]
}

// Prefix is what stands before the colon in the name of an attribute with a namespace, ""
// for none. Without a namespace, a colon is a letter of the name.
func (a Attribute) Prefix() string {
	if a.space == 0 {
		return ""
	}

	prefix, _, prefixed := strings.Cut(a.Name, ":")
	if !prefixed {
		return ""
	}

	return prefix
}

// Local is the attribute's name without its prefix.
func (a Attribute) Local() string {
	if prefix := a.Prefix(); prefix != "" {
		return a.Name[len(prefix)+1:]
	}

	return a.Name
}

// attrNSAt is the place among n's attributes of the one of a namespace and a local name, -1
// for none.
func (n *Node) attrNSAt(namespace, local string) int {
	space, known := n.attributeSpace(namespace)
	if !known {
		return -1
	}

	return slices.IndexFunc(n.attrs, func(a Attribute) bool {
		return a.space == space && a.Local() == local
	})
}

// AttrNS is the value of the attribute of n of a namespace, "" for none, and a local name.
func AttrNS(n *Node, namespace, local string) (string, bool) {
	at := n.attrNSAt(namespace, local)
	if at < 0 {
		return "", false
	}

	return n.attrs[at].Value, true
}

// SetAttrNS gives the attribute of n of a namespace and of the local name in name a value.
// One it had keeps the prefix it was written with. Of no namespace, "", the name is local
// whole, a colon in it too.
func SetAttrNS(n *Node, namespace, name, value string) {
	if namespace == "" {
		n.setPlainAttr(name, value)

		return
	}

	written := n.spacedAttr(namespace, name, value)
	at := n.attrNSAt(namespace, written.Local())
	if at < 0 {
		n.addSpacedAttr(written)

		return
	}

	n.setSpacedAttr(at, value)
}

// ReplaceAttrNS is SetAttrNS where the attribute n had takes the prefix in name too, in the
// place it stands.
func ReplaceAttrNS(n *Node, namespace, name, value string) {
	SetAttrNS(n, namespace, name, value)
	if namespace == "" {
		return
	}

	written := n.spacedAttr(namespace, name, value)
	at := n.attrNSAt(namespace, written.Local())
	was := n.attrs[at].Name
	if was == name {
		return
	}

	n.attrs[at] = written
	n.spacedChanged(was)
	n.spacedChanged(name)
}

// RemoveAttrNS takes away the attribute of n of a namespace, "" for none, and a local name.
func RemoveAttrNS(n *Node, namespace, local string) {
	at := n.attrNSAt(namespace, local)
	if at >= 0 {
		n.removeAttrAt(at)
	}
}

func (n *Node) spacedAttr(namespace, name, value string) Attribute {
	return Attribute{
		Attr:  Attr{Name: name, Value: value},
		Hash:  NameHash('a', name),
		space: n.newAttributeSpace(namespace),
	}
}

func (n *Node) addSpacedAttr(a Attribute) {
	n.attrs = append(n.attrs, a)
	n.spacedChanged(a.Name)
}

func (n *Node) setSpacedAttr(at int, value string) {
	if n.attrs[at].Value == value {
		return
	}

	n.attrs[at].Value = value
	n.spacedChanged(n.attrs[at].Name)
}

func (n *Node) spacedChanged(name string) {
	n.changed("[" + name)
	n.mark(DirtyStyle | DirtyTree | DirtyLayout)
}
