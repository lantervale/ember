package dom

import (
	"slices"
	"strings"
)

// Attr is one attribute, kept in the order it was set.
type Attr struct{ Name, Value string }

// Attribute is one attribute as written, id, class and style too, with NameHash of its
// name in lower case, which the cascade files its selectors by.
type Attribute struct {
	Attr
	Hash uint32
	// space is the number of its namespace (attributeSpaces), 0 for none.
	space uint32
}

// Class is one class of an element, with NameHash of it.
type Class struct {
	Name string
	Hash uint32
}

// The attributes a node reads more of than their text.
const (
	idAttr    = "id"
	classAttr = "class"
	styleAttr = "style"
)

// IDChanged and ClassChanged are what an id's or a class's change notes
// in Changed besides its value, for the selectors that read the
// attribute as a string ([id^=…], [class~=…]).
const (
	IDChanged    = "[id"
	ClassChanged = "[class"
)

// StyleChanged is the key of Changed for the style attribute, which css notes itself, from
// DirtyStyleText (NoteStyleText).
const StyleChanged = "[style"

// NoteStyleText notes in Changed that the text of n's style attribute changed, when it did,
// for the selectors that read the attribute.
func NoteStyleText(n *Node) {
	if n.pipe.Dirty&DirtyStyleText == 0 {
		return
	}

	n.changed(StyleChanged)
	n.pipe.Dirty = n.pipe.Dirty&^DirtyStyleText | DirtyTree
}

// AttributesOf is every attribute of n as written, in the order they were set, id, class
// and style among them. The slice is n's own.
func AttributesOf(n *Node) []Attribute { return n.attrs }

// ClassesOf is n's classes, in a slice of n's own.
func ClassesOf(n *Node) []Class { return n.classes }

// IDHash is NameHash of n's id, 0 without one.
func IDHash(n *Node) uint32 { return n.idHash }

// OtherAttrs are n's attributes but its id, class and style, which ID, ClassNames and StyleText
// give.
func OtherAttrs(n *Node) []Attr {
	var attrs []Attr
	for _, a := range n.attrs {
		switch a.Name {
		case idAttr, classAttr, styleAttr:
		default:
			attrs = append(attrs, a.Attr)
		}
	}

	return attrs
}

// Attr is an attribute's value as written, with id, class and style among them. One with a
// namespace is named with its prefix.
func (n *Node) Attr(name string) (string, bool) {
	if i := n.attrAt(name); i >= 0 {
		return n.attrs[i].Value, true
	}

	return "", false
}

// SheetAttr is the attribute of no namespace that [name] asks for in a sheet, name in lower case.
// On an element that is not of HTML the case of a name is left aside, as Chrome has it: viewBox.
func SheetAttr(n *Node, name string) (string, bool) {
	if OfHTML(n) {
		return PlainAttr(n, name)
	}
	for i := range n.attrs {
		if n.attrs[i].space == 0 && strings.EqualFold(n.attrs[i].Name, name) {
			return n.attrs[i].Value, true
		}
	}

	return "", false
}

// attributeKey is how a change of the attribute name is noted in Changed: in lower case, as a
// sheet's selectors ask for it.
func attributeKey(name string) string { return "[" + strings.ToLower(name) }

// PlainAttr is Attr for an attribute of no namespace alone, as a sheet asks for one: another
// may be written with the same name, in a namespace of its own.
func PlainAttr(n *Node, name string) (string, bool) {
	if i := n.plainAt(name); i >= 0 {
		return n.attrs[i].Value, true
	}

	return "", false
}

func (n *Node) attrAt(name string) int {
	for i := range n.attrs {
		if n.attrs[i].Name == name {
			return i
		}
	}

	return -1
}

// plainAt is attrAt of an attribute with no namespace, as id, class and style have none.
func (n *Node) plainAt(name string) int {
	for i := range n.attrs {
		if n.attrs[i].Name == name && n.attrs[i].space == 0 {
			return i
		}
	}

	return -1
}

func (n *Node) plain(name string) string {
	i := n.plainAt(name)
	if i < 0 {
		return ""
	}

	return n.attrs[i].Value
}

func (n *Node) ID() string { return n.plain(idAttr) }

// StyleText is the text of n's style attribute, "" without one.
func StyleText(n *Node) string { return n.plain(styleAttr) }

// ClassNames is n's classes, in a slice of the caller's own.
func ClassNames(n *Node) []string {
	if len(n.classes) == 0 {
		return nil
	}

	names := make([]string, len(n.classes))
	for i, c := range n.classes {
		names[i] = c.Name
	}

	return names
}

func (n *Node) HasClass(c string) bool { return hasClass(n.classes, c) }

func hasClass(classes []Class, name string) bool {
	return slices.ContainsFunc(classes, func(c Class) bool { return c.Name == name })
}

// SetAttr sets an attribute, whose text Attr gives back as written. A new one has no
// namespace.
func (n *Node) SetAttr(name, value string) {
	i := n.attrAt(name)
	if i >= 0 && n.attrs[i].space != 0 {
		n.setSpacedAttr(i, value)

		return
	}

	n.setPlainAttr(name, value)
}

