// Package dom is ui's node tree, shared by css, layout, paint and
// export. The root package aliases Node, so games build and change trees
// through it; the pipeline's per-node data is reached only through Data, which
// games cannot import.
package dom

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

// Node is an element or a text node.
type Node struct {
	tag Tag
	// behaviour is what the element was given to do, NoBehaviour for its
	// tag's own (Behaviour).
	behaviour Behaviour
	// gen is set on a generated node (NewGenerated).
	gen Pseudo
	// is says what the node is, and of an element in which namespace (kind.go).
	is    being
	state State
	// idHash is NameHash of the id, for the cascade's buckets.
	idHash uint32
	count  int32
	// text is a text node's, and an Unknown element's own tag name, in lower case.
	text string
	// attrs are the attributes as written, and classes those in the class attribute: see
	// attributes.go.
	attrs   []Attribute
	classes []Class
	parent  *Node
	// first, next and before link the children, and count is how many n has: see
	// children.go.
	first, next, before *Node
	pipe                Pipeline
}

// NewElement is an element of tag with no attributes or children; an svg
// keeps the case of its attributes' names (viewBox).
func NewElement(tag Tag) *Node {
	n := &Node{
		tag:   tag,
		state: Empty,
		pipe:  Pipeline{Dirty: DirtyStyle},
	}
	if tag == Svg {
		n.is = inSVG
	}

	return n
}

// OfHTML reports an element of HTML. An svg is of SVG.
func OfHTML(n *Node) bool { return IsElement(n) && n.is == inHTML }

// OfSVG reports whether n is an element of SVG: an svg, or a shape in one.
func OfSVG(n *Node) bool { return n.is == inSVG }

// NewNamedElement is an element of a tag ui has none for, as a page's
// unknown or custom element: of tag Unknown, carrying name in lower
// case, matched by a type selector of that name.
//
// It is drawn whatever its name: a program may call one of its own title (NewElementNS).
func NewNamedElement(name string) *Node {
	n := NewElement(Unknown)
	n.text = strings.ToLower(name)

	return n
}

// TagName is the element's tag name as HTML writes it: its tag's, or an
// Unknown element's own; "#text" for a text node. What is neither has the
// name NewOfKind gave it, or one with a # too ("#comment").
func (n *Node) TagName() string {
	if n.is > inOther {
		return n.nameOfKind()
	}
	if n.tag == Unknown {
		return n.text
	}
	return n.tag.String()
}

// RefOf is what the program keeps on n (SetRef), nil for nothing.
func RefOf(n *Node) any { return n.pipe.ref }

// SetRef keeps a value of the program's own on n. It goes where n goes, and changes nothing of
// the page.
func SetRef(n *Node, ref any) { n.pipe.ref = ref }

// NewText is a text node.
func NewText(s string) *Node {
	return &Node{tag: TextTag, text: s, pipe: Pipeline{Dirty: DirtyStyle}}
}

func (n *Node) IsText() bool { return n.tag == TextTag }

// TagOf is the tag ui knows an element by, TextTag for a text.
func TagOf(n *Node) Tag { return n.tag }

func StateOf(n *Node) State   { return n.state }
func (n *Node) Parent() *Node { return n.parent }

// ParentOf is n's parent, nil for the top of a page: the engine takes no parent for the
// root, and never meets the document or the fragment the root may be in.
func ParentOf(n *Node) *Node {
	p := n.parent
	if p != nil && (p.is == aDocument || p.is == aFragment) {
		return nil
	}

	return p
}

// IsPageRoot reports whether n is the root element of a page: the one a document holds, or the
// html that a Document made for an app. The top of a tree that stands in no page is none, nor is
// what a fragment or a shadow root holds.
func IsPageRoot(n *Node) bool {
	return n.parent != nil && n.parent.is == aDocument || n.pipe.Root()
}

// BorderBoxOf is n's border box after the last layout, in its Document's space, the
// rectangle Chrome's getBoundingClientRect gives: none under a display: none element, nor in
// one that is never drawn or covers what it holds.
func BorderBoxOf(n *Node) geom.Rect {
	if n.pipe.Placed == nil {
		return geom.Rect{}
	}
	for p := n; p != nil; p = p.parent {
		if s := p.pipe.Style; Undrawn(p) || p != n && Covers(p) || s != nil && s.Display == computed.DisplayNone {
			return geom.Rect{}
		}
	}
	return n.pipe.Placed.Rect()
}

