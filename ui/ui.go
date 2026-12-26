// Package ui builds UI as modern HTML elements styled by a CSS subset,
// written from Go and never parsed (decision 0049, docs/design/ui.md).
// A Document holds one tree per window; its nodes are laid out the way
// Chrome lays out the same page, which ui/export writes.
package ui

import (
	"strconv"

	"github.com/lantervale/ember/internal/dom"
)

// Node is an element or a text node of a Document's tree.
type Node = dom.Node

// Arg is what an element's constructor takes: an attribute, or a child,
// since a *Node is one.
type Arg interface{ Apply(*Node) }

type option func(*Node)

func (o option) Apply(n *Node) { o(n) }

// element is an element of tag, built inside ui, which imports no name of html.
func element(tag dom.Tag, args ...Arg) *Node {
	n := dom.NewElement(tag)
	for _, a := range args {
		a.Apply(n)
	}
	return n
}

func Div(args ...Arg) *Node     { return element(dom.Div, args...) }
func Section(args ...Arg) *Node { return element(dom.Section, args...) }
func Header(args ...Arg) *Node  { return element(dom.Header, args...) }
func Footer(args ...Arg) *Node  { return element(dom.Footer, args...) }
func Nav(args ...Arg) *Node     { return element(dom.Nav, args...) }
func Main(args ...Arg) *Node    { return element(dom.Main, args...) }

// Element is an element of a tag ui has none for, name, as a page's
// unknown or custom element (final, x-card): inline by default, with no
// look of its own, matched by a type selector of its name whatever the
// case, and written back by that name (decision 0278).
func Element(name string, args ...Arg) *Node {
	n := dom.NewNamedElement(name)
	for _, a := range args {
		a.Apply(n)
	}
	return n
}
func Aside(args ...Arg) *Node   { return element(dom.Aside, args...) }
func Article(args ...Arg) *Node { return element(dom.Article, args...) }
func P(args ...Arg) *Node       { return element(dom.P, args...) }
func H1(args ...Arg) *Node      { return element(dom.H1, args...) }
func H2(args ...Arg) *Node      { return element(dom.H2, args...) }
func H3(args ...Arg) *Node      { return element(dom.H3, args...) }
func H4(args ...Arg) *Node      { return element(dom.H4, args...) }
func Span(args ...Arg) *Node    { return element(dom.Span, args...) }
func Strong(args ...Arg) *Node  { return element(dom.Strong, args...) }
func Em(args ...Arg) *Node      { return element(dom.Em, args...) }
func Code(args ...Arg) *Node    { return element(dom.Code, args...) }
func Kbd(args ...Arg) *Node     { return element(dom.Kbd, args...) }
func Samp(args ...Arg) *Node    { return element(dom.Samp, args...) }
func Pre(args ...Arg) *Node     { return element(dom.Pre, args...) }

func Ul(args ...Arg) *Node { return element(dom.Ul, args...) }
func Ol(args ...Arg) *Node { return element(dom.Ol, args...) }

// Li is a list item: a bullet in a Ul or a Menu, its number in an Ol (from the list's start
// attribute, 1 unless set).
func Li(args ...Arg) *Node         { return element(dom.Li, args...) }
func Dl(args ...Arg) *Node         { return element(dom.Dl, args...) }
func Dt(args ...Arg) *Node         { return element(dom.Dt, args...) }
func Dd(args ...Arg) *Node         { return element(dom.Dd, args...) }
func H5(args ...Arg) *Node         { return element(dom.H5, args...) }
func H6(args ...Arg) *Node         { return element(dom.H6, args...) }
func Blockquote(args ...Arg) *Node { return element(dom.Blockquote, args...) }
func Figure(args ...Arg) *Node     { return element(dom.Figure, args...) }
func Figcaption(args ...Arg) *Node { return element(dom.Figcaption, args...) }
func Form(args ...Arg) *Node       { return element(dom.Form, args...) }
func Address(args ...Arg) *Node    { return element(dom.Address, args...) }
func Hgroup(args ...Arg) *Node     { return element(dom.Hgroup, args...) }
func Menu(args ...Arg) *Node       { return element(dom.Menu, args...) }
func Search(args ...Arg) *Node     { return element(dom.Search, args...) }

