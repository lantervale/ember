package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/textedit"
	"github.com/lantervale/ember/ui"
)

// TestAPressBeyondAFieldsLinesGoesToTheEndsOfItsTextButOnWindows presses in the padding of
// fields, above and below their lines.
func TestAPressBeyondAFieldsLinesGoesToTheEndsOfItsTextButOnWindows(t *testing.T) {
	const look = "display: block; box-sizing: content-box; border: none; padding: 30px 0; " +
		"width: 300px; height: 40px; font: 16px/20px sans-serif"
	const text = "one two three four"

	fields := map[string]func() *ui.Node{
		"an input":    func() *ui.Node { return html.Input(css.Style(look), ui.Value(text)) },
		"a text area": func() *ui.Node { return html.Textarea(css.Style(look), ui.Text(text)) },
	}
	platforms := map[string]struct {
		on           textedit.Platform
		above, below int
	}{
		"macOS":   {textedit.Mac, 0, len(text)},
		"Linux":   {textedit.Others, 0, len(text)},
		"Windows": {textedit.Windows, -1, -1},
	}
	for name, field := range fields {
		for system, want := range platforms {
			t.Run(fmt.Sprintf("%s on %s", name, system), func(t *testing.T) {
				ui.SetPlatform(t, want.on)
				n := field()
				l := selectableDoc(t, "", n)
				press := func(y float32) int {
					l.frames(60)
					l.down(geom.V2(l.doc.BorderBox(n).X+40, l.doc.BorderBox(n).Y+y))
					l.up()
					caret, _ := l.doc.SelectionRange(n)

					return caret
				}

				inside := press(45)
				assert.Positive(t, inside)
				assert.Less(t, inside, len(text))
				if want.above < 0 {
					want.above, want.below = inside, inside
				}

				assert.Equal(t, want.above, press(5), "above the line")
				assert.Equal(t, want.below, press(95), "below it")
			})
		}
	}
}

// TestAPressInACentredFieldFindsTheCharacterUnderIt presses near both ends of a short text
// in the middle of a wide field.
func TestAPressInACentredFieldFindsTheCharacterUnderIt(t *testing.T) {
	const look = "display: block; border: none; padding: 0; width: 400px; height: 20px; " +
		"text-align: center; font: 16px/20px sans-serif"
	n := html.Input(
		css.Style(look),
		ui.Value("mmmm"),
	)
	l := selectableDoc(t, "", n)
	press := func(x float32) int {
		l.frames(60)
		l.down(geom.V2(l.doc.BorderBox(n).X+x, l.doc.BorderBox(n).Y+10))
		l.up()
		caret, _ := l.doc.SelectionRange(n)

		return caret
	}

	assert.Equal(t, 0, press(20))
	assert.Equal(t, 2, press(200))
	assert.Equal(t, 4, press(380))
}