// Apply makes the node a child of parent, so nodes go among element options.
//
// A row written in a table goes in its last child when that is a tbody, else in a new tbody,
// and a col in a colgroup the same way, as HTML's parser places them: html.Table(html.Tr()).
// Append adds none.
func (n *Node) Apply(parent *Node) {
	if n == nil {
		parent.Append(n)

		return
	}

	wrap, implied := impliedIn(parent.tag, n.tag)
	if !implied {
		parent.Append(n)

		return
	}

	part := LastChild(parent)
	if part == nil || part.tag != wrap {
		part = NewElement(wrap)
		parent.Append(part)
	}
	part.Append(n)
}

// Text is a text node's text, or the text of an element's subtree.
func (n *Node) Text() string {
	if n.saysItsOwn() {
		return n.text
	}
	var b strings.Builder
	Walk(n, func(d *Node) bool {
		if d.tag == TextTag {
			b.WriteString(d.text)
		}
		return true
	})
	return b.String()
}

// ListBox reports a select shown as a listbox, its options rows of the
// page: one with multiple or a size above 1.
func ListBox(n *Node) bool {
	if n == nil || BehaviourOf(n) != Choice {
		return false
	}
	_, multiple := n.Attr("multiple")
	return multiple || listSize(n) > 1
}

// ListBoxRows is how many rows the listbox n shows: its size, else 4.
func ListBoxRows(n *Node) int {
	if s := listSize(n); s > 0 {
		return s
	}
	return 4
}

// listSize is n's size attribute as HTML reads a non-negative integer,
// 0 for none.
func listSize(n *Node) int {
	v, _ := n.Attr("size")
	v = strings.TrimLeft(v, " \t\n\f\r")
	size := 0
	for _, c := range v {
		if c < '0' || c > '9' {
			break
		}
		size = min(size*10+int(c-'0'), 1<<20)
	}
	return size
}

// Options are the select n's options in tree order, as the DOM's options of a
// customizable select: its option descendants, in optgroups and wrapper elements
// at any depth, but not those of a select inside it, nor those where HTML counts none
// (holdsNoOption).
func Options(n *Node) []*Node {
	var out []*Node
	WalkOptions(n, func(o, _ *Node) {
		if o != nil {
			out = append(out, o)
		}
	})
	return out
}

// WalkOptions calls fn with each of the select n's options, in tree order, and the
// optgroup it is in, nil for none; and with each optgroup as it opens, o nil.
func WalkOptions(n *Node, fn func(o, group *Node)) {
	var group *Node
	var visit func(d *Node)
	visit = func(d *Node) {
		for c := range ChildrenOf(d) {
			switch {
			case BehaviourOf(c) == Choice || holdsNoOption(c, group):
			case BehaviourOf(c) == Offered:
				fn(c, group)
			case c.tag == Optgroup:
				group = c
				fn(nil, c)
				visit(c)
				group = nil
			default:
				visit(c)
			}
		}
	}
	visit(n)
}

// holdsNoOption reports whether HTML counts no option in n, inside a select and its optgroup
// group: in a separator, a datalist, or an optgroup within another.
func holdsNoOption(n, group *Node) bool {
	return n.tag == Hr || n.tag == Optgroup && group != nil || n.TagName() == "datalist"
}

// Walk visits n and its descendants depth first, in document order,
// skipping a node's subtree when fn returns false.
func Walk(n *Node, fn func(*Node) bool) {
	if !fn(n) {
		return
	}
	for c := range ChildrenOf(n) {
		Walk(c, fn)
	}
}

// SetText replaces a text node's text, or an element's children with one
// text node; an element holding only a text node has that node's text set,
// so the same string again changes nothing.
func (n *Node) SetText(s string) {
	if n.is == aDoctype {
		return
	}
	if n.saysItsOwn() {
		if n.text != s {
			flips := (n.text == "") != (s == "")
			n.text = s
			texts.Add(1)
			n.mark(DirtyLayout)
			if flips && n.parent != nil {
				n.parent.settle()
			}
		}
		return
	}
	if only := n.first; only != nil && only.next == nil && KindOf(only) == KindText {
		only.SetText(s)
		return
	}
	for n.first != nil {
		c := n.first
		c.leaves(n)
		n.unlink(c)
	}
	n.Append(NewText(s))
}