// A is a link: with an href it takes the focus and clicks, by the pointer, Enter or a pad, as a
// button does. ui opens nothing itself: what a click does is its OnClick.
func A(args ...Arg) *Node     { return element(dom.A, args...) }
func B(args ...Arg) *Node     { return element(dom.B, args...) }
func I(args ...Arg) *Node     { return element(dom.I, args...) }
func U(args ...Arg) *Node     { return element(dom.U, args...) }
func S(args ...Arg) *Node     { return element(dom.S, args...) }
func Small(args ...Arg) *Node { return element(dom.Small, args...) }
func Abbr(args ...Arg) *Node  { return element(dom.Abbr, args...) }
func Cite(args ...Arg) *Node  { return element(dom.Cite, args...) }
func Mark(args ...Arg) *Node  { return element(dom.Mark, args...) }
func Time(args ...Arg) *Node  { return element(dom.Time, args...) }
func Var(args ...Arg) *Node   { return element(dom.Var, args...) }
func Del(args ...Arg) *Node   { return element(dom.Del, args...) }
func Ins(args ...Arg) *Node   { return element(dom.Ins, args...) }
func Dfn(args ...Arg) *Node   { return element(dom.Dfn, args...) }
func Bdi(args ...Arg) *Node   { return element(dom.Bdi, args...) }
func Bdo(args ...Arg) *Node   { return element(dom.Bdo, args...) }
func Data(args ...Arg) *Node  { return element(dom.DataElement, args...) }

// Ruby is a ruby: its bases with their annotations over them (Rt), each
// base its text or an Rb.
func Ruby(args ...Arg) *Node { return element(dom.Ruby, args...) }
func Rb(args ...Arg) *Node   { return element(dom.Rb, args...) }
func Rt(args ...Arg) *Node   { return element(dom.Rt, args...) }
func Rtc(args ...Arg) *Node  { return element(dom.Rtc, args...) }

// Rp is the parenthesis a browser without ruby shows round an annotation,
// which ruby hides.
func Rp(args ...Arg) *Node { return element(dom.Rp, args...) }

// Br breaks the line it is in.
func Br(args ...Arg) *Node     { return element(dom.Br, args...) }
func Center(args ...Arg) *Node { return element(dom.Center, args...) }
func Big(args ...Arg) *Node    { return element(dom.Big, args...) }

// Font is the old font element, a span: its color, size and face attributes style nothing.
func Font(args ...Arg) *Node { return element(dom.Font, args...) }
func Sub(args ...Arg) *Node  { return element(dom.Sub, args...) }
func Sup(args ...Arg) *Node  { return element(dom.Sup, args...) }

// Q is a short quotation: its text stands between “ and ”.
func Q(args ...Arg) *Node { return element(dom.Q, args...) }

// Fieldset is a bordered group of a form's controls; a Legend that is its first child stands on
// its top border, which leaves a gap for it.
func Fieldset(args ...Arg) *Node { return element(dom.Fieldset, args...) }
func Legend(args ...Arg) *Node   { return element(dom.Legend, args...) }

// Label is a label element. As in HTML, a click on it focuses and clicks
// the control it names (For's id, else the first control inside it), and
// its text names that control for automation.
func Label(args ...Arg) *Node    { return element(dom.Label, args...) }
func Button(args ...Arg) *Node   { return element(dom.Button, args...) }
func Select(args ...Arg) *Node   { return element(dom.Select, args...) }
func Textarea(args ...Arg) *Node { return element(dom.Textarea, args...) }
func Details(args ...Arg) *Node  { return element(dom.Details, args...) }
func Summary(args ...Arg) *Node  { return element(dom.Summary, args...) }
func Dialog(args ...Arg) *Node   { return element(dom.Dialog, args...) }
func Table(args ...Arg) *Node    { return element(dom.Table, args...) }
func Thead(args ...Arg) *Node    { return element(dom.Thead, args...) }
func Tbody(args ...Arg) *Node    { return element(dom.Tbody, args...) }
func Tfoot(args ...Arg) *Node    { return element(dom.Tfoot, args...) }
func Caption(args ...Arg) *Node  { return element(dom.Caption, args...) }
func Col(args ...Arg) *Node      { return element(dom.Col, args...) }
func Colgroup(args ...Arg) *Node { return element(dom.Colgroup, args...) }
func Tr(args ...Arg) *Node       { return element(dom.Tr, args...) }
func Th(args ...Arg) *Node       { return element(dom.Th, args...) }
func Td(args ...Arg) *Node       { return element(dom.Td, args...) }
func Progress(args ...Arg) *Node { return element(dom.Progress, args...) }
func Meter(args ...Arg) *Node    { return element(dom.Meter, args...) }
func Img(args ...Arg) *Node      { return element(dom.Img, args...) }
func Hr(args ...Arg) *Node       { return element(dom.Hr, args...) }

