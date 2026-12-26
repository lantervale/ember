//go:build chrome

package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestChromeCountsZeroAreaBoxesAsTheTableSays(t *testing.T) {
	for _, c := range zeroAreaCases() {
		box := html.Div(ui.ID("t"), css.Style(c.box), html.Div(css.Style(c.child)))
		d := usual.Document(ui.BrowserSheets(), ui.OverlayScrollbars(), css.CSS("body { margin: 0 } div { line-height: 0 }"))
		d.Body().Append(box)

		got, err := uichrome.Eval(d, geom.V2(800, 600),
			`const t = document.getElementById("t"); return [t.scrollWidth, t.scrollHeight].join()`)
		require.NoError(t, err)

		assert.Equal(t, fmt.Sprintf(`"%g,%g"`, c.scrollW, c.scrollH), string(got), c.box+" | "+c.child)
	}
}
