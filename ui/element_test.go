package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// An element of a tag ui has none for, as a page's unknown or custom
// element, is matched by a type selector of its name and is inline by
// default, as HTML's HTMLUnknownElement and custom elements are.
func TestAnElementOfATagUIHasNotIsMatchedByItsNameAndInline(t *testing.T) {
	final := ui.Element("FINAL", ui.ID("final"), ui.Text("fin"))
	card := ui.Element("x-card", ui.ID("card"), ui.Text("card"))
	div := html.Div(ui.ID("div"))
	d := usual.Document(ui.BrowserSheets(), css.CSS(`final, x-card { color: rgb(1, 2, 3) }
div { color: rgb(4, 5, 6) }
main:has(span + final) .subject { color: rgb(7, 8, 9) }`))
	subject := html.Span(ui.ID("subject"), ui.Class("subject"))
	d.Body().Append(html.Main(subject, html.Span(), final), card, div)
	d.Layout(geom.V2(800, 600))

	finalColour, _ := css.ComputedValue(d, final, "color")
	cardColour, _ := css.ComputedValue(d, card, "color")
	divColour, _ := css.ComputedValue(d, div, "color")
	subjectColour, _ := css.ComputedValue(d, subject, "color")
	display, _ := css.ComputedValue(d, final, "display")

	assert.Equal(t, "#010203", finalColour, "a type selector of its name, case-insensitively")
	assert.Equal(t, "#010203", cardColour, "a custom element's name too")
	assert.Equal(t, "#040506", divColour, "a div is no final")
	assert.Equal(t, "#070809", subjectColour, ":has() finds it")
	assert.Equal(t, "inline", display, "inline by default")
	assert.Equal(t, "final", final.TagName())
	assert.Equal(t, "div", div.TagName())
}
