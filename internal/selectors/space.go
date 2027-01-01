package selectors

import "github.com/lantervale/ember/internal/dom"

// Space is a namespace as a selector asks for it: its address, "" for none, and the prefix that
// stands for it in the sheet, which writes it back.
type Space struct{ Prefix, Address string }

// holds reports whether e is of the namespace s, any where s is nil.
func (s *Space) holds(e *dom.Node) bool {
	return s == nil || dom.NamespaceOf(e) == s.Address
}

// Within is a, asked for in the namespace s, [prefix|name] in CSS. It is no method, as ui/selector
// has no name for it.
func Within(a Attribute, s *Space) Attribute {
	a.everywhere = true
	a.space = s

	return a
}

// among reports whether an attribute of e is of the namespace a asks for.
func (a Attribute) among(e *dom.Node, written dom.Attribute) bool {
	return a.space == nil || dom.AttributeNamespace(e, written) == a.space.Address
}