// SetStyled replaces the count declarations n is given typed, beside its style
// attribute's text, which was written after the first beforeText of them; nil
// for none. Package rules makes them and reads them back.
func SetStyled(n *Node, declarations any, count, beforeText int) {
	n.pipe.SetStyled(declarations, int32(count), int32(beforeText)) //nolint:gosec // one a property at most
	n.mark(DirtyStyle)
}

// SetState turns the pseudo-classes in f on or off.
func SetState(n *Node, f State, on bool) {
	s := n.state &^ f
	if on {
		s |= f
	}
	if s != n.state {
		n.state = s
		n.mark(DirtyStyle | DirtyState)
	}
}

// Append adds children at the end, taking them from any parent they had. They go exactly
// there: a row given to a table so gets no tbody.
//
// It panics when a child is nil, n itself or a node that holds n.
func (n *Node) Append(children ...*Node) {
	n.moved(int(n.count))
	read := len(children) == 0
	for i, c := range children {
		if why := n.refuses(c); why != "" {
			panic(fmt.Sprintf("ui: Append to a %s: node %d of %d is %s", n.TagName(), i+1, len(children), why))
		}
		if c.parent != nil {
			c.Remove()
		}
		n.linkLast(c)
		if c.isAside() {
			continue
		}
		c.enters(n)
		c.mark(DirtyStyle)
		read = true
	}
	if !read {
		return
	}
	n.changed(Children)
	n.mark(n.movedBy(children...))
	WalkAll(n)
	n.settle()
}

// movedBy is what a node is dirty for once children came or went: nothing is laid out
// again for those that are never drawn, or that n covers, but for an svg, drawn from them.
func (n *Node) movedBy(children ...*Node) Dirty {
	covered := Covers(n) && n.tag != Svg
	if covered || len(children) > 0 && !slices.ContainsFunc(children, isDrawn) {
		return DirtyTree
	}

	return DirtyTree | DirtyLayout
}

func isDrawn(n *Node) bool { return !n.isAside() && !Undrawn(n) }

// InsertBefore puts node in n just before one of n's children, taking it from any parent
// it had. It goes exactly there: a row given to a table so gets no tbody.
//
// It panics when node is nil, n itself or a node that holds n, and when before is nil or
// no child of n. To add at the end, use Append.
func (n *Node) InsertBefore(node, before *Node) {
	if why := n.refuses(node); why != "" {
		panic(fmt.Sprintf("ui: InsertBefore in a %s: the node is %s", n.TagName(), why))
	}
	if before == nil {
		panic(fmt.Sprintf("ui: InsertBefore in a %s: the node to insert before is nil", n.TagName()))
	}
	if before.parent != n || !IsChild(before) {
		panic(fmt.Sprintf("ui: InsertBefore in a %s: a %s is to go before a %s that is none of its children",
			n.TagName(), node.TagName(), before.TagName()))
	}
	if node == before || node.next == before {
		node.putBack()

		return
	}

	node.Remove()
	if node.isAside() {
		n.linkBefore(node, before)

		return
	}
	n.moved(before.place())
	n.linkBefore(node, before)
	node.enters(n)
	node.mark(DirtyStyle)
	n.changed(Children)
	n.mark(n.movedBy(node))
	WalkAll(n)
	n.settle()
}

// refuses says why n cannot hold c, "" when it can.
func (n *Node) refuses(c *Node) string {
	switch {
	case c == nil:
		return "nil"
	case c == n:
		return "that " + n.TagName() + " itself"
	case n.hangsIn(c):
		return "a " + c.TagName() + " that holds it"
	case n.isAside():
		return "a " + c.TagName() + ", which it cannot hold"
	case c.is == aDocument || c.is == aFragment:
		return "a " + c.TagName() + ", which is in no other node"
	}

	return ""
}

// isIn reports whether n is below above, at any depth.
func (n *Node) isIn(above *Node) bool {
	for p := n.parent; p != nil; p = p.parent {
		if p == above {
			return true
		}
	}

	return false
}

// impliedIn is the element HTML's parser puts between a parent and a
// child it does not take itself (Apply).
func impliedIn(parent, child Tag) (Tag, bool) {
	switch {
	case parent == Table && child == Tr:
		return Tbody, true
	case parent == Table && child == Col:
		return Colgroup, true
	}
	return 0, false
}

