package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uitest"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// closedMenu is the one rule the theme keeps for such a control, on purpose.
const closedMenu = ".kit-menu:not([open])"

// A rule left in the theme would win over the control's own style without a word.
func TestTheThemeHasNoRuleForAControlWithItsOwnStyle(t *testing.T) {
	off := ui.Attr("aria-disabled", "true")
	rows := []*ui.Node{
		kit.TableRow("walls", "24 KB"),
		kit.TableRow("floors", "9 KB"),
		kit.TableRow("props", "2 KB"),
	}
	kit.SetDimmed(rows[2], true)
	table := kit.Table([]*ui.Node{
		kit.TableColumn("Name"),
		kit.TableColumn("Size", kit.ColumnAlign("right")),
	}, rows)
	items := []*ui.Node{
		kit.MenuItem("Copy", kit.Shortcut("Cmd+C")),
		kit.MenuItem("Paste", off),
		kit.CheckMenuItem("Grid", true),
		kit.CheckMenuItem("Shadows", false),
		kit.RadioMenuItem("Small", true),
		kit.SubMenu("Move to", kit.MenuItem("Walls")),
	}
	controls := []*ui.Node{
		kit.Button("Save"),
		kit.Button("Save", kit.Primary()),
		kit.Button("Delete", kit.Destructive()),
		kit.Button("Save", ui.Disabled()),
		kit.MenuButton("Actions", kit.Menu(items...)),
	}
	d := usual.Document(kit.Theme())
	d.Body().Append(controls...)
	d.Body().Append(table)
	d.SetSelected(kit.TableGrid(table), 1)

	for _, state := range []dom.State{0, dom.Hover | dom.Active | dom.Focus | dom.FocusVisible} {
		for _, control := range append(controls, rows...) {
			control.Walk(func(n *ui.Node) bool {
				if !n.IsText() && state != 0 {
					uitest.Pin(d, n, state)
				}
				return true
			})
		}
		d.Layout(geom.V2(600, 600))

		for _, control := range append(controls, rows...) {
			control.Walk(func(n *ui.Node) bool {
				if n.IsText() {
					return true
				}
				for _, match := range css.MatchedRules(d, n) {
					if match.Origin == css.Author {
						assert.Equal(t, closedMenu, match.Selector, "on a %s %v", n.TagName(), n.Classes())
					}
				}
				return true
			})
		}
	}
}

func TestAProgramAlwaysChangesAKitButton(t *testing.T) {
	red := style.RGB(255, 0, 0)
	paint := style.BackgroundColor(red)
	background := func(options []ui.DocumentOption, parent []ui.Arg, args ...ui.Arg) string {
		button := kit.Button("Save", args...)
		d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, options...)...)
		d.Body().Append(html.Div(append(parent, button)...))
		d.Layout(geom.V2(300, 300))
		value, read := css.ComputedValue(d, button, "background-color")
		require.True(t, read)

		return value
	}
	rule := func(s selector.Subject) []ui.DocumentOption {
		return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(s, paint)))}
	}
	const want = "#ff0000"

	for name, variant := range map[string][]ui.Arg{
		"plain":       nil,
		"primary":     {kit.Primary()},
		"destructive": {kit.Destructive()},
		"disabled":    {ui.Disabled()},
	} {
		t.Run(name, func(t *testing.T) {
			classed := append([]ui.Arg{ui.Class("mine")}, variant...)
			styled := append([]ui.Arg{ui.Styled(paint)}, variant...)

			assert.Equal(t, want, background(rule(selector.Class("mine")), nil, classed...), "a class")
			assert.Equal(t, want, background(rule(selector.Tag("kit-press")), nil, variant...), "a rule on the element")
			assert.Equal(t, want, background(rule(selector.Any()), nil, variant...), "the plainest rule")
			assert.Equal(t, want, background(nil, nil, styled...), "a style of its own")
		})
	}

	above := []ui.Arg{ui.Styled(style.Set(kit.ButtonColor, red))}
	assert.Equal(t, want, background(nil, above), "a variable set on a parent")
}

func TestAButtonFollowsThePaletteUntilItsOwnColourIsSet(t *testing.T) {
	hovered := func(settings ...style.Given) string {
		button := kit.Button("Save")
		d := usual.Document(kit.Theme())
		d.Body().Append(html.Div(ui.Styled(settings...), button))
		uitest.Pin(d, button, dom.Hover)
		d.Layout(geom.V2(300, 300))
		value, _ := css.ComputedValue(d, button, "background-color")

		return value
	}
	palette := style.Set(kit.HoverColor, style.RGB(1, 2, 3))
	own := style.Set(kit.ButtonHoverColor, style.RGB(4, 5, 6))

	assert.Equal(t, "#010203", hovered(palette))
	assert.Equal(t, "#040506", hovered(palette, own))
}

