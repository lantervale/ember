package ui

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

func TestAnElementWithoutItsStyleClassOrIDIsStyledWithoutIt(t *testing.T) {
	t.Parallel()
	for name, value := range map[string]string{
		"style": "width: 50px",
		"class": "narrow",
		"id":    "narrow",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			box, after := Div(), Div()
			box.SetAttr(name, value)
			doc := usualDocument(
				sheetText(".narrow, #narrow { width: 50px } .narrow + div, #narrow + div { width: 30px }"),
			)
			doc.Body().Append(box, after)
			doc.Layout(geom.V2(200, 100))
			assert.InDelta(t, 50, doc.BorderBox(box).W, 0.01)

			box.RemoveAttr(name)
			doc.Layout(geom.V2(200, 100))

			said, has := box.Attr(name)
			assert.Empty(t, said)
			assert.False(t, has)
			assert.Greater(t, doc.BorderBox(box).W, float32(100), "as wide as the page again")
			assert.InDelta(t, doc.BorderBox(box).W, doc.BorderBox(after).W, 0.01, "the element after it is styled again too")
		})
	}
}

func TestAnEmptyAttributeTakenAwayLeavesNoRuleOn(t *testing.T) {
	t.Parallel()
	const sheet = "div[%s] { height: 30px } div[%[1]s] + p { height: 50px } p { margin: 0 }"
	size := geom.V2(200, 100)
	for _, name := range []string{"id", "class", "title"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			box, after := Div(), element(dom.P)
			doc := usualDocument(sheetText(fmt.Sprintf(sheet, name)))
			doc.Body().Append(box, after)
			box.SetAttr(name, "")
			doc.Layout(size)
			assert.InDelta(t, 30, doc.BorderBox(box).H, 0.01, "an empty one is there")
			assert.InDelta(t, 50, doc.BorderBox(after).H, 0.01)

			box.RemoveAttr(name)
			doc.Layout(size)

			assert.Zero(t, doc.BorderBox(box).H)
			assert.Zero(t, doc.BorderBox(after).H)
		})
	}

	box := Div()
	doc := usualDocument(sheetText("div[style] { height: 30px }"))
	doc.Body().Append(box)
	box.SetAttr("style", "")
	doc.Layout(size)
	assert.InDelta(t, 30, doc.BorderBox(box).H, 0.01)

	box.RemoveAttr("style")
	doc.Layout(size)
	assert.Zero(t, doc.BorderBox(box).H)
}
