package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
)

const lineLook = "display: block; width: 200px; overflow: hidden; cursor: text"

func nameTag(args ...ui.Arg) *ui.Node {
	all := []ui.Arg{ui.EditLine(), css.Style(lineLook)}

	return ui.Element("name-tag", append(all, args...)...)
}

func TestAnEditLineHoldsItsStartingTextAndTakesTyping(t *testing.T) {
	tag := nameTag(ui.Value("Ember"))
	s := stageOf(tag)
	assert.Equal(t, "Ember", s.doc.Value(tag))

	s.click(tag)
	toLineEnd(s.win.Input(), s.key)
	s.typed(" II")

	assert.Equal(t, "Ember II", s.doc.Value(tag))
}

func TestAnEditLineTellsEachEditAndTheLeavingAfterOne(t *testing.T) {
	var edited, changed counter
	tag := nameTag(ui.OnInput(edited.call), ui.OnChange(changed.call))
	other := html.Input(ui.Type("text"))
	s := stageOf(tag, other)

	s.click(tag)
	s.typed("a")
	s.typed("b")
	assert.Equal(t, 2, edited.n, "each edit sends Edited")
	assert.Zero(t, changed.n)

	s.click(other)
	assert.Equal(t, 1, changed.n, "leaving after an edit sends Changed")
}

func TestEnterInAnEditLineSubmitsItsForm(t *testing.T) {
	var submitted counter
	tag := nameTag(ui.Value("Ember"))
	form := html.Form(ui.OnSubmit(submitted.call), tag)
	s := stageOf(form)

	s.click(tag)
	s.key(input.KeyEnter)

	assert.Equal(t, 1, submitted.n)
}

func TestAnEditLineTakesItsPlaceInTheTabOrder(t *testing.T) {
	tag := nameTag()
	first := html.Input(ui.Type("text"))
	s := stageOf(first, tag)
	s.click(first)

	s.key(input.KeyTab)

	assert.True(t, s.doc.Focused(tag))
}

func TestAPlaceholderShowsWhileAnEditLineIsEmpty(t *testing.T) {
	tag := nameTag(ui.Placeholder("Name your lantern"))
	s := stageOf(tag)
	assert.True(t, s.matches(selector.Any().PlaceholderShown(), tag))

	s.click(tag)
	s.typed("a")

	assert.False(t, s.matches(selector.Any().PlaceholderShown(), tag))
}

func TestATypeSearchHasEscapeEmptyIt(t *testing.T) {
	tag := nameTag(ui.Type("search"), ui.Value("Ember"))
	s := stageOf(tag)
	s.click(tag)

	s.key(input.KeyEscape)

	assert.Empty(t, s.doc.Value(tag))
}

func TestMaxlengthHoldsAnEditLineToThatManyCharacters(t *testing.T) {
	tag := nameTag(ui.Attr("maxlength", "3"))
	s := stageOf(tag)
	s.click(tag)

	s.typed("abcdef")

	assert.Equal(t, "abc", s.doc.Value(tag))
}

func TestReadonlyKeepsAnEditLineAsItIs(t *testing.T) {
	tag := nameTag(ui.Value("Ember"), ui.Attr("readonly", ""))
	s := stageOf(tag)
	s.click(tag)

	s.typed("x")

	assert.Equal(t, "Ember", s.doc.Value(tag))
	assert.True(t, s.matches(selector.Any().ReadOnly(), tag))
}

func TestARequiredEditLineHoldsItsFormWhileEmpty(t *testing.T) {
	var submitted counter
	tag := nameTag(ui.Attr("required", ""))
	send := html.Button(ui.Text("Send"))
	form := html.Form(ui.OnSubmit(submitted.call), tag, send)
	s := stageOf(form)
	assert.True(t, s.matches(selector.Any().Invalid(), tag))

	s.click(send)
	assert.Zero(t, submitted.n)

	s.click(tag)
	s.typed("a")
	s.click(send)
	assert.Equal(t, 1, submitted.n)
}

func TestADisabledEditLineTakesNoEditAndNoFocus(t *testing.T) {
	tag := nameTag(ui.Value("Ember"), ui.Disabled())
	s := stageOf(tag)

	s.click(tag)
	s.typed("x")

	assert.Equal(t, "Ember", s.doc.Value(tag))
	assert.False(t, s.doc.Focused(tag))
}

func TestSetValueSetsAnEditLineWithoutEvents(t *testing.T) {
	var edited, changed counter
	tag := nameTag(ui.OnInput(edited.call), ui.OnChange(changed.call))
	s := stageOf(tag)

	s.doc.SetValue(tag, "Ember")

	assert.Equal(t, "Ember", s.doc.Value(tag))
	assert.Zero(t, edited.n)
	assert.Zero(t, changed.n)
}

func TestAnEditLineShowsItsValueNeverItsChildren(t *testing.T) {
	tag := nameTag(ui.Value("Ember"), html.Span(ui.Text("icon")))
	s := stageOf(tag)

	assert.Equal(t, "Ember", s.doc.Value(tag))
}

func TestAnEditLineLeftInlineIsTwentyCharactersWideOrItsSize(t *testing.T) {
	plain := ui.Element("name-tag", ui.EditLine())
	sized := ui.Element("name-tag", ui.EditLine(), ui.Attr("size", "40"))
	s := stageOf(plain, sized)

	assert.Greater(t, s.doc.BorderBox(sized).W, s.doc.BorderBox(plain).W)
	assert.Greater(t, s.doc.BorderBox(plain).W, float32(0))
}

func TestAnEditLineIsEnabledAndReadWrite(t *testing.T) {
	tag := nameTag()
	s := stageOf(tag)

	assert.True(t, s.matches(selector.Any().Enabled(), tag))
	assert.True(t, s.matches(selector.Any().ReadWrite(), tag))
}

func TestANumberTakesTheCharactersOfANumberOnly(t *testing.T) {
	price := nameTag(ui.Type("number"), ui.Value("15"))
	s := stageOf(price)
	s.click(price)
	toLineEnd(s.win.Input(), s.key)

	s.typed("ab7")

	assert.Equal(t, "157", s.doc.Value(price))
}

func TestANumberIsSteppedByUpAndDownAndTenTimesWithShift(t *testing.T) {
	price := nameTag(ui.Type("number"), ui.Value("15"), ui.Attr("step", "5"), ui.Attr("max", "100"))
	s := stageOf(price)
	s.click(price)

	s.key(input.KeyUp)
	assert.Equal(t, "20", s.doc.Value(price))

	s.key(input.KeyDown)
	s.key(input.KeyDown)
	assert.Equal(t, "10", s.doc.Value(price))
}

func TestANumberIsKeptInItsBoundsAndOnItsStepByEnter(t *testing.T) {
	price := nameTag(ui.Type("number"), ui.Value("15"), ui.Attr("min", "0"), ui.Attr("max", "100"), ui.Attr("step", "5"))
	s := stageOf(price)
	s.click(price)
	toLineEnd(s.win.Input(), s.key)
	s.typed("0")

	s.key(input.KeyEnter)

	assert.Equal(t, "100", s.doc.Value(price))
}