// Remove takes the node out of its parent, with all it holds; nothing for one that has no
// parent. It can be put back, or in another page.
func (n *Node) Remove() {
	if !IsChild(n) {
		return
	}

	parent := n.parent
	if n.isAside() {
		parent.unlink(n)

		return
	}
	parent.moved(n.place())
	n.leaves(parent)
	WalkAll(parent)
	parent.unlink(n)
	parent.changed(Children)
	parent.mark(parent.movedBy(n))
	parent.settle()
}

// settle keeps Empty in n's state as its children have it, flagging n
// DirtyState alone when that changes: its own style is redone only where
// a selector reads :empty.
func (n *Node) settle() {
	empty := true
	for c := FirstChild(n); c != nil && empty; c = NextSibling(c) {
		empty = c.tag == TextTag && c.text == ""
	}
	if empty != n.state.Has(Empty) {
		n.state ^= Empty
		n.mark(DirtyState)
	}
}

// SetLanguage sets the language of the Document whose root is root, what
// :lang() reads where no lang attribute names one (HTTP's
// Content-Language); css restyles what reads it.
func SetLanguage(root *Node, lang string) {
	if root.pipe.Language() != lang {
		root.pipe.SetLanguage(lang)
		root.changed(LangChanged)
		root.mark(DirtyStyle | DirtyTree)
	}
}

// Invalidate has css restyle n for a change elsewhere that a selector
// reads on it, noted in Changed as key.
func Invalidate(n *Node, key string) {
	n.changed(key)
	n.mark(DirtyStyle | DirtyTree)
}

// moved notes that n's children change from place i: FirstMoved is the
// least such since css last read Changed.
func (n *Node) moved(i int) {
	identities.Add(1)
	if n.tag == Svg {
		n.redrawn()
	}
	place := int32(i) //nolint:gosec // a node counts its children in 32 bits
	if !slices.Contains(n.pipe.Changed, Children) || place < n.pipe.FirstMoved {
		n.pipe.FirstMoved = place
	}
}

// changed notes keys among what changed for css, once each.
func (n *Node) changed(keys ...string) {
	if n.isAside() {
		return
	}
	for _, k := range keys {
		if !slices.Contains(n.pipe.Changed, k) {
			n.pipe.Changed = append(n.pipe.Changed, k)
		}
	}
}

// Forget drops n's last remembered size, and lays n out again where it
// had one, which may have sized it.
func Forget(n *Node) {
	if !n.pipe.Remembers() {
		return
	}
	n.pipe.SetRemembers(false)
	n.mark(DirtyLayout)
}

// changes counts the marks of every tree that may restyle: what was
// worked out of a tree's styles holds while it stays the same. A mark
// of layout alone, as laying out makes, is none.
//
//nolint:gochecknoglobals // a node knows no document of its own to count in
var changes atomic.Uint64

// Changes counts the changes made to the nodes of every tree so far
// that may change a style.
func Changes() uint64 { return changes.Load() }

//nolint:gochecknoglobals // as changes
var texts atomic.Uint64

// Revision grows with each change of the nodes of any tree, those of a text among them, which
// change no style and which Changes leaves out.
func Revision() uint64 { return changes.Load() + texts.Load() }

// mark flags the node and tells its ancestors a descendant changed.
func (n *Node) mark(d Dirty) {
	if n.isAside() {
		return
	}
	if d&^DirtyLayout != 0 {
		changes.Add(1)
	}
	n.pipe.Dirty |= d
	n.unpictured()
	if n.tag == Svg && d&DirtyTree != 0 {
		n.versioned()
	}
	MarkAbove(n)
}

// SetShadow sets the text n shows in place of its children, its parent n
// but not among n's children; placeholder marks a placeholder's.
func SetShadow(n *Node, text string, placeholder bool) {
	s := n.pipe.Shadow()
	if s == nil {
		s = NewText(text)
		s.parent = n
		n.pipe.SetShadow(s)
		n.mark(DirtyLayout)
	} else if s.text != text {
		s.text = text
		n.mark(DirtyLayout)
	}
	if n.pipe.Placeholder() != placeholder {
		n.pipe.SetPlaceholder(placeholder)
		n.mark(DirtyLayout)
	}
}
