package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// The padding in percent of vertical text is a share of its container's width, on all sides.
func TestPaddingInPercentOfVerticalText(t *testing.T) {
	t.Parallel()

	doc := usual.Document(css.CSS(`
		body { margin: 0; }
		section { width: 400px; height: 300px; }
		div { writing-mode: vertical-rl; width: 20px; height: 50px; padding: 10%; box-sizing: content-box; }
	`))
	text := html.Div()
	doc.Body().Append(html.Section(text))
	doc.Layout(geom.V2(600, 400))

	box := doc.BorderBox(text)
	assert.InDelta(t, 100, box.W, 0.01)
	assert.InDelta(t, 130, box.H, 0.01)
}
