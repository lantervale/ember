//go:build chrome

package ui_test

import (
	"fmt"
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAFieldsLineIsAsTallAsChromes selects in one-line fields of several heights and
// line-heights, their text clear so that only the selection, green, shows, and finds in
// Chrome's picture the rows it covers: the field's line, cut at the field's box.
func TestAFieldsLineIsAsTallAsChromes(t *testing.T) {
	styles := []string{
		"font: 20px/normal Arial",
		"font: 20px/normal Arial; height: 60px",
		"font: 20px/40px Arial",
		"font: 20px/12px Arial",
		"font: 20px/1 Arial; padding: 3px",
		"font: 20px/20.5px Arial",
		"font: 20px/21px Arial",
		"font: 20px/40px Arial; height: 80px",
		"font: 20px/40px Arial; height: 41px",
		"font: 20px/40px Arial; height: 40px",
		"font: 20px/40px Arial; height: 30px",
		"font: 20px/60px Arial; height: 40px; border: 1px solid #888",
		"font: 20px/1.5 Arial; height: 36px",
		"font: 20px/22px Arial; height: 40px",
		"font: 20px/40px Arial; min-height: 80px",
		"font: 20px/40px Arial; height: 50px; padding: 10px; box-sizing: border-box",
		"font: 20px/40px Arial; height: 34px; padding: 10px; box-sizing: border-box",
		"font: 20px/40px Arial; height: 10%",
		"font: 20px/40px Arial; height: calc(20px + 10px)",
		"font: 20px/40px Arial; height: 60px; align-content: start",
	}
	doc := usual.Document(
		ui.SystemFonts(),
		css.CSS(`body { margin: 0; padding: 0; }
input {
  display: block;
  width: 200px;
  margin: 0 0 10px 10px;
  padding: 0;
  border: none;
  outline: none;
  color: transparent;
}
::selection { background-color: #00ff00; }`),
	)

	fields := make([]*ui.Node, 0, len(styles))
	for i, text := range styles {
		field := html.Input(
			ui.ID(fmt.Sprintf("field%d", i)),
			ui.Value("xoxo nerve"),
			css.Style(text),
		)
		doc.Body().Append(field)
		fields = append(fields, field)
	}

	size := geom.V2(400, 1300)
	landed(t, doc, size)
	server, _ := uichrome.Serve(t, doc, nil, 0)
	page := uichrome.Open(t, server.URL, size, 1)

	for i, field := range fields {
		t.Run(styles[i], func(t *testing.T) {
			var height float32
			page.Eval(fmt.Sprintf(`(field => {
				field.focus();
				field.setSelectionRange(0, 4);
				return field.getBoundingClientRect().height;
			})(document.getElementById("field%d"))`, i), &height)
			top, bottom := inkedRows(t, page.Shot())

			doc.Focus(field)
			doc.SetSelectionRange(field, 0, 4)
			doc.Layout(size)
			selected := ui.FieldSelectionRects(doc, field)
			require.Len(t, selected, 1)

			box := field.Box()
			start := max(selected[0].Y, box.Y)
			end := min(selected[0].Y+selected[0].H, box.Y+box.H)

			assert.InDelta(t, height, box.H, 0.5, "the field's height")
			assert.InDelta(t, top, start, 1, "where the selection starts")
			assert.InDelta(t, bottom, end, 1, "where it ends")
		})
	}
}

// inkedRows is the first row of img with the selection's green, and the one after its last.
func inkedRows(t *testing.T, img image.Image) (int, int) {
	t.Helper()

	first, after := -1, -1
	for y := range img.Bounds().Dy() {
		if len(spans(img, y, selectedInk)) == 0 {
			continue
		}
		if first < 0 {
			first = y
		}
		after = y + 1
	}
	require.GreaterOrEqual(t, first, 0, "Chrome's selection")

	return first, after
}
