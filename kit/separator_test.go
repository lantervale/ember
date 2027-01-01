package kit_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
	"github.com/stretchr/testify/assert"
)

func TestSeparatorsTakeEmberUIsSlots(t *testing.T) {
	d := usual.Document(kit.Theme())
	menu := kit.Separator()
	divider := kit.Separator(kit.Divider())
	col := html.Div(css.Style("width: 100px"), kit.Label("Open"), menu, kit.Label("Save"), divider)
	vertical := kit.Separator(kit.Vertical())
	row := html.Div(css.Style("display: flex; height: 30px"), kit.Label("Cut"), vertical, kit.Label("Paste"))
	d.Body().Append(col, row)
	d.Layout(geom.V2(200, 200))
	assert.Empty(t, d.Warnings())
	open := d.BorderBox(col.Children()[0])
	assert.Equal(t, geom.Rect{X: 6, Y: open.Y + open.H + 4, W: 88, H: 1}, d.BorderBox(menu),
		"a 1-point line inset 6, in a 9-point slot")
	save := d.BorderBox(col.Children()[2])
	assert.Equal(t, d.BorderBox(menu).Y+1+4, save.Y)
	assert.Equal(t, float32(100), d.BorderBox(divider).W, "a divider runs across")
	assert.Equal(t, float32(1), d.BorderBox(vertical).W)
	assert.Equal(t, float32(15), d.BorderBox(vertical).H, "a line of the theme's 15-point text tall")
}

func TestAVerticalDividerHasNoMarginWhicheverIsGivenFirst(t *testing.T) {
	for name, options := range map[string][]ui.Arg{
		"vertical first": {kit.Vertical(), kit.Divider()},
		"divider first":  {kit.Divider(), kit.Vertical()},
	} {
		t.Run(name, func(t *testing.T) {
			line := kit.Separator(options...)
			s := show(t, kit.Row(kit.Label("Cut"), line, kit.Label("Paste")))

			assert.Equal(t, "0px", computed(s, line, "margin-left"))
			assert.Equal(t, "1px", computed(s, line, "width"))
		})
	}
}

func TestAProgramAlwaysChangesASeparator(t *testing.T) {
	line := kit.Separator(ui.Class("mine"), kit.Divider())
	paint := style.BackgroundColor(style.RGB(0, 0, 255))
	mine := style.Sheet("mine", style.Rule(selector.Class("mine"), paint, style.Margin(style.Px(9))))
	d := usual.Document(kit.Theme(), ui.Styles(mine))
	d.Body().Append(line)
	d.Layout(geom.V2(200, 200))

	colour, _ := css.ComputedValue(d, line, "background-color")
	margin, _ := css.ComputedValue(d, line, "margin-left")

	assert.Equal(t, "#0000ff", colour)
	assert.Equal(t, "9px", margin)
}
