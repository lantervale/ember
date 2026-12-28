package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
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
			assert.InDelta(t, 50, box.Box().W, 0.01)

			box.RemoveAttr(name)
			doc.Layout(geom.V2(200, 100))

			said, has := box.Attr(name)
			assert.Empty(t, said)
			assert.False(t, has)
			assert.Greater(t, box.Box().W, float32(100), "as wide as the page again")
			assert.InDelta(t, box.Box().W, after.Box().W, 0.01, "the element after it is styled again too")
		})
	}
}
