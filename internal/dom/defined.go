package dom

import "strings"

// MarkDefined says that n is built by the class of the page that has its name: :defined then
// holds for it. It stays so.
func MarkDefined(n *Node) { SetState(n, Defined, true) }

// IsDefined reports whether :defined holds for n: for every element but one that waits for a
// class of the page to build it.
func IsDefined(n *Node) bool { return n.state.Has(Defined) || !awaitsClass(n) }

// awaitsClass reports whether n has a name that a class of the page may take: one of HTML, of
// no known tag, valid for a custom element.
func awaitsClass(n *Node) bool {
	return n.tag == Unknown && OfHTML(n) && ownName(n.text)
}

// ownName reports whether name is one that HTML leaves to pages: it begins with a small letter
// and has a dash, no capital, and is none of those SVG and MathML have with a dash.
func ownName(name string) bool {
	if !strings.Contains(name, "-") || name[0] < 'a' || name[0] > 'z' {
		return false
	}
	switch name {
	case "annotation-xml", "color-profile", "font-face", "font-face-src", "font-face-uri", "font-face-format",
		"font-face-name", "missing-glyph":
		return false
	}

	return !strings.ContainsFunc(name, func(r rune) bool { return r >= 'A' && r <= 'Z' })
}
