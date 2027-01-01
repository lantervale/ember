package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

const growing = `
	@keyframes grow {
		from {
			width: 20px;
			filter: blur(2px);
		}

		to {
			width: 100px;
			filter: blur(4px);
		}
	}

	div {
		width: 7px;
	}
`

// What an animation of no time shows that repeats without end is the end of its first round, as Chrome 158's.
func TestAnAnimationOfNoTimeThatRepeatsShowsTheEndOfItsFirstRound(t *testing.T) {
	t.Parallel()

	for animation, width := range map[string]string{
		"grow 0s linear infinite both":                   "100px",
		"grow 0s linear infinite alternate both":         "100px",
		"grow 0s linear infinite reverse both":           "20px",
		"grow 0s linear infinite alternate-reverse both": "20px",
		"grow 0s linear infinite forwards":               "100px",
		"grow 0s linear infinite backwards":              "7px",
		"grow 0s linear infinite":                        "7px",
		"grow 0s linear 100s infinite both":              "20px",
		"grow 0s linear -1s infinite both":               "100px",
	} {
		doc := usual.Document(css.CSS(growing))
		box := html.Div(css.Style("animation: " + animation))
		doc.Body().Append(box)

		shown, _ := css.ComputedValue(doc, box, "width")

		assert.Equal(t, width, shown, animation)
	}
}

// Times and counts that no number holds are drawn as any other, and the text after the box has a place.
func TestAnAnimationOfTimesThatNoNumberHoldsIsDrawn(t *testing.T) {
	for _, animation := range []string{
		"grow 0s linear infinite both",
		"grow calc(infinity * 1s) linear infinite both",
		"grow 1s linear calc(-infinity * 1s) infinite both",
		"grow calc(infinity * 1s) linear calc(-infinity * 1s) infinite both",
	} {
		doc := usual.Document(css.CSS(growing))
		after := html.P(ui.Text("after"))
		doc.Body().Append(html.Div(css.Style("animation: "+animation), ui.Text("words")), after)
		win := platform.NewWindow(platform.Size(320, 200))
		win.Add(doc)

		ember.New().AddEntities(win).RunFrames(3)

		assert.Positive(t, doc.BorderBox(after).Y, animation)
	}
}
