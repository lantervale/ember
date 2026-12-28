package dom

import "github.com/lantervale/ember/internal/dom"

// For reading web pages: Kind is what a node is.
type Kind = dom.Kind

// For reading web pages: the kinds of node. A CDATA section is a text as well: Node.IsText
// says so, and it is drawn. A comment, a doctype and an instruction are neither drawn nor
// among Node.Children; FirstChild and NextSibling go to them.
const (
	KindElement     = dom.KindElement
	KindText        = dom.KindText
	KindComment     = dom.KindComment
	KindDoctype     = dom.KindDoctype
	KindDocument    = dom.KindDocument
	KindFragment    = dom.KindFragment
	KindInstruction = dom.KindInstruction
	KindCDATA       = dom.KindCDATA
)

// For reading web pages: KindOf is what n is.
func KindOf(n *Node) Kind { return dom.KindOf(n) }

// For reading web pages: NewOfKind is a new node of a kind other than an element's: name is a
// doctype's or a processing instruction's, which Node.TagName gives back, and text what the
// node says. A doctype's two identifiers are its attributes public and system, each where it
// was written. A document and a fragment are in no other node.
//
// It panics for KindElement, which NewElementNS makes.
func NewOfKind(kind Kind, name, text string) *Node { return dom.NewOfKind(kind, name, text) }

// For reading web pages: ContentOf is what a template holds, a fragment that is no child of
// it; nil for another node.
func ContentOf(n *Node) *Node { return dom.ContentOf(n) }
