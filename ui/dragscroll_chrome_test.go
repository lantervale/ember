//go:build chrome

package ui_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	ember "github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// scrolledSheet is the look of the boxes a drag scrolls: 300 points by 200, but where a case
// says otherwise.
const scrolledSheet = `body { margin: 0; font: 16px/20px Arial; white-space: pre; }
#k {
  display: block;
  margin: 100px 0 0 100px;
  padding: 0;
  border: none;
  width: 300px;
  height: 200px;
  overflow: scroll;
  resize: none;
  font: 16px/20px Arial;
}`

// wideLines are n lines far wider than their box.
func wideLines(n int) string {
	lines := make([]string, 0, n)
	for i := range n {
		lines = append(lines, fmt.Sprintf("line %d %s", i, strings.Repeat("wide ", 60)))
	}

	return strings.Join(lines, "\n")
}

// TestADragScrollsAsChromes drags a selection near and past the edges of what scrolls it,
// and compares how far each frame scrolls it. Chrome's frames are its own, so its pace is
// the middle one of a few, and the pointer stays where the drag took it.
func TestADragScrollsAsChromes(t *testing.T) {
	box := func(style string) *ui.Node {
		return html.Div(
			ui.ID("k"),
			css.Style(style),
			ui.Text(wideLines(200)),
		)
	}
	area := func(style string) *ui.Node {
		return html.Textarea(
			ui.ID("k"),
			css.Style("white-space: pre; "+style),
			ui.Text(wideLines(200)),
		)
	}
	line := func(style string) *ui.Node {
		return html.Input(
			ui.ID("k"),
			css.Style("overflow: hidden; height: 24px; "+style),
			ui.Value(strings.ReplaceAll(wideLines(20), "\n", " ")),
		)
	}
	from := geom.V2(200, 190)
	inLine := geom.V2(200, 112)

	cases := []struct {
		name string
		of   *ui.Node
		from geom.Vec2
		to   []geom.Vec2
	}{
		{"a box", box(""), from, []geom.Vec2{
			geom.V2(210, 310), geom.V2(210, 285), geom.V2(210, 266), geom.V2(210, 265),
			geom.V2(210, 120), geom.V2(210, 119), geom.V2(210, 60),
			geom.V2(410, 190), geom.V2(500, 190), geom.V2(60, 190), geom.V2(440, 340),
		}},
		{"a box with padding and a border", box("padding: 30px; border: 10px solid"), from, []geom.Vec2{
			geom.V2(210, 370), geom.V2(210, 115), geom.V2(470, 190),
		}},
		{"a box shorter than its two belts", box("height: 45px"), geom.V2(200, 115), []geom.Vec2{
			geom.V2(210, 116), geom.V2(210, 160), geom.V2(210, 70),
		}},
		{"a box that hides what overflows", box("overflow: hidden"), from, []geom.Vec2{
			geom.V2(210, 340), geom.V2(440, 190),
		}},
		{"a text area", area(""), from, []geom.Vec2{
			geom.V2(210, 310), geom.V2(210, 270), geom.V2(210, 80), geom.V2(420, 190), geom.V2(80, 190),
		}},
		{"a field", line(""), inLine, []geom.Vec2{
			geom.V2(390, 112), geom.V2(440, 112), geom.V2(110, 112), geom.V2(60, 112), geom.V2(210, 200),
		}},
		{"a field with padding", line("padding: 4px 15px; border: 2px solid"), inLine, []geom.Vec2{
			geom.V2(400, 112), geom.V2(440, 112), geom.V2(125, 112),
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := draggedIn(t, c.of)
			for _, to := range c.to {
				t.Run(fmt.Sprintf("to %v", to), func(t *testing.T) {
					ours, chromes := d.paces(c.from, to)

					assert.InDelta(t, chromes.X, ours.X, 0.51, "sideways")
					assert.InDelta(t, chromes.Y, ours.Y, 0.51, "up and down")
				})
			}
		})
	}
}

// drags drags the pointer in Chrome and in ui over the same scroller.
type drags struct {
	t     *testing.T
	doc   *ui.Document
	field *ui.Node
	frame func(n int)
	in    *input.State
	page  *uichrome.Session
}

