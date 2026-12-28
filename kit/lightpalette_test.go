package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// readable is the least contrast WCAG 2 asks between a text and what is behind it.
const readable = 4.5

// lightPalette gives the kit a light window and dark text through its colours alone.
func lightPalette() ui.DocumentOption {
	light := style.Rule(
		selector.Any().Root(),
		style.Set(kit.PanelColor, style.RGBA(250, 248, 243, 0.95)),
		style.Set(kit.BorderColor, style.Hex("#b7a98c")),
		style.Set(kit.LightTextColor, style.Hex("#2a241d")),
		style.Set(kit.MutedColor, style.Hex("#6d6457")),
		style.Set(kit.AccentColor, style.Hex("#9a5b00")),
		style.Set(kit.HoverColor, style.Hex("#ead9b8")),
		style.Set(kit.ActiveColor, style.Hex("#dcc08a")),
		style.Set(kit.WindowColor, style.Hex("#faf8f3")),
		style.Set(kit.WindowBarColor, style.Hex("#ebe5d9")),
		style.Set(kit.WindowEdgeColor, style.RGBA(0, 0, 0, 0.1)),
		style.Set(kit.DisabledColor, style.Hex("#e6e1d6")),
		style.Set(kit.DisabledBorderColor, style.RGBA(140, 120, 80, 0.45)),
		style.Set(kit.FieldColor, style.Hex("#fff")),
		style.Set(kit.FieldHoverBorderColor, style.Hex("#8a7443")),
		style.Set(kit.SelectedColor, style.Hex("#ead9b8")),
		style.Set(kit.SelectedTextColor, style.Hex("#2a241d")),
		style.Set(kit.TrackColor, style.RGBA(0, 0, 0, 0.2)),
		style.Set(kit.WellColor, style.Hex("#f3eee2")),
		style.Set(kit.ButtonColor, style.Hex("#e4dccb")),
		style.Set(kit.ButtonSelectedColor, style.Hex("#d8c9a8")),
		style.Set(kit.ButtonTextShadowColor, style.RGBA(255, 255, 255, 0.6)),
		style.Set(kit.SwitchColor, style.Hex("#c9bfab")),
		style.Set(kit.SwitchKnobColor, style.Hex("#fff")),
		style.Set(kit.RowStripeColor, style.RGBA(0, 0, 0, 0.03)),
		style.Set(kit.RowHoverColor, style.RGBA(0, 0, 0, 0.05)),
		style.Set(kit.RowDimmedTextColor, style.Hex("#9b9284")),
		style.Set(kit.MenuColor, style.Hex("#f3eee2")),
	)

	return ui.Styles(style.Sheet("light", light))
}

func TestTextReadsOnEveryControlOfALightPalette(t *testing.T) {
	selected := func(n *ui.Node) *ui.Node {
		n.SetAttr("aria-selected", "true")

		return n
	}
	table := func(row *ui.Node) *ui.Node {
		return kit.Table([]*ui.Node{kit.TableColumn("Name")}, []*ui.Node{row})
	}
	places := kit.Sidebar(kit.SidebarSection("Places", kit.SidebarItem("Home")))
	places.AddClass("kit-places")
	row := kit.TableRow("Wall")
	chosenPlace := selected(kit.SidebarItem("Maps"))
	thumbnail := kit.Thumbnail("wall.png", "")
	tabs := kit.Tabs(
		kit.Tab("Tiles", kit.Label("The tiles")),
		kit.Tab("Lights", kit.Label("The lights")),
	)
	view := kit.ChoiceItem(html.Span(ui.Text("List")))
	field := kit.TextInput("Ayla")
	area := kit.TextArea("Notes")
	number := kit.NumberField(32)
	progress := kit.Progress(40, kit.Range(0, 100))
	menu := kit.Menu(kit.MenuItem("Open"))

	controls := map[string]struct{ shown, text *ui.Node }{
		"text input":   {field, field},
		"text area":    {area, area},
		"number field": {number, number},
		"table row":    {table(row), row.Children()[0]},
		"places":       {places, places},
		"chosen place": {kit.Sidebar(kit.SidebarSection("Places", chosenPlace)), chosenPlace},
		"thumbnail":    {kit.Thumbnails(thumbnail), thumbnail},
		"chosen tab":   {tabs, kit.TabBar(tabs).Children()[0]},
		"chosen view":  {kit.Choice(0, []*ui.Node{view}, ui.Class("kit-view-toggle")), view},
		"progress":     {progress, progress},
		"menu":         {menu, menu},
	}

	for name, control := range controls {
		t.Run(name, func(t *testing.T) {
			doc := usual.Document(kit.Theme(), lightPalette())
			doc.Body().Append(control.shown)
			doc.Layout(geom.V2(400, 400))

			ink := computedColour(t, doc, control.text, "color")
			ground := behind(t, doc, control.text)

			assert.GreaterOrEqual(t, contrast(ink, ground), readable, "%v on %v", ink, ground)
		})
	}
}

func TestTheShadowOfAButtonsTextFollowsThePalette(t *testing.T) {
	button := kit.Button("Save")
	doc := usual.Document(kit.Theme(), lightPalette())
	doc.Body().Append(button)
	doc.Layout(geom.V2(400, 400))

	shadow, known := css.ComputedValue(doc, button, "text-shadow")

	require.True(t, known)
	assert.Contains(t, shadow, "#ffffff99")
}

// behind is the colour n stands on: its background and those of what holds it, over a
// window.
func behind(t *testing.T, doc *ui.Document, n *ui.Node) color.Color {
	t.Helper()
	if n == nil {
		return color.Hex("#faf8f3")
	}

	under := behind(t, doc, n.Parent())
	own := computedColour(t, doc, n, "background-color")
	return over(own, under)
}

// over is top drawn on ground, mixed in sRGB as a page is.
func over(top, ground color.Color) color.Color {
	mixed := ground.SRGB()
	for i, channel := range top.SRGB() {
		mixed[i] += (channel - mixed[i]) * top.A
	}

	return color.FromSRGB(mixed)
}

func computedColour(t *testing.T, doc *ui.Document, n *ui.Node, property string) color.Color {
	t.Helper()
	text, known := css.ComputedValue(doc, n, property)
	require.True(t, known, property)

	return color.Hex(text)
}

// contrast is WCAG 2's between two opaque colours, 1 to 21.
func contrast(a, b color.Color) float64 {
	const flare = 0.05
	lighter := max(luminance(a), luminance(b))
	darker := min(luminance(a), luminance(b))

	return (lighter + flare) / (darker + flare)
}

// luminance is WCAG 2's, of a colour whose channels are linear already.
func luminance(c color.Color) float64 {
	return 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
}
