package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// getComputedStyle's display of a ::marker is not the list item's and no rule sets
// it: inline for a marker inside, inline-block for one outside, as Chrome's. A
// ::first-line is inline whatever its rule declares, display and float not
// applying to it.
func TestTheDisplayOfAMarkerAndAFirstLineIsInline(t *testing.T) {
	d := usual.Document(css.CSS(`
.inside { list-style-position: inside }
.color::marker { color: blue }
.string { list-style-type: "string" }
.content::marker { content: "content" }
#t1::first-line { float: left; display: flex; font-size: 30px }
#t2::first-line { float: left; font-size: 30px }
#t3::first-line { display: flex; font-size: 30px }
#t4::first-line { font-size: 30px }
`))
	items := map[string]*ui.Node{}
	for _, position := range []string{"inside", "outside"} {
		list := html.Ol(ui.Class(position))
		for _, variant := range []string{"default", "color", "string", "content"} {
			item := html.Li(ui.Class(variant), ui.Text("item"))
			items[position+" "+variant] = item
			list.Append(item)
		}
		d.Body().Append(list)
	}
	lines := map[string]*ui.Node{}
	for _, id := range []string{"t1", "t2", "t3", "t4"} {
		lines[id] = html.Div(ui.ID(id), ui.Text("First line of the text."))
		d.Body().Append(lines[id])
	}
	d.Layout(geom.V2(400, 300))

	for key, item := range items {
		want := "inline-block"
		if key[:6] == "inside" {
			want = "inline"
		}
		got, _ := css.ComputedPseudoValue(d, item, "marker", "display")
		assert.Equal(t, want, got, "::marker of %s", key)
	}
	for id, line := range lines {
		got, _ := css.ComputedPseudoValue(d, line, "first-line", "display")
		assert.Equal(t, "inline", got, "::first-line of %s", id)
	}
}
