package dom

import (
	"iter"

	"github.com/lantervale/ember/internal/dom"
)

// For reading web pages: Attribute is an attribute of an element: the address of its
// namespace, "" for nearly all; its prefix, "" for none; its name as written, prefix and all
// ("xlink:href"), as Node.Attr takes it; and its value.
type Attribute struct {
	Namespace string
	Prefix    string
	Name      string
	Value     string
}

// For reading web pages: Local is the attribute's name without its prefix.
func (a Attribute) Local() string {
	if a.Prefix == "" {
		return a.Name
	}

	return a.Name[len(a.Prefix)+1:]
}

// For reading web pages: NewElementNS is a new element of the namespace of that address, ""
// for none, its name kept as it is given.
func NewElementNS(namespace, name string) *Node { return dom.NewElementNS(namespace, name) }

// For reading web pages: NamespaceOf is the address of an element's namespace, "" for one of
// none and for a node that is no element.
func NamespaceOf(n *Node) string { return dom.NamespaceOf(n) }

// For reading web pages: AttributesOf goes through the attributes of n in the order they were
// written, id, class and style among them. It allocates nothing.
func AttributesOf(n *Node) iter.Seq[Attribute] {
	return func(yield func(Attribute) bool) {
		for _, a := range dom.AttributesOf(n) {
			read := Attribute{
				Namespace: dom.AttributeNamespace(n, a),
				Prefix:    a.Prefix(),
				Name:      a.Name,
				Value:     a.Value,
			}
			if !yield(read) {
				return
			}
		}
	}
}

// For reading web pages: AttrNS is the value of the attribute of n of a namespace, "" for
// none, and of a local name, and whether it has one.
func AttrNS(n *Node, namespace, local string) (string, bool) {
	return dom.AttrNS(n, namespace, local)
}

// For reading web pages: SetAttrNS gives the attribute of n of a namespace and of the local
// name in name ("xlink:href") a value. One it had keeps the prefix it was written with. Of no
// namespace, "", the name is local whole, a colon in it too.
func SetAttrNS(n *Node, namespace, name, value string) {
	dom.SetAttrNS(n, namespace, name, value)
}

// For reading web pages: ReplaceAttrNS is SetAttrNS where an attribute n had is written with
// the prefix in name from now on, in the place it stands.
func ReplaceAttrNS(n *Node, namespace, name, value string) {
	dom.ReplaceAttrNS(n, namespace, name, value)
}

// For reading web pages: RemoveAttrNS takes away the attribute of n of a namespace, "" for
// none, and of a local name.
func RemoveAttrNS(n *Node, namespace, local string) { dom.RemoveAttrNS(n, namespace, local) }
