package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// A drop cap's own margin moves it down or up from the lines it stands beside, and so may add
// a line there or take one away.
func TestADropCapsOwnMarginMovesIt(t *testing.T) {
	t.Parallel()

	for margin, lines := range map[string]int{
		"0":     3,
		"5px":   4,
		"10%":   4,
		"-5px":  3,
		"-30px": 2,
		"auto":  3,
	} {
		assert.Equal(t, lines, linesBesideCap("margin-top: "+margin), margin)
	}
}

// linesBesideCap is how many lines of a narrow paragraph stand beside its drop cap of three
// lines, which has the declarations style.
func linesBesideCap(style string) int {
	doc := usual.Document(css.CSS(`
		p { width: 130px; margin: 0; font: 16px/20px Go; }
		p::first-letter { initial-letter: 3; ` + style + ` }
	`))
	letters := "Xa b c d e f g h i j k l m n o p q r s t u v w x y z a b c d e f g h i j k l m n o p"
	text := html.P(ui.Text(letters))
	doc.Body().Append(text)
	doc.Layout(geom.V2(400, 400))

	beside := 0
	line := float32(-1)
	for i := 1; i < len(letters); i += 2 {
		rect := doc.TextRects(text.Children()[0], i, i+1)[0]
		if rect.Y != line && rect.X > 30 {
			beside++
		}
		line = rect.Y
	}

	return beside
}
