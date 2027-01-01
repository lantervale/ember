package dom

import (
	"html"
	"strings"
)

// An svg is drawn from what it holds in the tree, written as the text of a picture, and from
// what that borrows of the rest of the page (lent.go). One that holds nothing is drawn from
// the markup a program gave it (SetMarkup).

// styleElement is the name of an element that holds a sheet.
const styleElement = "style"

// drawing is what an svg holds, written once after each change of it.
type drawing struct {
	text string
	// refs are the ids it refers to.
	refs []string
	// lentElements is how many elements stood ahead of it when it was last drawn.
	lentElements int
	// had has each of refs, true for what a use shows as it stands, without a copy.
	had map[string]bool
	// borrowed is what it was last drawn with of the rest of the page.
	borrowed []borrowed
	// listedBy is the root of a tree that lists the svg as one that borrows, nil for none.
	listedBy *Node
	// stale is set once what the svg holds changed, until it is written again.
	stale bool
}

// MarkupOf is what an svg element holds: the SVG inside it, as text.
func MarkupOf(n *Node) string {
	if n.tag != Svg || n.count == 0 {
		return n.pipe.Markup()
	}

	return n.drawing().text
}

// SourceOf is what an svg element holds as the tree has it: MarkupOf without what the rules of the page
// say of it, for a reader that has the rules too.
func SourceOf(n *Node) string {
	if n.tag != Svg || n.count == 0 {
		return n.pipe.Markup()
	}

	var b strings.Builder
	refs := &refList{copies: copies{none: true}, plain: true}
	for c := range ChildrenOf(n) {
		c.writeInto(&b, n, refs)
	}

	return b.String()
}

func (n *Node) drawing() *drawing {
	n.pipe.keepsPicture(true)
	kept := n.pipe.rare.picture
	if kept.drawing == nil {
		kept.drawing = &drawing{stale: true}
	}
	drawn := kept.drawing
	if !drawn.stale {
		return drawn
	}

	var b strings.Builder
	refs := &refList{}
	for c := range ChildrenOf(n) {
		c.writeInto(&b, n, refs)
	}
	n.writeCopies(&b, refs)
	drawn.text, drawn.refs, drawn.had, drawn.stale = b.String(), refs.ids, refs.had, false

	return drawn
}

// redrawn notes that what the svg n holds changed: it is written and laid out again.
func (n *Node) redrawn() {
	n.pipe.Dirty |= DirtyLayout
	n.ruled()
	n.pipe.rare.picture.edited = n.pipe.rare.picture.version
}

// ruled notes that the rules of the page say something else of what the svg n holds: it is written
// again, and is as large as it was.
func (n *Node) ruled() {
	n.versioned()
	n.unpictured()

	kept := n.keptPicture()
	if kept == nil || kept.drawing == nil {
		return
	}
	kept.drawing = &drawing{stale: true, listedBy: kept.drawing.listedBy}
}

// versioned notes that the svg n is another drawing now, for those that borrow from it. No two drawings
// have one number: what is lent may move from an svg to another.
func (n *Node) versioned() {
	n.pipe.keepsPicture(true)
	n.pipe.rare.picture.version = drawings.Add(1)
}

// unpictured drops the address of the picture n shows.
func (n *Node) unpictured() {
	if kept := n.keptPicture(); kept != nil {
		kept.url = ""
	}
}

func (n *Node) keptPicture() *picturePart {
	if n.pipe.rare == nil {
		return nil
	}

	return n.pipe.rare.picture
}

// writeInto writes n, held by parent, as XML, and adds what it refers to to refs. What the
// reader of a picture would stop at is left out: a name XML does not have, a character it
// does not take.
func (n *Node) writeInto(b *strings.Builder, parent *Node, refs *refList) {
	if n.IsText() {
		text := n.text
		if parent.TagName() == styleElement {
			refs.addURLs(text)
		}
		b.WriteString(html.EscapeString(readable(text)))

		return
	}

	name := n.TagName()
	if !isXMLName(name) {
		return
	}

	b.WriteString("<" + name)
	if space := NamespaceOf(n); space != NamespaceOf(parent) {
		b.WriteString(` xmlns="` + html.EscapeString(space) + `"`)
	}
	n.writeAttributes(b, refs)
	b.WriteByte('>')
	for c := range ChildrenOf(n) {
		c.writeInto(b, n, refs)
	}
	b.WriteString("</" + name + ">")
}

