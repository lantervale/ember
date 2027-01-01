//go:build chrome

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestATextareaLeavesRoomForItsBarsAsChromes(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the bars are those of a Mac")
	}

	size := geom.V2(500, 1200)

	t.Run("classic bars", func(t *testing.T) {
		uichrome.MatchClassicBars(t, textareasOf(), size)
	})
	t.Run("overlay bars", func(t *testing.T) {
		uichrome.Match(t, textareasOf(ui.OverlayScrollbars()), size)
	})
}

// textareasOf is a page of textareas as wide and as tall as their columns and rows, each asking something else
// of its bars.
func textareasOf(opts ...ui.DocumentOption) *ui.Document {
	sheet := css.CSS(`
		body { margin: 0; }
		textarea { display: block; margin: 0; padding: 0; border: 0; font: 14px/18px Go; }
	`)
	doc := usual.Document(append(opts, sheet)...)

	for _, declared := range []string{
		"",
		"overflow: hidden",
		"overflow: scroll",
		"overflow-y: scroll; overflow-x: hidden",
		"overflow-x: scroll; overflow-y: hidden",
		"scrollbar-width: thin",
		"scrollbar-width: thin; overflow: scroll",
		"scrollbar-width: none",
		"scrollbar-color: red blue",
		"scrollbar-color: red blue; overflow: scroll",
		"scrollbar-gutter: stable",
		"scrollbar-gutter: stable both-edges",
		"scrollbar-gutter: stable; overflow: hidden",
		"direction: rtl",
		"writing-mode: vertical-rl",
		"box-sizing: border-box; padding: 3px 10px; border: 2px solid",
	} {
		doc.Body().Append(html.Textarea(css.Style(declared)))
	}

	return doc
}
