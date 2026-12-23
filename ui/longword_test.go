package ui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
)

// wrapWord lays out and draws a word of n characters in a box 400 points
// wide, and returns the box's height.
func wrapWord(n int, css string) float32 {
	doc := ui.NewDocument(ui.CSS("p { width: 400px; margin: 0; font: 13px/20px monospace; " + css + " }"))
	p := ui.P(ui.Text(strings.Repeat("abcdefghij", n/10)))
	doc.Body().Append(p)
	win := platform.NewWindow(platform.Size(800, 600))
	win.Add(doc)
	ember.New().AddEntities(win).RunFrames(1)
	r, _ := doc.BoxOf(p)

	return r.H
}

//nolint:gochecknoglobals // a table of cases
var wordBreaks = map[string]string{
	"break-all": "white-space: pre-wrap; word-break: break-all",
	"anywhere":  "white-space: pre-wrap; overflow-wrap: anywhere",
	"line":      "line-break: anywhere",
}

// A word of 4,000 characters took 3 seconds to wrap, shaped whole for
// each of them (ember#808), and one of 16,000 over a minute.
func TestALongWordWrapsWithoutShapingItForEachCharacter(t *testing.T) {
	for name, css := range wordBreaks {
		t.Run(name, func(t *testing.T) {
			start := time.Now()
			height := wrapWord(16000, css)
			assert.Less(t, time.Since(start), 5*time.Second, "a loaded machine included")
			assert.Greater(t, height, float32(16000/60*20), "it wraps")
		})
	}
}

func BenchmarkWrapALongWord(b *testing.B) {
	for name, css := range wordBreaks {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				wrapWord(4000, css)
			}
		})
	}
}
