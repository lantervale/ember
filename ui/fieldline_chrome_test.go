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
			top, bottom := inkedRows(t, page.Shot(), selectedInk)

			doc.Focus(field)
			doc.SetSelectionRange(field, 0, 4)
			doc.Layout(size)
			selected := ui.FieldSelectionRects(doc, field)
			require.Len(t, selected, 1)

			box := doc.BorderBox(field)
			start := max(selected[0].Y, box.Y)
			end := min(selected[0].Y+selected[0].H, box.Y+box.H)

			assert.InDelta(t, height, box.H, 0.5, "the field's height")
			assert.InDelta(t, top, start, 1, "where the selection starts")
			assert.InDelta(t, bottom, end, 1, "where it ends")
		})
	}
}

// TestACaretIsAsTallAsTheLettersAsChromes puts the caret, red, in fields and text areas
// whose text is clear, and finds its rows in Chrome's picture.
func TestACaretIsAsTallAsTheLettersAsChromes(t *testing.T) {
	type field struct {
		name, style string
		caret       int
		of          func(...ui.Arg) *ui.Node
		text        ui.Arg
	}
	line := func(name, style string) field {
		return field{name, style, 2, html.Input, ui.Value("xoxo nerve")}
	}
	lines := func(name, style string, caret int) field {
		return field{name, style, caret, html.Textarea, ui.Text("xoxo\nnerve")}
	}
	cases := []field{
		line("a normal line", "font: 20px/normal Arial"),
		line("a tall line", "font: 20px/40px Arial"),
		line("a tall line in a taller field", "font: 20px/40px Arial; height: 80px"),
		line("a tall line in a shorter field", "font: 20px/40px Arial; height: 30px"),
		line("a serif", "font: 16px/24px Times"),
		line("a monospace", "font: 13px/20px Courier"),
		line("large letters", "font: 30px/40px Helvetica; border: 1px solid #888; padding: 4px"),
		lines("the first line of a text area", "font: 20px/40px Arial; height: 80px", 2),
		lines("its second line", "font: 20px/40px Arial; height: 80px", 7),
		lines("the second of close lines", "font: 20px/18px Arial; height: 80px", 7),
		{"an empty field", "font: 20px/40px Arial", 0, html.Input, ui.Value("")},
		{"an empty tall field", "font: 20px/40px Arial; height: 80px", 0, html.Input, ui.Value("")},
		{"a field with a placeholder", "font: 20px/40px Arial", 0, html.Input, ui.Placeholder("Name")},
		{"an empty text area", "font: 20px/40px Arial; height: 80px", 0, html.Textarea, ui.Text("")},
	}

	doc := usual.Document(
		ui.SystemFonts(),
		css.CSS(`body { margin: 0; padding: 0; }
input, textarea {
  display: block;
  width: 200px;
  margin: 0 0 10px 10px;
  padding: 0;
  border: none;
  outline: none;
  resize: none;
  color: transparent;
  caret-color: #ff0000;
}
::placeholder { color: transparent; }`),
	)
	fields := make([]*ui.Node, 0, len(cases))
	for i, c := range cases {
		n := c.of(
			ui.ID(fmt.Sprintf("field%d", i)),
			c.text,
			css.Style(c.style),
		)
		doc.Body().Append(n)
		fields = append(fields, n)
	}

	size := geom.V2(400, 1100)
	landed(t, doc, size)
	server, _ := uichrome.Serve(t, doc, nil, 0)
	page := uichrome.Open(t, server.URL, size, 1)

	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var focused bool
			page.Eval(fmt.Sprintf(`(field => {
				field.focus();
				field.setSelectionRange(%d, %d);
				return document.activeElement === field;
			})(document.getElementById("field%d"))`, c.caret, c.caret, i), &focused)
			require.True(t, focused)
			top, bottom := inkedRows(t, page.Shot(), caretInk)

			doc.Focus(fields[i])
			doc.SetSelectionRange(fields[i], c.caret, c.caret)
			doc.Layout(size)
			caret := ui.FieldCaretRect(doc, fields[i])

			assert.InDelta(t, top, caret.Y, 1, "where the caret starts")
			assert.InDelta(t, bottom, caret.Y+caret.H, 1, "where it ends")
		})
	}
}

// inkedRows is the first row of img with ink, and the one after its last.
func inkedRows(t *testing.T, img image.Image, ink func(r, g, b uint32) bool) (int, int) {
	t.Helper()

	first, after := -1, -1
	for y := range img.Bounds().Dy() {
		if len(spans(img, y, ink)) == 0 {
			continue
		}
		if first < 0 {
			first = y
		}
		after = y + 1
	}
	require.GreaterOrEqual(t, first, 0, "Chrome draws it")

	return first, after
}