func (n *Node) writeAttributes(b *strings.Builder, refs *refList) {
	refs.addOf(n)
	said := refs.saidOf(n)
	refs.addURLs(said)
	for _, a := range n.attrs {
		if declaresNamespace(a.Name) || !isXMLName(a.Name) || said != "" && a.Name == styleAttr {
			continue
		}
		if value, has := refs.written(n, a); has {
			b.WriteString(" " + a.Name + `="` + html.EscapeString(readable(value)) + `"`)
		}
	}
	if said == "" {
		return
	}

	own := strings.TrimSuffix(strings.TrimSpace(readable(StyleText(n))), ";")
	b.WriteString(` style="` + html.EscapeString(strings.TrimPrefix(own+"; "+said, "; ")) + `"`)
}

func declaresNamespace(name string) bool {
	return name == "xmlns" || strings.HasPrefix(name, "xmlns:")
}

// isXMLName reports a name a reader of XML takes: letters, digits, and - _ . : past the first.
// One past ASCII is taken for a letter.
func isXMLName(name string) bool {
	for i, r := range name {
		letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_' || r > 0x7f
		inside := i > 0 && (r >= '0' && r <= '9' || r == '-' || r == '.' || r == ':')
		if !letter && !inside {
			return false
		}
	}

	return name != ""
}

// readable is text without the characters XML has none of.
func readable(text string) string {
	return strings.Map(func(r rune) rune {
		control := r < ' ' && r != '\t' && r != '\n' && r != '\r'
		if control || r == 0xfffe || r == 0xffff {
			return -1
		}

		return r
	}, text)
}

// refList gathers the ids that elements refer to, each once, in their order.
type refList struct {
	copies

	ids []string
	// had has each of ids, true for what a use shows as it stands.
	had map[string]bool
	// plain is set while what the rules say is left out.
	plain bool
}

// saidOf is what the rules say of n, as the picture is to have it.
func (l *refList) saidOf(n *Node) string {
	switch {
	case l.plain:
		return ""
	case l.in != nil:
		return l.in.said[n]
	}

	return n.shape()
}

// add adds id, which a use that shows it as it stands names where used is set.
func (l *refList) add(id string, used bool) {
	if id == "" {
		return
	}
	was, had := l.had[id]
	if l.had == nil {
		l.had = map[string]bool{}
	}

	l.had[id] = was || used
	if !had {
		l.ids = append(l.ids, id)
	}
}

// addNamed adds id, which the address of n names: not a link's, nor that of a use that shows a copy.
func (l *refList) addNamed(n *Node, id string) {
	if n.TagName() == "a" {
		return
	}
	_, copied := l.shownBy(n)
	if used := IsUse(n); !used || !copied {
		l.add(id, used)
	}
}

// addOf adds what the attributes of n refer to: its href, but for a link's, and every
// url(#id).
func (l *refList) addOf(n *Node) {
	for _, a := range n.attrs {
		if a.Name == hrefAttr || a.Name == xlinkHrefAttr {
			id, inPage := idIn(a.Value)
			if inPage {
				l.addNamed(n, id)
			}
			continue
		}
		l.addURLs(a.Value)
	}
}

// addURLs adds the ids of the url(#id) in text, quoted or not.
func (l *refList) addURLs(text string) {
	for {
		_, after, found := strings.Cut(text, "url(")
		if !found {
			return
		}
		address, rest, closed := strings.Cut(after, ")")
		if !closed {
			return
		}

		address = strings.Trim(address, " \t\n\r\f\"'")
		if id, inPage := strings.CutPrefix(address, "#"); inPage {
			l.add(id, false)
		}
		text = rest
	}
}
