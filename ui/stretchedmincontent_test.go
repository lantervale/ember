package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// A flex item's content-keyword min or max height in a column flexbox is
// measured at the width the item has before it is laid out: the width it
// stretches to in a single-line flexbox of a definite width (CSS Flexbox
// §9.8.3), else its own. A 300×150 picture of min-height: min-content
// stretched to 100px is 50px high, as Chrome lays out WPT's
// flex-minimum-height-flex-items-023.
func TestAColumnFlexItemsContentMinHeightIsMeasuredAtItsStretchedWidth(t *testing.T) {
	cases := []struct {
		name, flexbox, item string
		want                geom.Vec2
	}{
		{
			name:    "stretched",
			flexbox: "width: 100px; height: 0",
			item:    "min-height: min-content; height: 100px",
			want:    geom.V2(100, 50),
		},
		{
			name:    "of its own width",
			flexbox: "width: 100px; height: 0; align-items: start",
			item:    "min-height: min-content; height: 100px; width: 100px",
			want:    geom.V2(100, 50),
		},
		{
			name:    "not stretched",
			flexbox: "width: 100px; height: 0; align-items: start",
			item:    "min-height: min-content; height: 100px",
			want:    geom.V2(300, 150),
		},
		{
			name:    "a max height",
			flexbox: "width: 100px; height: 300px",
			item:    "max-height: min-content; height: 200px",
			want:    geom.V2(100, 50),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			picture := html.Img(
				ui.Attr("src", pictureOf(t, 300, 150)),
				css.Style(c.item),
			)
			flexbox := html.Div(
				css.Style("display: flex; flex-direction: column; "+c.flexbox),
				picture,
			)
			d := usual.Document(ui.BrowserSheets())
			d.Body().Append(flexbox)

			d.Layout(geom.V2(800, 600))

			box := d.BorderBox(picture)
			assert.Equal(t, c.want, geom.V2(box.W, box.H))
		})
	}
}
