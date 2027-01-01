package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// A block of vertical text in a horizontal parent is as tall as its height keyword asks for,
// its longest line or its longest word, whatever room the parent or the window gives.
func TestABlockOfVerticalTextIsAsTallAsItsKeyword(t *testing.T) {
	t.Parallel()

	parents := []string{
		"display: block",
		"display: flex; align-items: start",
		"display: grid; align-items: start",
	}
	for height, tall := range map[string]float32{"max-content": 130, "min-content": 70} {
		for _, parent := range parents {
			doc := usual.Document(css.CSS(`
			section { height: 100px; ` + parent + `; }
			p { margin: 0; writing-mode: vertical-rl; font-size: 0; height: ` + height + `; }
			b { display: inline-block; width: 10px; height: 60px; }
			b + b { height: 70px; }
		`))
			text := html.P(html.B(), html.B())
			doc.Body().Append(html.Section(text))
			doc.Layout(geom.V2(400, 400))

			assert.InDelta(t, tall, doc.BorderBox(text).H, 0.01, "%s in %s", height, parent)
		}
	}
}
