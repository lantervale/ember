package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

const pageLook = "display: block; width: 200px; height: 90px; overflow: auto; overflow-wrap: break-word; cursor: text"

func logPage(args ...ui.Arg) *ui.Node {
	all := []ui.Arg{ui.EditText(), css.Style(pageLook)}

	return ui.Element("log-page", append(all, args...)...)
}

func TestAnEditTextHoldsItsTextAndEnterBreaksTheLine(t *testing.T) {
	page := logPage(ui.Value("Find the well."))
	s := stageOf(page)
	s.click(page)
	toLineEnd(s.win.Input(), s.key)

	s.key(input.KeyEnter)
	s.typed("Bring a rope.")

	assert.Equal(t, "Find the well.\nBring a rope.", s.doc.Value(page))
}

func TestAnEditTextWithNoValueStartsWithTheTextInsideTheElement(t *testing.T) {
	page := logPage(ui.Text("Find the well."))
	s := stageOf(page)

	assert.Equal(t, "Find the well.", s.doc.Value(page))
}

func TestTheSubmitShortcutSendsSubmittedAndSubmitsNoForm(t *testing.T) {
	var sent, submitted counter
	page := logPage(ui.Value("Find the well."), ui.OnSubmit(sent.call))
	form := html.Form(ui.OnSubmit(submitted.call), page)
	s := stageOf(form)
	s.click(page)

	in := s.win.Input()
	in.SetKey(input.KeyLeftSuper, true)
	in.SetKey(input.KeyLeftControl, true)
	s.frames(1)
	in.SetKey(input.KeyEnter, true)
	s.frames(1)
	in.SetKey(input.KeyEnter, false)
	in.SetKey(input.KeyLeftSuper, false)
	in.SetKey(input.KeyLeftControl, false)
	s.frames(2)

	assert.Equal(t, 1, sent.n, "the element's own submit")
	assert.Zero(t, submitted.n, "the form is not submitted")
}

func TestAnEditTextTellsEachEdit(t *testing.T) {
	var edited counter
	page := logPage(ui.OnInput(edited.call))
	s := stageOf(page)
	s.click(page)

	s.typed("ab")

	assert.Equal(t, 2, edited.n)
}

func TestAnEditTextTakesRowsAndColsWhereItsStyleGivesNone(t *testing.T) {
	small := ui.Element("a", ui.EditText())
	tall := ui.Element("b", ui.EditText(), ui.Attr("rows", "6"))
	wide := ui.Element("c", ui.EditText(), ui.Attr("cols", "60"))
	s := stageOf(small, tall, wide)

	assert.Greater(t, s.doc.BorderBox(tall).H, s.doc.BorderBox(small).H)
	assert.Greater(t, s.doc.BorderBox(wide).W, s.doc.BorderBox(small).W)
}

func TestAnEditTextsTextNeverMakesItTaller(t *testing.T) {
	page := logPage(ui.Value("one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten"))
	s := stageOf(page)

	assert.InDelta(t, 90, s.doc.BorderBox(page).H, 0.5)
}

func TestAnEditTextTakesMaxlengthReadonlyAndDisabledAsAnEditLineDoes(t *testing.T) {
	held := logPage(ui.Attr("maxlength", "4"))
	locked := logPage(ui.Value("keep"), ui.Attr("readonly", ""))
	off := logPage(ui.Value("keep"), ui.Disabled())
	s := stageOf(held, locked, off)

	s.click(held)
	s.typed("abcdefg")
	s.click(locked)
	s.typed("x")
	s.click(off)
	s.typed("x")

	assert.Equal(t, "abcd", s.doc.Value(held))
	assert.Equal(t, "keep", s.doc.Value(locked))
	assert.Equal(t, "keep", s.doc.Value(off))
}
