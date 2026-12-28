//go:build chrome

package layout_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const inlineFieldSheet = `body { font: 16px Go; line-height: 20px }
input, textarea, select { display: inline; font: 16px Go }
.sized { width: 80px; height: 30px; margin: 5px 7px; padding: 4px }`

func inlined(nodes ...*ui.Node) *ui.Document {
	d := usual.Document(css.CSS(inlineFieldSheet))
	d.Body().Append(nodes...)

	return d
}

// TestATextFieldSetInlineStandsWholeAsChrome holds a text field or a select a page
// sets to display: inline to Chrome's, which lays it out as an inline-block: its own width and
// height, its margins and padding taking room on the line.
func TestATextFieldSetInlineStandsWholeAsChrome(t *testing.T) {
	cases := map[string]*ui.Document{
		"of a width, a height and margins": inlined(
			html.P(
				ui.Text("before "),
				html.Input(ui.Class("sized"), ui.Value("Ember")),
				ui.Text(" after"),
			),
		),
		"inside a span": inlined(
			html.P(
				html.Span(
					ui.Text("before "),
					html.Input(ui.Class("sized")),
				),
				ui.Text(" after"),
			),
		),
		"a textarea": inlined(
			html.P(
				ui.Text("before "),
				html.Textarea(ui.Class("sized"), ui.Text("Ember")),
				ui.Text(" after"),
			),
		),
		"a select": inlined(
			html.P(
				ui.Text("before "),
				html.Select(ui.Class("sized"), html.Option(ui.Text("Ember"))),
				ui.Text(" after"),
			),
		),
		"wrapping": inlined(
			html.P(
				css.Style("width: 150px"),
				ui.Text("a few words before "),
				html.Input(ui.Class("sized")),
				ui.Text(" and after it"),
			),
		),
	}

	matchAll(t, cases, geom.V2(400, 200))
}

func TestATextFieldSetInlineKeepsItsOwnWidthAsChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("controls' default sizes are Chrome on macOS's")
	}

	cases := map[string]*ui.Document{
		"in a line of text": inlined(
			html.P(
				ui.Text("before "),
				html.Input(ui.Value("Ember")),
				ui.Text(" after"),
			),
		),
		"empty": inlined(
			html.P(
				ui.Text("before "),
				html.Input(),
				ui.Text(" after"),
			),
		),
	}

	matchAll(t, cases, geom.V2(400, 200))
}
