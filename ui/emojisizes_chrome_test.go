//go:build chrome

package ui_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/fonts"
)

// TestEmojiInSmallTextTakeTheRoomChromeGivesThem measures the machine's emoji from 5 to 48 pixels, their lines and
// the letters beside them, at one and two device pixels a point.
func TestEmojiInSmallTextTakeTheRoomChromeGivesThem(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the font of emoji is the Mac's")
	}
	d := usual.Document(ui.SystemFonts(), css.CSS(`
		body {
			margin: 0;
		}

		div {
			white-space: nowrap;
		}

		span {
			display: inline-block;
		}
	`))
	for _, family := range []string{"Arial", "Apple Color Emoji"} {
		for _, size := range []float32{
			5, 8, 9, 10, 11, 12, 13, 13.333, 14, 15, 15.5, 16, 16.5, 17, 18, 19, 20, 21, 22, 23, 23.5, 24, 25, 28, 32, 48,
		} {
			line := html.Div(css.Style(fmt.Sprintf("font: %gpx %q", size, family)))
			for _, text := range []string{"😀", "❤\ufe0f", "👨\u200d👩\u200d👧", "👍🏽", "a😀b"} {
				line.Append(html.Span(ui.Text(text)))
			}
			d.Body().Append(line)
		}
	}
	fonts.Of(d).Await()
	size := geom.V2(600, 1800)
	landed(t, d, size)

	for _, scale := range []float32{1, 2} {
		t.Run(fmt.Sprintf("%gx", scale), func(t *testing.T) {
			r := uichrome.MatchScaled(t, d, size, scale)

			assert.Empty(t, d.Warnings())
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
