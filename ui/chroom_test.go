package ui_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func heightOfDigits(ch, digits int) float32 {
	sheet := fmt.Sprintf("div { font-family: monospace; font-size: 10px; line-height: 1; width: %dch }", ch)
	box := html.Div(ui.Text("0 " + strings.Repeat("0", digits-2)))
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(2000, 600))

	rect, _ := d.BoxOf(box)

	return rect.H
}

func TestALineOfSoManyChHoldsSoManyDigits(t *testing.T) {
	for ch := 3; ch < 100; ch++ {
		assert.InDelta(t, 10, heightOfDigits(ch, ch), 0.01, "%dch", ch)
		assert.InDelta(t, 20, heightOfDigits(ch, ch+1), 0.01, "%dch, one digit more", ch)
	}
}