// Picture holds the sources an img chooses its picture from, then the
// img: the first Source whose media holds and whose type ui reads gives
// its srcset and sizes, else the img's own.
func Picture(args ...Arg) *Node { return element(dom.PictureElement, args...) }

// Source is a picture's offer of pictures: its srcset, sizes, media
// and type.
func Source(args ...Arg) *Node { return element(dom.Source, args...) }

// Svg is an svg element showing markup, the SVG inside it: a picture
// drawn at the size the element takes, by its width and height
// attributes, its viewBox and the rules that name it, with currentColor
// the colour of its text. n.SetMarkup changes what it shows. It needs
// ui/svg imported.
func Svg(markup string, args ...Arg) *Node {
	n := element(dom.Svg, args...)
	n.SetMarkup(markup)
	return n
}

// PictureOf is the address of the picture n shows: an img's src, or the
// candidate its srcset or its picture's sources gave it as Chrome's
// currentSrc, an svg element's markup as a data URL. ok is false for an
// element with none.
func PictureOf(n *Node) (string, bool) { return dom.Picture(n) }

// Option is an option element of a select.
func Option(args ...Arg) *Node { return element(dom.Option, args...) }

// Optgroup is a select's group of options under label: the label stands
// in the list in bold and is never chosen, its options indented below
// it. Disabled disables them all.
func Optgroup(label string, args ...Arg) *Node {
	return element(dom.Optgroup, append([]Arg{Attr("label", label)}, args...)...)
}

// Input is an input, of Type "text" unless set.
func Input(args ...Arg) *Node { return element(dom.Input, args...) }

// ID sets the id attribute, read back with Node.ID.
func ID(id string) Arg { return option(func(n *Node) { n.SetID(id) }) }

// Class adds classes, read back with Node.Classes.
func Class(names ...string) Arg {
	return option(func(n *Node) {
		for _, c := range names {
			n.AddClass(c)
		}
	})
}

// Text adds a text node, read back with Node.Text.
func Text(s string) Arg { return option(func(n *Node) { n.Append(dom.NewText(s)) }) }

// Attr sets any attribute, read back with Node.Attr. The style attribute is CSS text:
// css.Style adds to it, and only a program that imports ember/css has it read.
func Attr(name, value string) Arg { return option(func(n *Node) { n.SetAttr(name, value) }) }

// ExactNames says the case of the element's attributes' names counts, as it
// does on an element that is not HTML (MathML; an svg says it by itself) and
// on every element of an XML document: attr() in a style then looks for the
// name as written, where on an HTML element it looks for the lowercase one.
// Read back with Node.ExactNames, changed with Node.SetExactNames.
func ExactNames() Arg { return option(func(n *Node) { n.SetExactNames(true) }) }

// Type sets an input's type, read back with Node.Attr("type").
func Type(t string) Arg { return Attr("type", t) }

// Value sets a control's value, read back with Node.Attr("value").
func Value(v string) Arg { return Attr("value", v) }

// For names the element a label is for, read back with Node.Attr("for").
func For(id string) Arg { return Attr("for", id) }

// Placeholder is a text field's or select's text while empty, read back
// with Node.Attr("placeholder").
func Placeholder(text string) Arg { return Attr("placeholder", text) }

func flag(name string, on bool) Arg {
	return option(func(n *Node) {
		if on {
			n.SetAttr(name, "")
		} else {
			n.RemoveAttr(name)
		}
	})
}

// Checked starts a checkbox checked, read back with Document.Checked.
func Checked(on bool) Arg { return flag("checked", on) }

// Open starts a details open, read back with Node.Attr("open").
func Open() Arg { return flag("open", true) }

// Disabled disables a control, read back with Node.Attr("disabled").
func Disabled() Arg { return flag("disabled", true) }

// Draggable lets the element be dragged onto a drop target, as the DOM's
// draggable="true" (decision 0062).
func Draggable() Arg { return Attr("draggable", attrTrue) }

// Selected starts an option chosen, read back with Document.Selected.
func Selected() Arg { return flag("selected", true) }

// TabIndex makes any element focusable in tab order i (-1 for click
// only), read back with Node.Attr("tabindex").
func TabIndex(i int) Arg { return Attr("tabindex", strconv.Itoa(i)) }
