package html

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

func element(tag dom.Tag, args []ui.Arg) *ui.Node {
	n := dom.NewElement(tag)
	for _, a := range args {
		a.Apply(n)
	}

	return n
}

func Div(args ...ui.Arg) *ui.Node     { return element(dom.Div, args) }
func Section(args ...ui.Arg) *ui.Node { return element(dom.Section, args) }
func Header(args ...ui.Arg) *ui.Node  { return element(dom.Header, args) }
func Footer(args ...ui.Arg) *ui.Node  { return element(dom.Footer, args) }
func Nav(args ...ui.Arg) *ui.Node     { return element(dom.Nav, args) }
func Main(args ...ui.Arg) *ui.Node    { return element(dom.Main, args) }

func Aside(args ...ui.Arg) *ui.Node   { return element(dom.Aside, args) }
func Article(args ...ui.Arg) *ui.Node { return element(dom.Article, args) }
func P(args ...ui.Arg) *ui.Node       { return element(dom.P, args) }
func H1(args ...ui.Arg) *ui.Node      { return element(dom.H1, args) }
func H2(args ...ui.Arg) *ui.Node      { return element(dom.H2, args) }
func H3(args ...ui.Arg) *ui.Node      { return element(dom.H3, args) }
func H4(args ...ui.Arg) *ui.Node      { return element(dom.H4, args) }
func Span(args ...ui.Arg) *ui.Node    { return element(dom.Span, args) }
func Strong(args ...ui.Arg) *ui.Node  { return element(dom.Strong, args) }
func Em(args ...ui.Arg) *ui.Node      { return element(dom.Em, args) }
func Code(args ...ui.Arg) *ui.Node    { return element(dom.Code, args) }
func Kbd(args ...ui.Arg) *ui.Node     { return element(dom.Kbd, args) }
func Samp(args ...ui.Arg) *ui.Node    { return element(dom.Samp, args) }
func Pre(args ...ui.Arg) *ui.Node     { return element(dom.Pre, args) }

func Ul(args ...ui.Arg) *ui.Node { return element(dom.Ul, args) }
func Ol(args ...ui.Arg) *ui.Node { return element(dom.Ol, args) }

// Li is a list item: a bullet in a Ul or a Menu, its number in an Ol (from the list's start
// attribute, 1 unless set).
func Li(args ...ui.Arg) *ui.Node         { return element(dom.Li, args) }
func Dl(args ...ui.Arg) *ui.Node         { return element(dom.Dl, args) }
func Dt(args ...ui.Arg) *ui.Node         { return element(dom.Dt, args) }
func Dd(args ...ui.Arg) *ui.Node         { return element(dom.Dd, args) }
func H5(args ...ui.Arg) *ui.Node         { return element(dom.H5, args) }
func H6(args ...ui.Arg) *ui.Node         { return element(dom.H6, args) }
func Blockquote(args ...ui.Arg) *ui.Node { return element(dom.Blockquote, args) }
func Figure(args ...ui.Arg) *ui.Node     { return element(dom.Figure, args) }
func Figcaption(args ...ui.Arg) *ui.Node { return element(dom.Figcaption, args) }
func Form(args ...ui.Arg) *ui.Node       { return element(dom.Form, args) }
func Address(args ...ui.Arg) *ui.Node    { return element(dom.Address, args) }
func Hgroup(args ...ui.Arg) *ui.Node     { return element(dom.Hgroup, args) }
func Menu(args ...ui.Arg) *ui.Node       { return element(dom.Menu, args) }
func Search(args ...ui.Arg) *ui.Node     { return element(dom.Search, args) }

// A is a link: with an href it takes the focus and clicks, by the pointer, Enter or a pad, as a
// button does. ui opens nothing itself: what a click does is its OnClick.
func A(args ...ui.Arg) *ui.Node     { return element(dom.A, args) }
func B(args ...ui.Arg) *ui.Node     { return element(dom.B, args) }
func I(args ...ui.Arg) *ui.Node     { return element(dom.I, args) }
func U(args ...ui.Arg) *ui.Node     { return element(dom.U, args) }
func S(args ...ui.Arg) *ui.Node     { return element(dom.S, args) }
func Small(args ...ui.Arg) *ui.Node { return element(dom.Small, args) }
func Abbr(args ...ui.Arg) *ui.Node  { return element(dom.Abbr, args) }
func Cite(args ...ui.Arg) *ui.Node  { return element(dom.Cite, args) }
func Mark(args ...ui.Arg) *ui.Node  { return element(dom.Mark, args) }
func Time(args ...ui.Arg) *ui.Node  { return element(dom.Time, args) }
func Var(args ...ui.Arg) *ui.Node   { return element(dom.Var, args) }
func Del(args ...ui.Arg) *ui.Node   { return element(dom.Del, args) }
func Ins(args ...ui.Arg) *ui.Node   { return element(dom.Ins, args) }
func Dfn(args ...ui.Arg) *ui.Node   { return element(dom.Dfn, args) }
func Bdi(args ...ui.Arg) *ui.Node   { return element(dom.Bdi, args) }
func Bdo(args ...ui.Arg) *ui.Node   { return element(dom.Bdo, args) }
func Data(args ...ui.Arg) *ui.Node  { return element(dom.DataElement, args) }

