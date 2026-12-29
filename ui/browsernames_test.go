package ui_test

import (
	"fmt"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// nameCase is an element with a data- name ui knows, and what a person does with it.
type nameCase struct {
	name  string
	build func() (shown *ui.Node, use func(l *live))
}

func nameCases() []nameCase {
	byLight := func(action string) func() (*ui.Node, func(l *live)) {
		return func() (*ui.Node, func(l *live)) {
			w, _, lights := win()

			return w, func(l *live) { l.clickAt(lights[action]) }
		}
	}

	return []nameCase{
		{"data-window-bar", func() (*ui.Node, func(l *live)) {
			w, bar, _ := win()

			return w, func(l *live) {
				from := l.doc.BorderBox(bar).Center()
				l.drag(from, from.Add(geom.V2(60, 40)))
			}
		}},
		{"data-window-action, close", byLight("close")},
		{"data-window-action, minimise", byLight("minimise")},
		{"data-window-action, zoom", byLight("zoom")},
		{"data-resizable", func() (*ui.Node, func(l *live)) {
			w, _, _ := win(ui.Attr("data-resizable", ""))

			return w, func(l *live) {
				box := l.doc.BorderBox(w)
				corner := geom.V2(box.X+box.W-2, box.Y+box.H-2)
				l.drag(corner, corner.Add(geom.V2(50, 30)))
			}
		}},
		{"data-shortcodes", func() (*ui.Node, func(l *live)) {
			field := html.Input(ui.Type("text"), ui.Attr("data-shortcodes", ""))

			return field, func(l *live) {
				l.doc.Focus(field)
				l.frames(1)
				l.typed(":fire:")
			}
		}},
	}
}

// stateOf is what a behaviour would change of n: its attributes and those of what it
// holds, its place, its size and whether it is open.
func stateOf(l *live, n *ui.Node) string {
	return fmt.Sprintln(writtenOf(n), l.doc.BorderBox(n), l.doc.Open(n))
}

func TestADataNameGivesABehaviourButInABrowsersPage(t *testing.T) {
	sheet := css.Stylesheet(fstest.MapFS{"w.css": {Data: []byte(windowSheet)}}, "w.css")
	shownIn := func(t *testing.T, n *ui.Node, opts ...ui.DocumentOption) *live {
		t.Helper()
		l := liveDocWith(t, append(opts, sheet, ui.Emoji(emojiSet(t))), n)
		if n.TagName() == "dialog" {
			l.doc.Show(n)
		}
		l.frames(2)

		return l
	}

	for _, c := range nameCases() {
		t.Run(c.name, func(t *testing.T) {
			shown, use := c.build()
			screen := shownIn(t, shown)
			before := stateOf(screen, shown)
			use(screen)
			worked := before != stateOf(screen, shown) || screen.doc.Value(shown) == "🔥"
			assert.True(t, worked, "ui works a screen's")

			shown, use = c.build()
			page := shownIn(t, shown, ui.BrowserSheets())
			before = stateOf(page, shown)
			use(page)
			assert.Equal(t, before, stateOf(page, shown), "a page's is left to its scripts")
			if shown.TagName() == "input" {
				assert.Equal(t, ":fire:", page.doc.Value(shown))
			}
		})
	}
}
