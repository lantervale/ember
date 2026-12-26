//go:build chrome

package css_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAppRegionComputesAsChromes: drag and no-drag are inherited, and none
// set on a box computes no-drag, so a box in a drag region set to none
// leaves it as one set to no-drag does.
func TestAppRegionComputesAsChromes(t *testing.T) {
	d := usual.Document(css.CSS(`#bar { app-region: drag } #back { app-region: no-drag } #none { app-region: none }
#again { app-region: drag } #plain-none { app-region: none }`))
	d.Body().Append(
		html.Div(ui.ID("bar"), html.Span(ui.ID("inner")),
			html.Div(ui.ID("back"), html.I(ui.ID("deep")), html.Div(ui.ID("again"), html.B(ui.ID("dragged")))),
			html.Div(ui.ID("none"), html.I(ui.ID("under-none")))),
		html.Div(ui.ID("plain")), html.Div(ui.ID("plain-none")))
	matchChromeProps(t, d, map[string]func(*computed.Computed) string{
		"app-region": func(s *computed.Computed) string {
			return [...]string{"none", "drag", "no-drag"}[s.AppRegion]
		},
	}, 0)
}
