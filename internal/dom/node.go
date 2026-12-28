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

// Attr is one attribute, kept in the order it was set.
type Attr struct{ Name, Value string }

// Node is an element or a text node.
type Node struct {
	tag Tag
	// behaviour is what the element was given to do, NoBehaviour for its
	// tag's own (Behaviour).
	behaviour Behaviour
	// name is an Unknown element's own tag name, in lower case.
	name    string
	text    string
	id      string
	classes []string
	attrs   []Attr
	// idHash, classHashes and attrHashes are NameHash of the id, of each
	// class and of each attribute's name, kept beside them for the
	// cascade's buckets.
	idHash      uint32
	count       int32
	classHashes []uint32
	attrHashes  []uint32
	style       string
	state       State
	parent      *Node
	// first, next and before link the children, and count is how many n has: see
	// children.go.
	first, next, before *Node
	pipe                Pipeline
	// gen is set on a generated node (NewGenerated).
	gen Pseudo
	// exactNames is set where the case of the element's attributes' names
	// counts (ExactNames).
	exactNames bool
}

// NewElement is an element of tag with no attributes or children; an svg
// keeps the case of its attributes' names (viewBox).
func NewElement(tag Tag) *Node {
	return &Node{tag: tag, state: Empty, pipe: Pipeline{Dirty: DirtyStyle}, exactNames: tag == Svg}
}

// ExactNames reports whether the case of the element's attributes' names
// counts: attr() in a style looks for the name as written, where on an
// HTML element it looks for the lowercase one. It does on an element that
// is not HTML (svg by itself; MathML and the rest as the program says) and
// on every element of an XML document.
func (n *Node) ExactNames() bool { return n.exactNames }

// SetExactNames says whether the case of the element's attributes' names
// counts (ExactNames); attr() may then answer otherwise, so the style is
// marked.
func (n *Node) SetExactNames(exact bool) {
	if n.exactNames == exact {
		return
	}
	n.exactNames = exact
	n.mark(DirtyStyle)
}

// NewNamedElement is an element of a tag ui has none for, as a page's
// unknown or custom element: of tag Unknown, carrying name in lower
// case, matched by a type selector of that name.
func NewNamedElement(name string) *Node {
	n := NewElement(Unknown)
	n.name = strings.ToLower(name)
	return n
}

// TagName is the element's tag name as HTML writes it: its tag's, or an
// Unknown element's own; "#text" for a text node.
func (n *Node) TagName() string {
	if n.tag == Unknown {
		return n.name
	}
	return n.tag.String()
}

// NewText is a text node.
func NewText(s string) *Node {
	return &Node{tag: TextTag, text: s, pipe: Pipeline{Dirty: DirtyStyle}}
}

func (n *Node) Tag() Tag          { return n.tag }
func (n *Node) IsText() bool      { return n.tag == TextTag }
func (n *Node) ID() string        { return n.id }
func (n *Node) Classes() []string { return n.classes }
func (n *Node) Attrs() []Attr     { return n.attrs }

// IDHash, ClassHashes and AttrHashes are NameHash of the id, of each
// class and of each attribute's name, in their order; IDHash says
// nothing of an element without an id.
func (n *Node) IDHash() uint32        { return n.idHash }
func (n *Node) ClassHashes() []uint32 { return n.classHashes }
func (n *Node) AttrHashes() []uint32  { return n.attrHashes }
func (n *Node) Style() string         { return n.style }
func (n *Node) State() State          { return n.state }
func (n *Node) Parent() *Node         { return n.parent }

// Box is the element's border box after the last layout, in the
// document's space, the rectangle Chrome's getBoundingClientRect gives:
// none under a display: none element.
func (n *Node) Box() geom.Rect {
	if n.pipe.Placed == nil {
		return geom.Rect{}
	}
	for p := n; p != nil; p = p.parent {
		if s := p.pipe.Style; s != nil && s.Display == computed.DisplayNone {
			return geom.Rect{}
		}
	}
	return n.pipe.Placed.Rect()
}

// Apply makes the node a child of parent, so nodes go among element
// options.
func (n *Node) Apply(parent *Node) { parent.Append(n) }

func (n *Node) HasClass(c string) bool { return slices.Contains(n.classes, c) }

// Text is a text node's text, or the text of an element's subtree.
func (n *Node) Text() string {
	if n.tag == TextTag {
		return n.text
	}
	var b strings.Builder
	n.Walk(func(d *Node) bool {
		if d.tag == TextTag {
			b.WriteString(d.text)
		}
		return true
	})
	return b.String()
}

