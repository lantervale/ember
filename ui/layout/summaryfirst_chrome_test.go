//go:build chrome

package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestASummaryStandsFirstAsChrome holds a details whose summary is written after other
// content to Chrome's, which shows that summary above the rest.
func TestASummaryStandsFirstAsChrome(t *testing.T) {
	const sheet = `
body { font: 16px Go; line-height: 20px; }
p { margin: 6px 0; }
.framed::before { content: "before"; }
.framed::after { content: "after"; }
.counted { counter-reset: step; }
.counted summary { list-style: none; }
.counted > * { counter-increment: step 9; }
.counted > *::before { content: counter(step) " "; background: #ddd; }
.lettered::first-letter { font-size: 40px; line-height: 50px; }
`

	last := func() []ui.Arg {
		return []ui.Arg{
			ui.Text("Bring three buckets"),
			html.P(ui.Text("of water to the mill")),
			html.Summary(ui.Text("The old well")),
		}
	}
	two := func() []ui.Arg {
		return []ui.Arg{
			ui.Text("\n  "),
			html.P(ui.Text("one")),
			html.Summary(ui.Text("The first of two")),
			html.P(ui.Text("two")),
			html.Summary(css.Style("font-size: 24px; line-height: 30px"), ui.Text("The second")),
			html.P(ui.Text("three")),
		}
	}
	counted := func() []ui.Arg {
		return []ui.Arg{
			ui.Class("counted"),
			html.P(ui.Text("one")),
			html.Summary(ui.Text("two")),
			html.P(ui.Text("three")),
		}
	}
	page := func(content []ui.Arg, more ...ui.Arg) *ui.Document {
		d := usual.Document(css.CSS(sheet))
		d.Body().Append(
			html.Details(append(more, content...)...),
			html.P(ui.Text("after")),
		)

		return d
	}

	cases := map[string]*ui.Document{
		"open":             page(last(), ui.Open()),
		"two":              page(two(), ui.Open()),
		"before and after": page(last(), ui.Open(), ui.Class("framed")),
		"counted":          page(counted(), ui.Open()),
		"first letter":     page(last(), ui.Open(), ui.Class("lettered")),
		"contents":         page(last(), ui.Open(), css.Style("display: contents")),
		"inline":           page(last(), ui.Open(), css.Style("display: inline")),
	}

	matchAll(t, cases, geom.V2(400, 300))
}
