package layout_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAFlexRowInANarrowRoomIsAsWideAsItsItemsAsk puts rows in a room of 20 points. The widths are
// Chrome's.
func TestAFlexRowInANarrowRoomIsAsWideAsItsItemsAsk(t *testing.T) {
	icon := func() *ui.Node { return html.Svg(`<svg viewBox="0 0 10 10"><path d="M0 0H9V9H0z"/></svg>`) }
	box := func() *ui.Node { return html.Div(html.Div(ui.Class("held"))) }
	for _, c := range []struct {
		row, item string
		held      func() *ui.Node
		want      float64
	}{
		{"", "width: 100%", icon, 20},
		{"", "max-width: 100%", icon, 20},
		{"", "width: 100%; min-width: 30px", icon, 30},
		{"", "width: 90px", icon, 90},
		{"flex-wrap: wrap", "width: 100%", icon, 20},
		{"", "width: 60px; overflow: hidden", box, 60},
		{"", "width: 60px; min-width: 0", box, 60},
		{"", "min-width: 0", box, 40},
		{"flex-wrap: wrap", "width: 60px", box, 60},
		{"", "flex: 1 0 60px", box, 60},
	} {
		d := usual.Document(css.CSS(`
			.room { width: 20px; }
			.held { width: 40px; height: 9px; }
		`))
		item := c.held()
		css.SetStyle(item, c.item)
		row := html.Span(css.Style("display: inline-flex; "+c.row), item)
		d.Body().Append(html.Div(ui.Class("room"), row))

		d.Layout(geom.V2(400, 300))

		assert.InDelta(t, c.want, d.BorderBox(row).W, 0.01, "%s | %s", c.row, c.item)
	}
}

// TestTheItemsOfAFloatingRowHaveTheirSharesOfIt floats a row in a room of 20 points and in one of
// 160: a share that an item asks for is of the width the row takes, as in Chrome.
func TestTheItemsOfAFloatingRowHaveTheirSharesOfIt(t *testing.T) {
	for _, c := range []struct {
		room, item string
		want       float64
	}{
		{"20px", "width: 100%", 20},
		{"20px", "max-width: 100%", 20},
		{"20px", "width: 50%", 10},
		{"160px", "width: 100%", 160},
		{"160px", "width: 50%", 80},
		{"160px", "max-width: 25%", 40},
	} {
		d := usual.Document()
		icon := html.Svg(`<svg viewBox="0 0 10 10"><path d="M0 0H9V9H0z"/></svg>`)
		css.SetStyle(icon, c.item)
		row := html.Div(css.Style("display: flex; float: left"), icon)
		d.Body().Append(html.Div(css.Style("width: "+c.room), row))

		d.Layout(geom.V2(400, 300))

		assert.InDelta(t, c.want, d.BorderBox(icon).W, 0.01, "%s | %s", c.room, c.item)
	}
}