func TestAClassOfTheProgramWinsUnderThePointerToo(t *testing.T) {
	blue := style.BackgroundColor(style.RGB(0, 0, 255))
	mine := style.Sheet("mine", style.Rule(selector.Class("mine"), blue))
	button := kit.Button("Save", kit.Primary(), ui.Class("mine"))
	d := usual.Document(kit.Theme(), ui.Styles(mine))
	d.Body().Append(button)
	uitest.Pin(d, button, dom.Hover)
	d.Layout(geom.V2(300, 300))

	value, _ := css.ComputedValue(d, button, "background-color")

	assert.Equal(t, "#0000ff", value)
}

func TestAButtonTakesAHoverColourOfItsOwn(t *testing.T) {
	blue := style.BackgroundColor(style.RGB(0, 0, 255))
	hovered := style.New(style.When(style.Hovered, blue))
	button := kit.Button("Save", ui.Styled(hovered))
	d := usual.Document(kit.Theme())
	d.Body().Append(button)
	d.Layout(geom.V2(300, 300))
	atRest, _ := css.ComputedValue(d, button, "background-color")

	uitest.Pin(d, button, dom.Hover)
	d.Layout(geom.V2(300, 300))
	underPointer, _ := css.ComputedValue(d, button, "background-color")

	assert.NotEqual(t, "#0000ff", atRest)
	assert.Equal(t, "#0000ff", underPointer)
}

func TestADisabledButtonStaysGreyUnderThePointer(t *testing.T) {
	for name, variant := range map[string]ui.Arg{
		"primary":     kit.Primary(),
		"destructive": kit.Destructive(),
	} {
		t.Run(name, func(t *testing.T) {
			button := kit.Button("Save", variant, ui.Disabled())
			d := usual.Document(kit.Theme())
			d.Body().Append(button)
			d.Layout(geom.V2(300, 300))
			atRest, _ := css.ComputedValue(d, button, "background-color")

			uitest.Pin(d, button, dom.Hover|dom.Active)
			d.Layout(geom.V2(300, 300))
			pressed, _ := css.ComputedValue(d, button, "background-color")

			assert.Equal(t, atRest, pressed)
		})
	}
}

func TestTheRowsOfAFooterHaveNoStripes(t *testing.T) {
	last := kit.TableRow("Total", "35 KB")
	footer := html.Tfoot(kit.TableRow("Files", "3"), last)
	table := kit.Table(
		[]*ui.Node{kit.TableColumn("Name"), kit.TableColumn("Size")},
		[]*ui.Node{kit.TableRow("walls", "24 KB")},
		footer,
	)
	d := usual.Document(kit.Theme())
	d.Body().Append(table)
	uitest.Pin(d, last, dom.Hover)
	d.Layout(geom.V2(300, 300))

	value, _ := css.ComputedValue(d, last, "background-color")

	assert.Equal(t, "#00000000", value)
}

func TestTheCellsOfASelectedRowTakeTheProgramsColour(t *testing.T) {
	row := kit.TableRow("walls")
	table := kit.Table([]*ui.Node{kit.TableColumn("Name")}, []*ui.Node{row})
	blue := style.Set(kit.RowSelectedColor, style.RGB(0, 0, 255))
	d := usual.Document(kit.Theme())
	d.Body().Append(html.Div(ui.Styled(blue), table))
	d.SetSelected(kit.TableGrid(table), 0)
	d.Layout(geom.V2(300, 300))

	value, _ := css.ComputedValue(d, kit.CellOf(row, 0), "background-color")

	assert.Equal(t, "#0000ff", value)
}

func TestATableInsideASelectedRowKeepsItsOwnColours(t *testing.T) {
	inside := kit.TableRow("a tile")
	holder := kit.TableRow("walls")
	kit.CellOf(holder, 0).Append(kit.Table([]*ui.Node{kit.TableColumn("Tile")}, []*ui.Node{inside}))
	table := kit.Table([]*ui.Node{kit.TableColumn("Name")}, []*ui.Node{holder})
	d := usual.Document(kit.Theme())
	d.Body().Append(table)
	d.SetSelected(kit.TableGrid(table), 0)
	d.Layout(geom.V2(400, 400))

	cell := kit.CellOf(inside, 0)
	background, _ := css.ComputedValue(d, cell, "background-color")
	corner, _ := css.ComputedValue(d, cell, "border-top-left-radius")

	assert.Equal(t, "#00000000", background)
	assert.Equal(t, "0px", corner)
}

func TestACellTheProgramAlignsIsAligned(t *testing.T) {
	for name, c := range map[string]struct {
		look ui.Arg
		want string
	}{
		"center": {look: kit.Center(), want: "center"},
		"right":  {look: kit.Right(), want: "right"},
	} {
		t.Run(name, func(t *testing.T) {
			row := kit.TableRow("walls", "24 KB")
			cell := kit.CellOf(row, 1)
			c.look.Apply(cell)
			columns := []*ui.Node{kit.TableColumn("Name"), kit.TableColumn("Size")}
			d := usual.Document(kit.Theme())
			d.Body().Append(kit.Table(columns, []*ui.Node{row}))
			d.Layout(geom.V2(400, 400))

			value, _ := css.ComputedValue(d, cell, "text-align")

			assert.Equal(t, c.want, value)
		})
	}
}
