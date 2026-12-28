package kit_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestAProgramAlwaysChangesAWindowOrAnAlert(t *testing.T) {
	blue := style.RGB(0, 0, 255)
	paint := style.BackgroundColor(blue)
	rule := func(by selector.Subject) []ui.DocumentOption {
		return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(by, paint)))}
	}
	dialogs := map[string]func() *ui.Node{
		"a window": func() *ui.Node { return kit.Window("Settings", kit.Label("one")) },
		"an alert": func() *ui.Node { return kit.Alert("Save?", "It has changes.", kit.Button("Save")) },
	}
	for dialog, build := range dialogs {
		for name, c := range map[string]struct {
			arg     ui.Arg
			above   []ui.Arg
			options []ui.DocumentOption
		}{
			"by a class":            {arg: ui.Class("mine"), options: rule(selector.Class("mine"))},
			"by the plainest rule":  {arg: ui.Class("mine"), options: rule(selector.Any())},
			"by a style of its own": {arg: ui.Styled(paint)},
			"by a variable above":   {arg: ui.Class("mine"), above: []ui.Arg{ui.Styled(style.Set(kit.WindowColor, blue))}},
		} {
			t.Run(dialog+" "+name, func(t *testing.T) {
				made := build()
				c.arg.Apply(made)
				d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, c.options...)...)
				d.Body().Append(html.Div(append(c.above, made)...))
				d.Show(made)
				d.Layout(geom.V2(600, 400))

				value, _ := css.ComputedValue(d, made, "background-color")

				assert.Equal(t, "#0000ff", value)
			})
		}
	}
}

// asModal is n shown as a modal in a window of 800 by 600.
func asModal(t *testing.T, n *ui.Node) {
	t.Helper()
	d := usual.Document(kit.Theme())
	d.Body().Append(n)
	d.ShowModal(n)
	d.Layout(geom.V2(800, 600))
}

func TestAModalStaysInTheGamesWindowAndInItsMiddle(t *testing.T) {
	long := strings.Repeat("words that go on ", 60)
	alert := kit.Alert("Save?", long, kit.Button("Save"))
	window := kit.Window("Notes", kit.Label(long), kit.Label("one", css.Style("display: block; height: 900px")))

	asModal(t, alert)
	assert.Equal(t, float32(460), dom.BorderBoxOf(alert).W, "an alert is no wider than its own limit")
	assert.InDelta(t, 400, dom.BorderBoxOf(alert).Center().X, 0.5)
	assert.InDelta(t, 300, dom.BorderBoxOf(alert).Center().Y, 0.5)

	asModal(t, window)
	assert.Equal(t, geom.Rect{W: 800, H: 600}, dom.BorderBoxOf(window), "a window no larger than the game's")
}

func TestAWindowLooksAsItsState(t *testing.T) {
	window := kit.Window("Notes", kit.Label("one"))
	bar := window.Children()[0]
	d := usual.Document(kit.Theme())
	d.Body().Append(window)
	d.Show(window)
	value := func(n *ui.Node, name string) string {
		d.Layout(geom.V2(800, 600))
		text, _ := css.ComputedValue(d, n, name)

		return text
	}
	assert.Equal(t, "10px", value(window, "border-top-left-radius"))
	assert.Equal(t, "0px", value(bar, "border-bottom-left-radius"))

	window.SetAttr("data-minimised", "")
	assert.Equal(t, "9px", value(bar, "border-bottom-left-radius"))

	window.SetAttr("data-zoomed", "")
	assert.Equal(t, "0px", value(bar, "border-top-left-radius"))
	assert.Equal(t, "0px", value(window, "border-top-left-radius"))
	assert.Equal(t, geom.Rect{W: 800, H: 600}, d.BorderBox(window))
}

func TestAMinimisedWindowShowsItsBarAloneWhateverAProgramSays(t *testing.T) {
	toolbar := kit.Toolbar(kit.Label("tools"), ui.Class("mine"))
	window := kit.Window("Notes", toolbar, kit.Label("one"))
	d := usual.Document(kit.Theme(), css.CSS(".mine { display: flex }"))
	d.Body().Append(window)
	d.Show(window)

	window.SetAttr("data-minimised", "")
	d.Layout(geom.V2(800, 600))

	assert.Zero(t, d.BorderBox(toolbar).H)
}