// Ruby is a ruby: its bases with their annotations over them (Rt), each
// base its text or an Rb.
func Ruby(args ...ui.Arg) *ui.Node { return element(dom.Ruby, args) }
func Rb(args ...ui.Arg) *ui.Node   { return element(dom.Rb, args) }
func Rt(args ...ui.Arg) *ui.Node   { return element(dom.Rt, args) }
func Rtc(args ...ui.Arg) *ui.Node  { return element(dom.Rtc, args) }

// Rp is the parenthesis a browser without ruby shows round an annotation,
// which ruby hides.
func Rp(args ...ui.Arg) *ui.Node { return element(dom.Rp, args) }

// Br breaks the line it is in.
func Br(args ...ui.Arg) *ui.Node     { return element(dom.Br, args) }
func Center(args ...ui.Arg) *ui.Node { return element(dom.Center, args) }
func Big(args ...ui.Arg) *ui.Node    { return element(dom.Big, args) }

// Font is the old font element, a span: its color, size and face attributes style nothing.
func Font(args ...ui.Arg) *ui.Node { return element(dom.Font, args) }
func Sub(args ...ui.Arg) *ui.Node  { return element(dom.Sub, args) }
func Sup(args ...ui.Arg) *ui.Node  { return element(dom.Sup, args) }

// Q is a short quotation: its text stands between “ and ”.
func Q(args ...ui.Arg) *ui.Node { return element(dom.Q, args) }

// Fieldset is a bordered group of a form's controls; a Legend that is its first child stands on
// its top border, which leaves a gap for it.
func Fieldset(args ...ui.Arg) *ui.Node { return element(dom.Fieldset, args) }
func Legend(args ...ui.Arg) *ui.Node   { return element(dom.Legend, args) }

// Label is a label element. As in HTML, a click on it focuses and clicks
// the control it names (For's id, else the first control inside it), and
// its text names that control for automation.
func Label(args ...ui.Arg) *ui.Node    { return element(dom.Label, args) }
func Button(args ...ui.Arg) *ui.Node   { return element(dom.Button, args) }
func Select(args ...ui.Arg) *ui.Node   { return element(dom.Select, args) }
func Textarea(args ...ui.Arg) *ui.Node { return element(dom.Textarea, args) }
func Details(args ...ui.Arg) *ui.Node  { return element(dom.Details, args) }
func Summary(args ...ui.Arg) *ui.Node  { return element(dom.Summary, args) }
func Dialog(args ...ui.Arg) *ui.Node   { return element(dom.Dialog, args) }
func Table(args ...ui.Arg) *ui.Node    { return element(dom.Table, args) }
func Thead(args ...ui.Arg) *ui.Node    { return element(dom.Thead, args) }
func Tbody(args ...ui.Arg) *ui.Node    { return element(dom.Tbody, args) }
func Tfoot(args ...ui.Arg) *ui.Node    { return element(dom.Tfoot, args) }
func Caption(args ...ui.Arg) *ui.Node  { return element(dom.Caption, args) }
func Col(args ...ui.Arg) *ui.Node      { return element(dom.Col, args) }
func Colgroup(args ...ui.Arg) *ui.Node { return element(dom.Colgroup, args) }
func Tr(args ...ui.Arg) *ui.Node       { return element(dom.Tr, args) }
func Th(args ...ui.Arg) *ui.Node       { return element(dom.Th, args) }
func Td(args ...ui.Arg) *ui.Node       { return element(dom.Td, args) }
func Progress(args ...ui.Arg) *ui.Node { return element(dom.Progress, args) }
func Meter(args ...ui.Arg) *ui.Node    { return element(dom.Meter, args) }
func Img(args ...ui.Arg) *ui.Node      { return element(dom.Img, args) }
func Hr(args ...ui.Arg) *ui.Node       { return element(dom.Hr, args) }

// Picture holds the sources an img chooses its picture from, then the
// img: the first Source whose media holds and whose type ui reads gives
// its srcset and sizes, else the img's own.
func Picture(args ...ui.Arg) *ui.Node { return element(dom.PictureElement, args) }

// Source is a picture's offer of pictures: its srcset, sizes, media
// and type.
func Source(args ...ui.Arg) *ui.Node { return element(dom.Source, args) }

// Svg is an svg element showing markup, the SVG inside it: a picture
// drawn at the size the element takes, by its width and height
// attributes, its viewBox and the rules that name it, with currentColor
// the colour of its text. To show another, put another Svg in its place.
// It needs ui/svg imported.
func Svg(markup string, args ...ui.Arg) *ui.Node {
	n := element(dom.Svg, args)
	dom.SetMarkup(n, markup)
	return n
}

// Option is an option element of a select.
func Option(args ...ui.Arg) *ui.Node { return element(dom.Option, args) }

// Optgroup is a select's group of options under label: the label stands
// in the list in bold and is never chosen, its options indented below
// it. Disabled disables them all.
func Optgroup(label string, args ...ui.Arg) *ui.Node {
	return element(dom.Optgroup, append([]ui.Arg{ui.Attr("label", label)}, args...))
}

// Input is an input, of Type "text" unless set.
func Input(args ...ui.Arg) *ui.Node { return element(dom.Input, args) }
