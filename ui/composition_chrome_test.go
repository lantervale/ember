//go:build chrome

package ui_test

import (
	"image"
	"strconv"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// composedText has no letter under the baseline, where the underline is looked for.
const composedText = "xoxo nerve"

// composer shows one focused field in ember and in Chrome, and composes in both.
type composer struct {
	doc    *ui.Document
	field  *ui.Node
	window *platform.Window
	world  *world.World
	chrome *uichrome.Session
}

func newComposer(t *testing.T, field *ui.Node, from, to int) *composer {
	t.Helper()
	size := geom.V2(400, 200)
	sheet := css.CSS(`body { margin: 0; padding: 10px; }
input, textarea {
  font: 20px/40px Arial, sans-serif;
  color: #ff0000;
  caret-color: #0000ff;
  width: 300px;
  height: 80px;
  outline: none;
  border: none;
  padding: 0;
  resize: none;
}
::selection { background-color: #00ff00; }`)
	doc := usual.Document(ui.SystemFonts(), sheet)
	doc.Body().Append(field)
	server, _ := uichrome.Serve(t, doc, nil, 0)

	window := platform.NewWindow(platform.Size(int(size.X), int(size.Y)))
	window.Add(doc)
	w := ember.New().AddEntities(window)
	w.RunFrames(3)
	doc.Focus(field)
	w.RunFrames(1)
	doc.SetSelectionRange(field, from, to)

	chrome := uichrome.Open(t, server.URL, size, 1)
	chrome.Eval(`window.field = document.querySelector("input, textarea"); field.focus(); 1`, nil)
	chrome.Eval(selecting(from, to), nil)

	return &composer{
		doc:    doc,
		field:  field,
		window: window,
		world:  w,
		chrome: chrome,
	}
}

func selecting(from, to int) string {
	return "field.setSelectionRange(" + strconv.Itoa(from) + ", " + strconv.Itoa(to) + "); 1"
}

func (c *composer) compose(text string, from, to int) {
	c.window.Input().SetComposition(input.Composition{
		Text: text,
		From: from,
		To:   to,
	})
	c.world.RunFrames(1)
	c.chrome.Compose(text, from, to)
}

// bars are the rectangles of ink ember draws, letters left out.
func (c *composer) bars(ink color.Color) []geom.Rect {
	var bars []geom.Rect
	vertices := draw.FrontFor(c.world, c.window).Flat().Vertices
	for i := 0; i+3 < len(vertices); i++ {
		quad := vertices[i : i+4]
		least, most := quad[0].Pos, quad[0].Pos
		plain := true
		for _, v := range quad {
			plain = plain && v.Color == ink && v.UV == quad[0].UV
			least = geom.V2(min(least.X, v.Pos.X), min(least.Y, v.Pos.Y))
			most = geom.V2(max(most.X, v.Pos.X), max(most.Y, v.Pos.Y))
		}
		if !plain || most.X <= least.X || most.Y <= least.Y {
			continue
		}
		bars = append(bars, geom.Rect{
			X: least.X,
			Y: least.Y,
			W: most.X - least.X,
			H: most.Y - least.Y,
		})
		i += 3
	}

	return bars
}

// underlines are the rows of img with a stretch of red longer than any letter's.
func underlines(img image.Image) map[int][2]int {
	red := func(r, g, b uint32) bool { return r > 200 && g < 60 && b < 60 }
	rows := map[int][2]int{}
	for y := range img.Bounds().Dy() {
		for _, stretch := range spans(img, y, red) {
			if stretch[1]-stretch[0] > 20 {
				rows[y] = stretch
			}
		}
	}

	return rows
}

func TestACompositionIsUnderlinedAsChromes(t *testing.T) {
	cases := []struct {
		name  string
		field *ui.Node
	}{
		{"an input", html.Input(ui.Value("ab"))},
		{"a textarea", html.Textarea(ui.Text("ab"))},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			c := newComposer(t, test.field, 1, 1)

			c.compose(composedText, 10, 10)

			bars := c.bars(color.Hex("#ff0000"))
			rows := underlines(c.chrome.Shot())
			require.Len(t, bars, 1)
			require.Len(t, rows, 1, "Chrome's line is a point thick")
			for y, stretch := range rows {
				assert.InDelta(t, float32(y), bars[0].Y, 1, "it lies where Chrome's does")
				assert.InDelta(t, float32(stretch[0]), bars[0].X, 1)
				assert.InDelta(t, float32(stretch[1]), bars[0].X+bars[0].W, 1)
				assert.InDelta(t, 1, bars[0].H, 0.01)
			}
		})
	}
}

func TestThePartBeingConvertedIsSelectedAsChromes(t *testing.T) {
	c := newComposer(t, html.Input(ui.Value("ab")), 1, 1)

	c.compose(composedText, 5, 10)

	shot := c.chrome.Shot()
	bars := c.bars(color.Hex("#00ff00"))
	require.Len(t, bars, 1)
	above := int(bars[0].Center().Y) - 6 // over the letters, which have none tall
	want := spans(shot, above, selectedInk)
	require.Len(t, want, 1)
	assert.InDelta(t, float32(want[0][0]), bars[0].X, 1)
	assert.InDelta(t, float32(want[0][1]), bars[0].X+bars[0].W, 1)
	blue := func(r, g, b uint32) bool { return b > 200 && r < 60 && g < 60 }
	assert.Empty(t, spans(shot, above, blue), "Chrome shows no caret beside it")
	assert.Empty(t, c.bars(color.Hex("#0000ff")))
}

// TestACompositionEndsAsChromes ends one in each way ember's fields know, and compares the
// value and the caret left.
func TestACompositionEndsAsChromes(t *testing.T) {
	cases := []struct {
		name     string
		from, to int
		end      func(c *composer)
	}{
		{"the focus leaves", 1, 1, func(c *composer) {
			c.doc.Blur()
			c.chrome.Eval("field.blur(); 1", nil)
		}},
		{"a press in the field", 1, 1, func(c *composer) {
			at := geom.V2(12, c.doc.BorderBox(c.field).Center().Y)
			in := c.window.Input()
			in.SetMouse(at)
			c.world.RunFrames(1)
			in.SetMouseButton(input.MouseLeft, true)
			c.world.RunFrames(1)
			in.SetMouseButton(input.MouseLeft, false)
			c.chrome.Click(at.X, at.Y, 0)
		}},
		{"given up over a selection", 0, 2, func(c *composer) { c.compose("", 0, 0) }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			c := newComposer(t, html.Input(ui.Value("abc")), test.from, test.to)
			c.compose(composedText, 10, 10)

			test.end(c)
			c.world.RunFrames(2)

			var left struct {
				Value string
				Caret int
			}
			c.chrome.Eval("({Value: field.value, Caret: field.selectionEnd})", &left)
			_, caret := c.doc.SelectionRange(c.field)
			assert.Equal(t, left.Value, c.doc.Value(c.field))
			assert.Equal(t, left.Caret, caret)
		})
	}
}
