package dom

// being is what a node is, in one byte of it: an element of a namespace, or a node of another
// kind. A text is an inHTML of tag TextTag.
type being uint8

const (
	inHTML being = iota
	// inXHTML is HTML too, on an element of an XML document (SetExactNames).
	inXHTML
	inSVG
	inMathML
	inNone
	// inOther is a namespace the node keeps the address of (Pipeline.Namespace).
	inOther

	// aCDATA is a text, of tag TextTag. Those after it are of tag Unknown.
	aCDATA
	aDocument
	aFragment

	// aComment and those after it stand aside (isAside).
	aComment
	aDoctype
	anInstruction
)

// Kind is what a node is.
type Kind uint8

// The kinds of node.
const (
	KindElement Kind = iota + 1
	KindText
	KindComment
	KindDoctype
	KindDocument
	KindFragment
	KindInstruction
	KindCDATA
)

// KindOf is what n is.
func KindOf(n *Node) Kind {
	switch n.is { //nolint:exhaustive // the others are elements and texts
	case aCDATA:
		return KindCDATA
	case aDocument:
		return KindDocument
	case aFragment:
		return KindFragment
	case aComment:
		return KindComment
	case aDoctype:
		return KindDoctype
	case anInstruction:
		return KindInstruction
	}
	if n.tag == TextTag {
		return KindText
	}

	return KindElement
}

// IsElement reports an element: no text, and no node of another kind.
func IsElement(n *Node) bool { return n.is <= inOther && n.tag != TextTag }

// isAside reports a node that is in the tree and that neither the engine nor an app's
// developer is given: it has no style and no box, no selector counts it, and putting it in a
// page or changing it asks for nothing.
func (n *Node) isAside() bool { return n.is >= aComment }

// saysItsOwn reports a node whose text is its own, and not that of what it holds.
func (n *Node) saysItsOwn() bool {
	return n.tag == TextTag || n.is == aComment || n.is == anInstruction
}

// NewOfKind is a node of a kind other than an element's: name is a doctype's or a processing
// instruction's, text what the node says. A doctype's two identifiers are its attributes
// public and system, each where it was written.
//
// It panics for KindElement, which NewElementNS makes.
func NewOfKind(kind Kind, name, text string) *Node {
	switch kind {
	case KindText:
		return NewText(text)
	case KindCDATA:
		n := NewText(text)
		n.is = aCDATA

		return n
	case KindComment:
		return newBeing(aComment, text)
	case KindDoctype:
		return newBeing(aDoctype, name)
	case KindDocument:
		return newBeing(aDocument, "")
	case KindFragment:
		return newBeing(aFragment, "")
	case KindInstruction:
		n := newBeing(anInstruction, text)
		n.pipe.SetTarget(name)

		return n
	case KindElement:
	}

	panic("dom: NewOfKind makes no element: NewElementNS does")
}

func newBeing(is being, text string) *Node {
	return &Node{
		tag:   Unknown,
		is:    is,
		text:  text,
		state: Empty,
		pipe:  Pipeline{Dirty: DirtyStyle},
	}
}

// nameOfKind is the name of a node that is no element: its own, or a script's nodeName.
func (n *Node) nameOfKind() string {
	switch n.is { //nolint:exhaustive // the others are elements
	case aDoctype:
		return n.text
	case anInstruction:
		return n.pipe.Target()
	case aComment:
		return "#comment"
	case aDocument:
		return "#document"
	case aFragment:
		return "#document-fragment"
	}

	return "#cdata-section"
}

// ContentOf is what a template of HTML holds, a fragment that is no child of it, made when it
// is first asked for; nil for another node.
func ContentOf(n *Node) *Node {
	if !IsElement(n) || n.is > inXHTML || n.TagName() != "template" {
		return nil
	}

	content := n.pipe.Content()
	if content == nil {
		content = NewOfKind(KindFragment, "", "")
		content.pipe.SetHangsOn(n)
		n.pipe.SetContent(content)
	}

	return content
}
