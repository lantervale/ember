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
// applying to it. A ::first-letter is block where its rule floats it, inline
// otherwise, display not applying to it either.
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
#l1::first-letter { float: left; display: flex; font-size: 30px }
#l2::first-letter { float: left; font-size: 30px }
#l3::first-letter { display: flex; font-size: 30px }
#l4::first-letter { color: red }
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
	letters := map[string]*ui.Node{}
	for _, id := range []string{"l1", "l2", "l3", "l4"} {
		letters[id] = html.Div(ui.ID(id), ui.Text("First letter of the text."))
		d.Body().Append(letters[id])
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
	for id, want := range map[string]string{"l1": "block", "l2": "block", "l3": "inline", "l4": "inline"} {
		got, _ := css.ComputedPseudoValue(d, letters[id], "first-letter", "display")
		assert.Equal(t, want, got, "::first-letter of %s", id)
	}
}
