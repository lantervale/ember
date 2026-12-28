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

const anchorSheet = `
	#cb { position: relative; width: 100px; height: 100px; }
	#anchor { position: absolute; left: 10px; top: 10px; width: 20px; height: 20px; anchor-name: --a; }
	#box { position: absolute; position-anchor: --a; }
	@position-try --beside {
		left: anchor(right);
		top: 50%;
		width: anchor-size(width);
		height: 40px;
		margin-top: 3px;
	}
`

func TestAnAnchorIsInPixelsBeforeLayoutResolvesTheRest(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		sheet string
		want  map[string]string
	}{
		"its functions": {
			sheet: `#box {
				left: anchor(right);
				top: calc(anchor(bottom) + 5px);
				width: anchor-size(--unknown width, 25px);
				height: calc(anchor-size(height) * 2);
				margin-left: 10%;
			}`,
			want: map[string]string{
				"left":        "30px",
				"top":         "35px",
				"width":       "25px",
				"height":      "40px",
				"margin-left": "10%",
				"right":       "auto",
			},
		},
		"a fallback taken": {
			sheet: `#box { left: 9999px; position-try-fallbacks: --beside }`,
			want: map[string]string{
				"left":       "30px",
				"top":        "50%",
				"width":      "20px",
				"height":     "40px",
				"margin-top": "3px",
				"right":      "auto",
			},
		},
		"a fallback not needed": {
			sheet: `#box { left: 5px; width: 10px; height: 10px; position-try-fallbacks: --beside }`,
			want: map[string]string{
				"left": "5px",
				"top":  "auto",
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			box := html.Div(ui.ID("box"))
			doc := usual.Document(css.CSS(anchorSheet + c.sheet))
			doc.Body().Append(html.Div(ui.ID("cb"), html.Div(ui.ID("anchor")), box))
			doc.Layout(geom.V2(800, 600))

			for property, want := range c.want {
				got, _ := css.ComputedValueBeforeLayout(doc, box, property)
				assert.Equal(t, want, got, property)
			}
		})
	}
}