func (n *Node) setPlainAttr(name, value string) {
	switch name {
	case idAttr:
		n.setID(value)
	case classAttr:
		n.setClasses(value)
	case styleAttr:
		n.setStyle(value)
	case formAttr:
		n.endTie()
		n.setAttr(name, value, DirtyStyle|DirtyTree|DirtyLayout)
	default:
		n.setAttr(name, value, DirtyStyle|DirtyTree|DirtyLayout)
	}
}

// SetSelectorAttr sets on n an attribute that only selectors read, as the
// Document's own data-input-device: n is styled again, and what reads it
// below, and laid out only where a style then changed.
func SetSelectorAttr(n *Node, name, value string) {
	n.setAttr(name, value, DirtyStyle|DirtyTree)
}

func (n *Node) setAttr(name, value string, dirty Dirty) {
	if n.write(name, value) {
		if name == typeAttr {
			n.typeWritten()
		}
		n.changed(attributeKey(name))
		n.mark(dirty)
	}
}

// write puts the text of an attribute with no namespace among n's, and reports whether that
// changed them.
func (n *Node) write(name, value string) bool {
	i := n.plainAt(name)
	if i < 0 {
		written := Attribute{Attr: Attr{name, value}, Hash: NameHash('a', strings.ToLower(name))}
		n.attrs = append(n.attrs, written)

		return true
	}
	if n.attrs[i].Value == value {
		return false
	}

	n.attrs[i].Value = value

	return true
}

// RemoveAttr takes an attribute away. What a program gave the element typed stays when its
// style attribute goes (SetStyled).
func (n *Node) RemoveAttr(name string) {
	i := n.attrAt(name)
	if i >= 0 {
		n.removeAttrAt(i)
	}
}

func (n *Node) removeAttrAt(i int) {
	gone := n.attrs[i]
	name, was := gone.Name, gone.Value
	n.attrs = slices.Delete(n.attrs, i, i+1)
	if gone.space != 0 {
		n.spacedChanged(gone)

		return
	}

	if name != styleAttr {
		n.changed(attributeKey(name))
	}
	if name == typeAttr {
		n.typeWritten()
	}
	switch name {
	case formAttr:
		n.endTie()
		n.mark(DirtyStyle | DirtyTree | DirtyLayout)
	case idAttr:
		identities.Add(1)
		n.idHash = 0
		n.changed("#" + was)
		n.mark(DirtyStyle | DirtyTree)
	case classAttr:
		for _, c := range n.classes {
			n.changed("." + c.Name)
		}
		n.classes = nil
		n.mark(DirtyStyle | DirtyTree)
	case styleAttr:
		n.styleGivenLast(DirtyStyle | DirtyStyleText)
	default:
		n.mark(DirtyStyle | DirtyTree | DirtyLayout)
	}
}

func (n *Node) setID(id string) {
	was := n.ID()
	if !n.write(idAttr, id) {
		return
	}

	identities.Add(1)
	n.idHash = 0
	if id != "" {
		n.idHash = NameHash('i', id)
	}
	n.changed("#"+was, "#"+id, IDChanged)
	n.mark(DirtyStyle | DirtyTree)
}

// setClasses writes the class attribute as text, and reads the classes in it.
func (n *Node) setClasses(text string) {
	if !n.write(classAttr, text) {
		return
	}

	was := n.classes
	n.classes = nil
	for name := range strings.FieldsSeq(text) {
		n.classes = append(n.classes, Class{name, NameHash('c', name)})
		if !hasClass(was, name) {
			n.changed("." + name)
		}
	}
	for _, c := range was {
		if !n.HasClass(c.Name) {
			n.changed("." + c.Name)
		}
	}
	n.changed(ClassChanged)
	n.mark(DirtyStyle | DirtyTree)
}

func (n *Node) AddClass(c string) {
	if n.HasClass(c) {
		return
	}

	n.classes = append(n.classes, Class{c, NameHash('c', c)})
	n.classesChanged(c)
}

func (n *Node) RemoveClass(c string) {
	i := slices.IndexFunc(n.classes, func(had Class) bool { return had.Name == c })
	if i < 0 {
		return
	}

	n.classes = slices.Delete(n.classes, i, i+1)
	n.classesChanged(c)
}

// classesChanged writes the class attribute as its classes are now, c added or taken away.
func (n *Node) classesChanged(c string) {
	n.write(classAttr, strings.Join(ClassNames(n), " "))
	n.changed("."+c, ClassChanged)
	n.mark(DirtyStyle | DirtyTree)
}

// setStyle replaces the text of the style attribute, for SetAttr. It wins over the typed
// declarations (SetStyled) written before it on a property both give, even
// when the text is the one it had.
func (n *Node) setStyle(css string) {
	overTyped := n.pipe.BeforeText() < n.pipe.StyledCount()
	written := n.write(styleAttr, css)
	switch {
	case written:
		n.styleGivenLast(DirtyStyle | DirtyStyleText)
	case overTyped:
		n.styleGivenLast(DirtyStyle)
	}
}

// styleGivenLast notes that the style attribute was written, or taken away, after the
// typed declarations, and marks n dirty for it.
func (n *Node) styleGivenLast(dirty Dirty) {
	n.pipe.SetStyled(n.pipe.Styled(), n.pipe.StyledCount(), n.pipe.StyledCount())
	n.mark(dirty)
}
