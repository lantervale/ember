package ui

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/control"
)

// The elements of html that the tests of package ui build: html imports ui,
// so they cannot take them from there.

func A(args ...Arg) *Node             { return element(dom.A, args...) }
func B(args ...Arg) *Node             { return element(dom.B, args...) }
func Br(args ...Arg) *Node            { return element(dom.Br, args...) }
func Button(args ...Arg) *Node        { return element(dom.Button, args...) }
func Dialog(args ...Arg) *Node        { return element(dom.Dialog, args...) }
func Div(args ...Arg) *Node           { return element(dom.Div, args...) }
func Em(args ...Arg) *Node            { return element(dom.Em, args...) }
func Figcaption(args ...Arg) *Node    { return element(dom.Figcaption, args...) }
func Figure(args ...Arg) *Node        { return element(dom.Figure, args...) }
func H1(args ...Arg) *Node            { return element(dom.H1, args...) }
func H2(args ...Arg) *Node            { return element(dom.H2, args...) }
func Header(args ...Arg) *Node        { return element(dom.Header, args...) }
func I(args ...Arg) *Node             { return element(dom.I, args...) }
func Img(args ...Arg) *Node           { return element(dom.Img, args...) }
func Input(args ...Arg) *Node         { return element(dom.Input, args...) }
func Li(args ...Arg) *Node            { return element(dom.Li, args...) }
func optionElement(args ...Arg) *Node { return element(dom.Option, args...) }
func P(args ...Arg) *Node             { return element(dom.P, args...) }
func Picture(args ...Arg) *Node       { return element(dom.PictureElement, args...) }
func Progress(args ...Arg) *Node      { return element(dom.Progress, args...) }
func Section(args ...Arg) *Node       { return element(dom.Section, args...) }
func Select(args ...Arg) *Node        { return element(dom.Select, args...) }
func Source(args ...Arg) *Node        { return element(dom.Source, args...) }
func Span(args ...Arg) *Node          { return element(dom.Span, args...) }
func Table(args ...Arg) *Node         { return element(dom.Table, args...) }
func Tbody(args ...Arg) *Node         { return element(dom.Tbody, args...) }
func Td(args ...Arg) *Node            { return element(dom.Td, args...) }
func Textarea(args ...Arg) *Node      { return element(dom.Textarea, args...) }
func Tr(args ...Arg) *Node            { return element(dom.Tr, args...) }
func Ul(args ...Arg) *Node            { return element(dom.Ul, args...) }

func Optgroup(label string, args ...Arg) *Node {
	n := element(dom.Optgroup, args...)
	n.SetAttr("label", label)

	return n
}

func Canvas(draw func(c *twod.Canvas), args ...Arg) *Node {
	n := element(dom.Canvas, args...)
	dom.Data(n).SetCanvas(&control.Canvas{Draw: draw})

	return n
}

func Iframe(child *Document, args ...Arg) *Node {
	n := element(dom.Iframe, args...)
	dom.Data(n).SetFrame(child)

	return n
}