func draggedIn(t *testing.T, field *ui.Node) *drags {
	t.Helper()

	size := geom.V2(640, 480)
	doc := usual.Document(
		ui.BrowserSheets(),
		ui.SystemFonts(),
		css.CSS(scrolledSheet),
	)
	doc.Body().Append(field)
	landed(t, doc, size)
	server, _ := uichrome.Serve(t, doc, nil, 0)

	win := platform.NewWindow(platform.Size(640, 480))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(3)

	return &drags{
		t:     t,
		doc:   doc,
		field: field,
		frame: w.RunFrames,
		in:    win.Input(),
		page:  uichrome.Open(t, server.URL, size, 1),
	}
}

// paces are how far a frame scrolls ui's box and Chrome's, for a drag from a place to
// another.
func (d *drags) paces(from, to geom.Vec2) (geom.Vec2, geom.Vec2) {
	d.t.Helper()

	return d.ours(from, to), d.chromes(from, to)
}

func (d *drags) ours(from, to geom.Vec2) geom.Vec2 {
	const frames = 4

	d.doc.ClearSelection()
	d.doc.Blur()
	d.doc.SetScroll(d.field, geom.V2(700, 900))
	d.in.SetMouse(from)
	d.frame(60)
	d.in.SetMouseButton(input.MouseLeft, true)
	d.frame(1)
	d.in.SetMouse(from.Add(geom.V2(5, 0)))
	d.frame(1)
	d.in.SetMouse(to)
	d.frame(1)

	start := d.doc.Scroll(d.field)
	d.frame(frames)
	moved := d.doc.Scroll(d.field).Sub(start)
	d.in.SetMouseButton(input.MouseLeft, false)
	d.frame(2)

	return moved.Scale(1.0 / frames)
}

func (d *drags) chromes(from, to geom.Vec2) geom.Vec2 {
	d.page.Eval(`new Promise(done => setTimeout(() => {
		const k = document.getElementById("k");
		getSelection().removeAllRanges();
		if (k.setSelectionRange) k.setSelectionRange(0, 0);
		k.blur();
		k.scrollTo(700, 900);
		done(1);
	}, 700))`, nil)
	twoFrames(d.page)
	d.page.Press(from.X, from.Y, 0)
	twoFrames(d.page)
	d.page.Move(from.X+5, from.Y, 0, true)
	twoFrames(d.page)
	d.page.Move(to.X, to.Y, 0, true)

	var places [][]float32
	d.page.Eval(`new Promise(done => {
		const k = document.getElementById("k");
		const places = [];
		(function next() {
			places.push([k.scrollLeft, k.scrollTop]);
			places.length < 8 ? requestAnimationFrame(next) : done(places);
		})();
	})`, &places)
	d.page.Release(to.X, to.Y, 0)
	twoFrames(d.page)

	var across, down []float32
	for i := 2; i < len(places); i++ {
		across = append(across, places[i][0]-places[i-1][0])
		down = append(down, places[i][1]-places[i-1][1])
	}
	slices.Sort(across)
	slices.Sort(down)

	return geom.V2(across[len(across)/2], down[len(down)/2])
}

// TestADragPastTheSideSelectsAsChromes drags past the side of a field scrolled to near its
// end, and compares what is selected once it stands there.
func TestADragPastTheSideSelectsAsChromes(t *testing.T) {
	lines := wideLines(30)
	fields := map[string]struct {
		of       *ui.Node
		from, to geom.Vec2
	}{
		"a text area": {
			html.Textarea(ui.ID("k"), css.Style("white-space: pre"), ui.Text(lines)),
			geom.V2(200, 190),
			geom.V2(450, 190),
		},
		"a field": {
			html.Input(ui.ID("k"), css.Style("overflow: hidden; height: 24px"), ui.Value(strings.Repeat("wide ", 60))),
			geom.V2(200, 112),
			geom.V2(450, 112),
		},
	}
	for name, c := range fields {
		t.Run(name, func(t *testing.T) {
			d := draggedIn(t, c.of)

			d.doc.SetScroll(d.field, geom.V2(9999, 9999))
			d.in.SetMouse(c.from)
			d.frame(2)
			d.in.SetMouseButton(input.MouseLeft, true)
			d.frame(1)
			d.in.SetMouse(c.to)
			d.frame(60)
			from, to := d.doc.SelectionRange(d.field)

			d.page.Eval(`document.getElementById("k").scrollTo(9999, 9999), 1`, nil)
			twoFrames(d.page)
			d.page.Press(c.from.X, c.from.Y, 0)
			twoFrames(d.page)
			d.page.Move(c.to.X, c.to.Y, 0, true)
			for range 10 {
				twoFrames(d.page)
			}
			var chromes []int
			d.page.Eval(`[document.getElementById("k").selectionStart, document.getElementById("k").selectionEnd]`, &chromes)
			d.page.Release(c.to.X, c.to.Y, 0)

			assert.Equal(t, chromes, []int{from, to})
		})
	}
}

