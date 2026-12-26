//go:build chrome

package ui_test

import (
	"runtime"
	"slices"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func opt(text string, args ...ui.Arg) *ui.Node {
	return html.Option(append([]ui.Arg{ui.Text(text)}, args...)...)
}

func multiple() ui.Arg { return ui.Attr("multiple", "") }

func listBoxes() []*ui.Node {
	return []*ui.Node{
		html.Select(multiple(), opt("Sword"), opt("Bow", ui.Selected()), opt("Wand")),
		html.Select(ui.Attr("size", "3"), opt("One"), opt("Two"), opt("Three"), opt("Four"), opt("Five")),
		html.Select(multiple(), opt("Fists"),
			html.Optgroup("Blades", opt("Sword"), opt("Dagger", ui.Disabled())),
			html.Optgroup("Cursed", ui.Disabled(), opt("Skull"))),
		html.Select(multiple(), css.Style("font-size: 20px"), opt("Aa")),
		html.Select(ui.Attr("size", "2"), opt("x")),
		html.Select(ui.Attr("size", "3"), css.Style("font-size: 20px; line-height: 40px"), opt("A"), html.Optgroup("x")),
		html.Select(multiple(), css.Style("font-weight: 700"), opt("Sword"),
			html.Optgroup("G", opt("Bow", ui.Selected()), opt("Staff", ui.Selected(), ui.Disabled()))),
		html.Select(ui.Attr("size", "2"), css.Style("height: 60px; width: 90px"), opt("Tall")),
		html.Div(html.Select(ui.Attr("size", "1"), css.Style("height: 24px"), opt("Dropdown")),
			html.Select(ui.Attr("size", "0"), css.Style("height: 24px"), opt("Dropdown"))),
	}
}

// TestAListBoxIsLaidOutAsChromes: an inline-block of size rows (4 with
// multiple alone), each as tall as its tallest option or group label, a
// group's label a bold row before its options, indented 20px; as wide as
// its widest row, bottom on the text's.
func TestAListBoxIsLaidOutAsChromes(t *testing.T) {
	d := usual.Document(ui.BrowserSheets())
	boxes := listBoxes()
	if runtime.GOOS == "windows" {
		// Chrome on Windows sets the bold listbox's group label in a
		// taller line, 20 points to ui's and macOS's 17, raising the
		// box 12 (docs/05-ui/10-missing.md).
		boxes = slices.Delete(boxes, 6, 7)
	}
	d.Body().Append(boxes...)
	r := uichrome.Match(t, d, geom.V2(640, 240))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// TestAGameListBoxIsLaidOutAsChromes is the same in a game's sheet.
func TestAGameListBoxIsLaidOutAsChromes(t *testing.T) {
	d := usual.Document()
	d.Body().Append(listBoxes()...)
	r := uichrome.Match(t, d, geom.V2(640, 240))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
