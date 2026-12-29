package dom

const langAttr = "lang"

// LangChanged is the key of Changed for the language an element says it is in (LangAttr).
const LangChanged = "[lang"

// LangAttr is the language n says it is in, false where it says none: xml:lang, the lang of
// XML's namespace, else its lang, as HTML has it. In a page of HTML an attribute written
// xml:lang has no namespace, and says nothing.
func LangAttr(n *Node) (string, bool) {
	own := -1
	for i, a := range n.attrs {
		if a.isXMLLang() {
			return a.Value, true
		}
		if own < 0 && a.space == 0 && a.Name == langAttr {
			own = i
		}
	}
	if own < 0 {
		return "", false
	}

	return n.attrs[own].Value, true
}

func (a Attribute) isXMLLang() bool { return a.space == spaceXML && a.Local() == langAttr }
