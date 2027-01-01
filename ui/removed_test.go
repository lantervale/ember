package ui_test

import (
	"runtime"
	"testing"
	"weak"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// TestAnElementTakenOffAPageIsHeldByNothing removes a bar whose button reaches beyond it, as a program's
// does, and has the page laid out for something else after.
func TestAnElementTakenOffAPageIsHeldByNothing(t *testing.T) {
	for name, sheet := range map[string]string{
		"in the flow":              `#bar { display: block }`,
		"placed, its button too":   `body { position: relative } #bar, #bar button { position: absolute; top: 5px }`,
		"a button placed from far": `body { position: relative } #bar button { position: absolute; top: 5px }`,
		"flex":                     `#bar { display: flex } #bar button { position: relative }`,
		"faded":                    `#bar { opacity: 0.5; border-radius: 9px; overflow: hidden }`,
		"sticky":                   `#bar { position: sticky; top: 0 }`,
	} {
		t.Run(name, func(t *testing.T) {
			other := html.P(ui.Text("a page"))
			l := liveDoc(t, other)
			css.AddSheet(l.doc, sheet)
			held := func() weak.Pointer[[]byte] {
				reached := make([]byte, 1<<10)
				bar := html.Div(ui.ID("bar"), html.Button(
					ui.Text("Close"),
					ui.OnClick(func() { reached[0]++ }),
				))
				l.doc.Body().Append(bar)
				l.frames(3)
				l.clickAt(bar.Children()[0])
				l.clicks = nil // the test's own record of them
				bar.Remove()

				return weak.Make(&reached)
			}()
			l.frames(2)

			other.SetText("another")
			l.frames(2)
			runtime.GC()
			runtime.GC()

			assert.True(t, held.Value() == nil, "what the button reaches is held")
			runtime.KeepAlive(l)
		})
	}
}