// TestAPlaceBeyondAFieldsLinesIsChromes presses, then drags, above, on and below the lines of
// fields taller than their text.
func TestAPlaceBeyondAFieldsLinesIsChromes(t *testing.T) {
	cases := map[string]struct {
		of   *ui.Node
		from geom.Vec2
		x    float32
		ys   []float32
	}{
		"a text area": {
			html.Textarea(
				ui.ID("k"),
				css.Style("padding: 20px 0"),
				ui.Text("one two three\nfour five six\nseven eight nine"),
			),
			geom.V2(160, 150),
			140,
			[]float32{125, 110, 175, 190, 260},
		},
		"a field": {
			html.Input(
				ui.ID("k"),
				css.Style("overflow: hidden; height: 60px; padding: 10px 0"),
				ui.Value("one two three four five"),
			),
			geom.V2(180, 140),
			140,
			[]float32{140, 125, 105, 155, 175},
		},
		"a centred field": {
			html.Input(
				ui.ID("k"),
				css.Style("overflow: hidden; height: 60px; text-align: center"),
				ui.Value("one two three"),
			),
			geom.V2(250, 130),
			225,
			[]float32{130, 105, 155},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			d := draggedIn(t, c.of)
			for _, y := range c.ys {
				t.Run(fmt.Sprintf("at %v", y), func(t *testing.T) {
					to := geom.V2(c.x, y)

					ours, chromes := d.selections(to, to)
					assert.Equal(t, chromes, ours, "a press")

					ours, chromes = d.selections(c.from, to)
					assert.Equal(t, chromes, ours, "a drag")
				})
			}
		})
	}
}

// selections are what a drag from a place to another selects in the field, in ui and in
// Chrome.
func (d *drags) selections(from, to geom.Vec2) ([]int, []int) {
	d.t.Helper()

	d.doc.Blur()
	d.in.SetMouse(from)
	d.frame(60)
	d.in.SetMouseButton(input.MouseLeft, true)
	d.frame(1)
	d.in.SetMouse(to)
	d.frame(2)
	start, end := d.doc.SelectionRange(d.field)
	d.in.SetMouseButton(input.MouseLeft, false)
	d.frame(1)

	d.page.Eval(`new Promise(done => setTimeout(() => {
		const k = document.getElementById("k");
		k.setSelectionRange(0, 0);
		k.blur();
		done(1);
	}, 700))`, nil)
	d.page.Press(from.X, from.Y, 0)
	twoFrames(d.page)
	d.page.Move(to.X, to.Y, 0, true)
	twoFrames(d.page)
	var chromes []int
	d.page.Eval(`[document.getElementById("k").selectionStart, document.getElementById("k").selectionEnd]`, &chromes)
	d.page.Release(to.X, to.Y, 0)
	twoFrames(d.page)

	return []int{start, end}, chromes
}

// TestACaretOnABlankLineIsWhereChromesIs presses on each line of a text area that starts with
// blank ones, and compares where the caret goes and where it is drawn.
func TestACaretOnABlankLineIsWhereChromesIs(t *testing.T) {
	const line = 20

	for name, text := range map[string]string{
		"blank lines alone":      "\n\n\n",
		"blank lines, then text": "\n\nab\n\ncd",
	} {
		t.Run(name, func(t *testing.T) {
			d := draggedIn(t, html.Textarea(
				ui.ID("k"),
				css.Style("caret-color: #ff0000; color: transparent; outline: none"),
				ui.Text(text),
			))
			// a page's textarea drops the line break it starts with
			d.page.Eval(fmt.Sprintf(`document.getElementById("k").value = %q, 1`, text), nil)

			for i := range strings.Count(text, "\n") + 1 {
				at := geom.V2(105, float32(100+i*line+line/2))
				ours, chromes := d.selections(at, at)
				assert.Equal(t, chromes, ours, "a press on line %d", i)

				d.page.Eval(fmt.Sprintf(`document.getElementById("k").setSelectionRange(%d, %d), 1`, ours[0], ours[0]), nil)
				top, bottom := inkedRows(t, d.page.Shot(), caretInk)
				caret := ui.FieldCaretRect(d.doc, d.field)
				assert.InDelta(t, top, caret.Y, 1, "the caret on line %d", i)
				assert.InDelta(t, bottom, caret.Y+caret.H, 1, "the caret on line %d", i)
			}
		})
	}
}
