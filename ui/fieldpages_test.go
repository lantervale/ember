package ui_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/textedit"
	"github.com/lantervale/ember/ui"
)

// TestHomeEndAndThePageKeysInAField presses them in a field of one line and in an area that
// scrolls, on a page that scrolls. On macOS they scroll and leave the caret, but where a modifier
// has them move it, as in Chrome 158 there; elsewhere they move it (TestEachPlatformsKeysMeanTheirMoves).
func TestHomeEndAndThePageKeysInAField(t *testing.T) {
	ui.SetPlatform(t, textedit.Mac)
	lines := make([]string, 30)
	for i := range lines {
		lines[i] = fmt.Sprint("line ", i)
	}
	text := strings.Join(lines, "\n")

	for _, c := range []struct {
		in, held string
		key      input.Key
		from, to int
		// page and area are which way each scrolls.
		page, area string
	}{
		{"line", "", input.KeyHome, 7, 7, "up", "stays"},
		{"line", "", input.KeyEnd, 7, 7, "down", "stays"},
		{"line", "", input.KeyPageUp, 7, 7, "up", "stays"},
		{"line", "", input.KeyPageDown, 7, 7, "down", "stays"},
		{"line", "shift", input.KeyHome, 0, 7, "stays", "stays"},
		{"line", "shift", input.KeyEnd, 7, 23, "stays", "stays"},
		{"line", "shift", input.KeyPageUp, 7, 7, "stays", "stays"},
		{"line", "alt", input.KeyPageDown, 7, 7, "stays", "stays"},
		{"line", "alt", input.KeyHome, 7, 7, "stays", "stays"},
		{"area", "", input.KeyHome, 90, 90, "stays", "up"},
		{"area", "", input.KeyEnd, 90, 90, "stays", "down"},
		{"area", "", input.KeyPageUp, 90, 90, "stays", "up"},
		{"area", "", input.KeyPageDown, 90, 90, "stays", "down"},
		{"area", "shift", input.KeyHome, 0, 90, "stays", "up"},
		{"area", "shift", input.KeyEnd, 90, len(text), "stays", "down"},
	} {
		t.Run(strings.TrimSpace(c.held+" "+c.key.String()+" in the "+c.in), func(t *testing.T) {
			const look = "height: 80px; font: 16px/20px monospace"
			line := html.Input(ui.Value("one two three four five"))
			area := html.Textarea(ui.Text(text), css.Style(look))
			l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets(), ui.ScrollingViewport(), ui.InstantScrolls()},
				html.Div(css.Style("height: 400px")), line, area, html.Div(css.Style("height: 3000px")))
			field, at := line, 7
			if c.in == "area" {
				field, at = area, 90
			}
			l.doc.Focus(field)
			l.frames(1)
			l.doc.SetSelectionRange(field, at, at)
			l.frames(2)
			root := l.doc.Body().Parent()
			l.doc.SetScroll(root, geom.V2(0, 300))
			l.doc.SetScroll(area, geom.V2(0, 200))
			l.frames(1)

			if held, ok := map[string]input.Key{"shift": input.KeyLeftShift, "alt": input.KeyLeftAlt}[c.held]; ok {
				l.held(held, c.key)
			} else {
				l.key(c.key)
			}
			l.frames(2)

			from, to := l.doc.SelectionRange(field)
			assert.Equal(t, []int{c.from, c.to}, []int{from, to})
			assert.Equal(t, c.page, wayFrom(300, l.doc.Scroll(root).Y), "the page")
			assert.Equal(t, c.area, wayFrom(200, l.doc.Scroll(area).Y), "the area")
		})
	}
}

func wayFrom(was, now float32) string {
	switch {
	case now < was:
		return "up"
	case now > was:
		return "down"
	}

	return "stays"
}

// toLineStart and toLineEnd move a field's caret along its line by the platform's keys.
func (l *live) toLineStart() { l.along(input.KeyLeft, input.KeyHome) }
func (l *live) toLineEnd()   { l.along(input.KeyRight, input.KeyEnd) }

func (l *live) along(withCommand, alone input.Key) {
	if runtime.GOOS == "darwin" {
		l.held(input.KeyLeftSuper, withCommand)
		return
	}
	l.key(alone)
}
