package dom

// IsLink reports a link as a browser has it: an a of HTML or of SVG, or an area, with an href.
// Any other element holds an href as it holds any attribute.
func IsLink(n *Node) bool {
	if _, written := n.Attr("href"); !written {
		return false
	}

	switch NamespaceOf(n) {
	case namespaceHTML:
		return n.tag == A || n.TagName() == "area"
	case namespaceSVG:
		return n.TagName() == "a"
	}

	return false
}