// Attr is an attribute's value, with id, class and style among them.
func (n *Node) Attr(name string) (string, bool) {
	switch name {
	case idAttr:
		return n.id, n.id != ""
	case classAttr:
		return strings.Join(n.classes, " "), len(n.classes) > 0
	case styleAttr:
		return n.style, n.style != ""
	}
	for _, a := range n.attrs {
		if a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

// ListBox reports a select shown as a listbox, its options rows of the
// page: one with multiple or a size above 1.
func ListBox(n *Node) bool {
	if n == nil || n.Behaviour() != Choice {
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
// at any depth, but not those of a select inside it.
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
			case c.Behaviour() == Choice:
			case c.Behaviour() == Offered:
				fn(c, group)
			case c.tag == Optgroup && group == nil:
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

// Walk visits n and its descendants depth first, in document order,
// skipping a node's subtree when fn returns false.
func (n *Node) Walk(fn func(*Node) bool) {
	if !fn(n) {
		return
	}
	for c := range ChildrenOf(n) {
		c.Walk(fn)
	}
}

// SetText replaces a text node's text, or an element's children with one
// text node; an element holding only a text node has that node's text set,
// so the same string again changes nothing.
func (n *Node) SetText(s string) {
	if n.tag == TextTag {
		if n.text != s {
			flips := (n.text == "") != (s == "")
			n.text = s
			n.mark(DirtyLayout)
			if flips && n.parent != nil {
				n.parent.settle()
			}
		}
		return
	}
	if n.count == 1 && n.first.tag == TextTag {
		n.first.SetText(s)
		return
	}
	for c := range ChildrenOf(n) {
		c.leaves(n)
		n.unlink(c)
	}
	n.Append(NewText(s))
}

// IDChanged and ClassChanged are what an id's or a class's change notes
// in Changed besides its value, for the selectors that read the
// attribute as a string ([id^=…], [class~=…]).
const (
	IDChanged    = "[id"
	ClassChanged = "[class"
)

func (n *Node) SetID(id string) {
	if n.id != id {
		n.changed("#"+n.id, "#"+id, IDChanged)
		n.id = id
		n.idHash = NameHash('i', id)
		n.mark(DirtyStyle | DirtyTree)
	}
}

// The attributes kept in fields of their own.
const (
	idAttr    = "id"
	classAttr = "class"
	styleAttr = "style"
)

// SetAttr sets an attribute; id, class and style go to their own fields.
func (n *Node) SetAttr(name, value string) {
	switch name {
	case idAttr:
		n.SetID(value)
		return
	case classAttr:
		now := strings.Fields(value)
		for _, c := range n.classes {
			if !slices.Contains(now, c) {
				n.changed("."+c, ClassChanged)
			}
		}
		for _, c := range now {
			if !slices.Contains(n.classes, c) {
				n.changed("."+c, ClassChanged)
			}
		}
		n.classes = now
		n.classHashes = classHashesOf(now)
		n.mark(DirtyStyle | DirtyTree)
		return
	case styleAttr:
		n.setStyle(value)
		return
	}
	n.setAttr(name, value, DirtyStyle|DirtyTree|DirtyLayout)
}

// SetSelectorAttr sets on n an attribute that only selectors read, as the
// Document's own data-input-device: n is styled again, and what reads it
// below, and laid out only where a style then changed.
func SetSelectorAttr(n *Node, name, value string) {
	n.setAttr(name, value, DirtyStyle|DirtyTree)
}

func (n *Node) setAttr(name, value string, dirty Dirty) {
	for i, a := range n.attrs {
		if a.Name == name {
			if a.Value != value {
				n.attrs[i].Value = value
				n.changed("[" + name)
				n.mark(dirty)
			}
			return
		}
	}
	n.attrs = append(n.attrs, Attr{name, value})
	n.attrHashes = append(n.attrHashes, NameHash('a', name))
	n.changed("[" + name)
	n.mark(dirty)
}

// RemoveAttr takes an attribute away. What a program gave the element typed stays when its
// style attribute goes (SetStyled).
func (n *Node) RemoveAttr(name string) {
	switch name {
	case idAttr, classAttr, styleAttr:
		n.SetAttr(name, "")
		return
	}

	i := slices.IndexFunc(n.attrs, func(a Attr) bool { return a.Name == name })
	if i >= 0 {
		n.attrs = slices.Delete(n.attrs, i, i+1)
		n.attrHashes = slices.Delete(n.attrHashes, i, i+1)
		n.changed("[" + name)
		n.mark(DirtyStyle | DirtyTree | DirtyLayout)
	}
}

// setStyle replaces the text of the style attribute, for SetAttr. It wins over the typed
// declarations (SetStyled) written before it on a property both give, even
// when the text is the one it had.
func (n *Node) setStyle(css string) {
	overTyped := n.pipe.BeforeText() < n.pipe.StyledCount()
	if n.style == css && !overTyped {
		return
	}

	n.style = css
	n.pipe.SetStyled(n.pipe.Styled(), n.pipe.StyledCount(), n.pipe.StyledCount())
	n.mark(DirtyStyle)
}

// SetStyled replaces the count declarations n is given typed, beside its style
// attribute's text, which was written after the first beforeText of them; nil
// for none. Package rules makes them and reads them back.
func (n *Node) SetStyled(declarations any, count, beforeText int) {
	n.pipe.SetStyled(declarations, int32(count), int32(beforeText)) //nolint:gosec // one a property at most
	n.mark(DirtyStyle)
}

func (n *Node) AddClass(c string) {
	if !n.HasClass(c) {
		n.classes = append(n.classes, c)
		n.classHashes = append(n.classHashes, NameHash('c', c))
		n.changed("."+c, ClassChanged)
		n.mark(DirtyStyle | DirtyTree)
	}
}

func (n *Node) RemoveClass(c string) {
	if i := slices.Index(n.classes, c); i >= 0 {
		n.classes = slices.Delete(n.classes, i, i+1)
		n.classHashes = slices.Delete(n.classHashes, i, i+1)
		n.changed("."+c, ClassChanged)
		n.mark(DirtyStyle | DirtyTree)
	}
}

// SetState turns the pseudo-classes in f on or off.
func (n *Node) SetState(f State, on bool) {
	s := n.state &^ f
	if on {
		s |= f
	}
	if s != n.state {
		n.state = s
		n.mark(DirtyStyle | DirtyState)
	}
}

// Append adds children at the end, taking them from any parent they had.
//
// A row given to a table goes in its last child when that is a tbody,
// else in a new tbody, and a col in a colgroup the same way, as HTML's
// parser places them.
//
// It panics when a child is nil, n itself or a node that holds n.
func (n *Node) Append(children ...*Node) {
	n.moved(int(n.count))
	for i, c := range children {
		if why := n.refuses(c); why != "" {
			panic(fmt.Sprintf("ui: Append to a %s: node %d of %d is %s", n.TagName(), i+1, len(children), why))
		}
		if wrap, ok := impliedIn(n.tag, c.tag); ok {
			body := LastChild(n)
			if body == nil || body.tag != wrap {
				body = NewElement(wrap)
				n.Append(body)
			}
			body.Append(c)
			continue
		}
		if c.parent != nil {
			c.Remove()
		}
		n.linkLast(c)
		c.enters(n)
		c.mark(DirtyStyle)
	}
	n.changed(Children)
	n.mark(DirtyTree | DirtyLayout)
	n.settle()
}

// InsertBefore puts child in n just before one of n's children, taking it from any parent
// it had. It goes exactly there: a row given to a table so gets no tbody.
//
// It panics when child is nil, n itself or a node that holds n, and when before is nil or
// no child of n. To add at the end, use Append.
func (n *Node) InsertBefore(child, before *Node) {
	if why := n.refuses(child); why != "" {
		panic(fmt.Sprintf("ui: InsertBefore in a %s: the node is %s", n.TagName(), why))
	}
	if before == nil {
		panic(fmt.Sprintf("ui: InsertBefore in a %s: the node to insert before is nil", n.TagName()))
	}
	if before.parent != n || !IsChild(before) {
		panic(fmt.Sprintf("ui: InsertBefore in a %s: a %s is to go before a %s that is none of its children",
			n.TagName(), child.TagName(), before.TagName()))
	}
	if child == before || child.next == before {
		return
	}

	if child.parent != nil {
		child.Remove()
	}
	n.moved(before.place())
	n.linkBefore(child, before)
	child.enters(n)
	child.mark(DirtyStyle)
	n.changed(Children)
	n.mark(DirtyTree | DirtyLayout)
	n.settle()
}

// refuses says why n cannot hold c, "" when it can.
func (n *Node) refuses(c *Node) string {
	switch {
	case c == nil:
		return "nil"
	case c == n:
		return "that " + n.TagName() + " itself"
	case n.isIn(c):
		return "a " + c.TagName() + " that holds it"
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
// child it does not take itself.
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
	parent.moved(n.place())
	n.leaves(parent)
	parent.unlink(n)
	parent.changed(Children)
	parent.mark(DirtyTree | DirtyLayout)
	parent.settle()
}

// settle keeps Empty in n's state as its children have it, flagging n
// DirtyState alone when that changes: its own style is redone only where
// a selector reads :empty.
func (n *Node) settle() {
	empty := true
	for c := n.first; c != nil && empty; c = c.next {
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
		root.changed("[lang")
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
	if !slices.Contains(n.pipe.Changed, Children) || i < n.pipe.FirstMoved {
		n.pipe.FirstMoved = i
	}
}

// changed notes keys among what changed for css, once each.
func (n *Node) changed(keys ...string) {
	for _, k := range keys {
		if !slices.Contains(n.pipe.Changed, k) {
			n.pipe.Changed = append(n.pipe.Changed, k)
		}
	}
}

// Forget drops n's last remembered size, and lays n out again where it
// had one, which may have sized it.
func (n *Node) Forget() {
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

// mark flags the node and tells its ancestors a descendant changed.
func (n *Node) mark(d Dirty) {
	if d&^DirtyLayout != 0 {
		changes.Add(1)
	}
	n.pipe.Dirty |= d
	if n.pipe.rare != nil && n.pipe.rare.picture != nil {
		n.pipe.rare.picture.url = ""
	}
	for p := n.parent; p != nil; p = p.parent {
		p.pipe.Dirty |= DirtyDescendant
	}
}

// SetShadow sets the text n shows in place of its children, its parent n
// but not among n's children; placeholder marks a placeholder's.
func (n *Node) SetShadow(text string, placeholder bool) {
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
