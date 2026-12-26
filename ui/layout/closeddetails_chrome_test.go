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

// TestAClosedDetailsHidesItsBareTextAsChrome holds a details with text straight inside it
// to Chrome's, which shows that text only while it is open.
func TestAClosedDetailsHidesItsBareTextAsChrome(t *testing.T) {
	const sheet = "body { font: 16px Go; line-height: 20px } summary { display: block }"

	details := func(args ...ui.Arg) *ui.Document {
		inside := []ui.Arg{
			html.Summary(ui.Text("The old well")),
			ui.Text("Bring three buckets of water"),
		}
		after := html.P(ui.Text("after"))

		d := usual.Document(css.CSS(sheet))
		d.Body().Append(
			html.Details(append(args, inside...)...),
			after,
		)

		return d
	}

	cases := map[string]*ui.Document{
		"closed": details(),
		"open":   details(ui.Open()),
	}

	matchAll(t, cases, geom.V2(400, 200))
}
