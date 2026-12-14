//go:build chrome

package ui_test

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/chrome"
)

// TestRubyElementsLookAsChromes lays ruby, rt and rp out in their
// default style: each rt over its base at half the font size, an rp
// hidden, and two pairs in one ruby, text round them. The width of an rb
// and of an rtc are ui's own (docs/05-ui/10-missing.md).
func TestRubyElementsLookAsChromes(t *testing.T) {
	d := ui.NewDocument(ui.CSS(`body { margin: 0; padding: 8px; font-size: 20px; } div { width: 400px; }`))
	d.Body().Append(
		ui.Div(ui.Text("a "), ui.Ruby(ui.Text("one"), ui.Rp(ui.Text("(")), ui.Rt(ui.Text("first")), ui.Rp(ui.Text(")")),
			ui.Text("two"), ui.Rp(ui.Text("(")), ui.Rt(ui.Text("2nd")), ui.Rp(ui.Text(")"))), ui.Text(" b")),
		ui.Div(ui.Ruby(ui.Text("base"), ui.Rt(ui.Text("annotation")))),
		ui.Div(ui.Ruby(ui.Text("under"), ui.Rt(ui.Text("over"))), ui.Text(" text")),
	)
	rep := chrome.MatchScaled(t, d, geom.V2(500, 300), 1)
	t.Logf("%d boxes, max delta %.3f pt", rep.Boxes, rep.MaxDelta)
}
