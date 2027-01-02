//go:build chrome

package ui_test

import (
	"slices"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAMeterAndAProgressStayWhatTheyAreWhateverTheirDisplay has both controls among words, as an
// item and in a narrow box, in each display: all of them for a meter with its own look, and for
// the others those docs/05-ui/10-missing.md does not list.
func TestAMeterAndAProgressStayWhatTheyAreWhateverTheirDisplay(t *testing.T) {
	controls := map[string]func(...ui.Arg) *ui.Node{"meter": html.Meter, "progress": html.Progress}
	const withoutLook = "; appearance: none"
	displays := []string{
		"inline", "block", "inline-block", "flow-root", "list-item", "flex", "inline-flex", "grid", "inline-grid",
		"table", "inline-table", "table-cell", "table-row", "table-caption", "contents",
	}
	looks := []string{
		"", withoutLook, "; width: min-content", "; width: max-content",
		"; width: 70px; height: 30px",
	}
	unlike := []string{"inline", "list-item", "table-cell", "table-row"}
	for name, control := range controls {
		for _, look := range looks {
			t.Run(name+look, func(t *testing.T) {
				d := usual.Document(css.CSS(`
					body { margin: 0; font: 20px/30px Go; }
					section { margin: 0 0 10px; }
					.row { display: flex; }
					.narrow { width: 40px; }
				`))
				for _, display := range displays {
					parted := name == "progress" || look == withoutLook
					if parted && slices.Contains(unlike, display) {
						continue
					}
					made := func() *ui.Node {
						return control(ui.Value("0.5"), css.Style("display: "+display+look), ui.Text("words gjy"))
					}
					d.Body().Append(
						html.Section(ui.Text("a "), made(), html.Span(ui.Text(" b"))),
						html.Section(ui.Class("row"), made(), html.Span(ui.Text("b"))),
						html.Section(ui.Class("narrow"), made()),
					)
				}

				uichrome.Match(t, d, geom.V2(600, 400))
			})
		}
	}
}
