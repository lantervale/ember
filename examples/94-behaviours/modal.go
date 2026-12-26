package main

import (
	"log"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// quitting is a question asked over the page: one element that opens as a
// modal dialog does, and the element that asks for it.
func quitting(doc *ui.Document) *ui.Node {
	question := ui.Element(
		"quit-panel",
		ui.ID("question"),
		ui.Class("panel"),
		ui.Modal(),
		html.Span(ui.Text("Put the lantern out?")),
		answer("stay", "Stay"),
		answer("quit", "Quit"),
	)

	ask := func() {
		doc.ShowModal(question)
	}
	quit := ui.Element(
		"quit-link",
		ui.ID("quit"),
		ui.Class("link"),
		ui.Press(),
		ui.OnClick(ask),
		ui.Text("Quit"),
	)

	say := func(e ui.Event) {
		log.Printf("the question closed: %q", e.Value)
	}
	ui.OnClose(say).Apply(question)

	return html.Div(quit, question)
}

// answer closes the question it is in with value.
func answer(value, text string) *ui.Node {
	return ui.Element(
		"quit-answer",
		ui.ID("answer-"+value),
		ui.Class("answer"),
		ui.Press(),
		ui.Attr("formmethod", "dialog"),
		ui.Value(value),
		ui.Text(text),
	)
}
