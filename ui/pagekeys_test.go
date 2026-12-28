package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// focusedIn shows nodes with the first focused, in a program or in a page that a browser's screen,
// itself a program, frames, and is their Document and what presses a key there.
func focusedIn(page bool, nodes ...*ui.Node) (*ui.Document, func(k input.Key)) {
	options := []ui.DocumentOption{ui.InstantScrolls(), css.CSS(".long { height: 3000px }")}
	const fill = "body { margin: 0 } iframe { display: block; width: 400px; height: 300px; border: none }"
	if page {
		options = append(options, ui.BrowserSheets(), ui.ScrollingViewport())
	}
	d := usual.Document(options...)
	d.Body().Append(nodes...)
	shown := d
	if page {
		shown = usual.Document(ui.InstantScrolls(), css.CSS(fill))
		shown.Body().Append(html.Iframe(d, ui.Guarded()))
	}
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(shown)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(390, 290))
	w.RunFrames(3)
	d.Focus(nodes[0])
	w.RunFrames(2)

	return d, func(k input.Key) {
		win.Input().SetKey(k, true)
		w.RunFrames(1)
		win.Input().SetKey(k, false)
		w.RunFrames(2)
	}
}

func TestEscapeLeavesTheFieldsOfAProgramAlone(t *testing.T) {
	for _, kind := range []string{"text", "number"} {
		t.Run(kind, func(t *testing.T) {
			inPage := html.Input(ui.Attr("type", kind))
			page, press := focusedIn(true, inPage)
			press(input.KeyEscape)
			assert.True(t, page.Focused(inPage), "a browser's Escape keeps the focus")

			inProgram := html.Input(ui.Attr("type", kind))
			program, press := focusedIn(false, inProgram)
			press(input.KeyEscape)
			assert.Nil(t, program.FocusedElement())
		})
	}
}

func TestEnterChecksNothingInAPage(t *testing.T) {
	for _, kind := range []string{"checkbox", "radio"} {
		t.Run(kind, func(t *testing.T) {
			inPage := html.Input(ui.Attr("type", kind))
			page, press := focusedIn(true, inPage)
			press(input.KeyEnter)
			assert.False(t, page.Checked(inPage))
			press(input.KeySpace)
			assert.True(t, page.Checked(inPage))

			inProgram := html.Input(ui.Attr("type", kind))
			program, press := focusedIn(false, inProgram)
			press(input.KeyEnter)
			assert.True(t, program.Checked(inProgram))
		})
	}
}

func TestEnterOnACheckOfAPageSubmitsItsForm(t *testing.T) {
	check := html.Input(ui.Attr("type", "checkbox"))
	submitted := 0
	form := html.Form(
		check,
		html.Button(ui.Text("send")),
		ui.OnSubmit(func() { submitted++ }),
	)
	d, press := focusedIn(true, form)
	d.Focus(check)

	press(input.KeyEnter)

	assert.Equal(t, 1, submitted)
	assert.False(t, d.Checked(check))
}

func TestSpaceScrollsPastALinkOfAPage(t *testing.T) {
	clicks := 0
	link := func() *ui.Node {
		return html.A(
			ui.Attr("href", "#there"),
			ui.Text("link"),
			ui.OnClick(func() { clicks++ }),
		)
	}
	d, press := focusedIn(true, link(), html.Div(ui.Class("long")))

	press(input.KeySpace)
	assert.Zero(t, clicks)
	assert.Positive(t, d.Scroll(d.HTML()).Y)

	press(input.KeyEnter)
	assert.Equal(t, 1, clicks)

	_, press = focusedIn(false, link())
	press(input.KeySpace)
	require.Equal(t, 2, clicks, "a program's link is pressed as its buttons")
}

func TestTheArrowsMoveARangeOfAPageAlongItsTrack(t *testing.T) {
	const vertical = "writing-mode: vertical-lr"
	for name, c := range map[string]struct {
		style                 string
		up, down, left, right string
	}{
		"left to right":              {up: "51", down: "49", left: "49", right: "51"},
		"right to left":              {style: "direction: rtl", up: "51", down: "49", left: "51", right: "49"},
		"from top to bottom":         {style: vertical, up: "49", down: "51", left: "49", right: "51"},
		"from the bottom to the top": {style: vertical + "; direction: rtl", up: "51", down: "49", left: "49", right: "51"},
		"sideways":                   {style: "writing-mode: sideways-lr", up: "51", down: "49", left: "51", right: "49"},
		"sideways, right to left": {
			style: "writing-mode: sideways-lr; direction: rtl", up: "49", down: "51", left: "51", right: "49",
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, arrow := range []struct {
				key  input.Key
				want string
			}{
				{input.KeyUp, c.up},
				{input.KeyDown, c.down},
				{input.KeyLeft, c.left},
				{input.KeyRight, c.right},
			} {
				slider := html.Input(ui.Attr("type", "range"), css.Style(c.style))
				d, press := focusedIn(true, slider)
				press(arrow.key)
				assert.Equal(t, arrow.want, d.Value(slider), "key %v, as Chrome's", arrow.key)
			}
		})
	}
}

func TestUpAndDownLeaveARangeOfAProgramAlone(t *testing.T) {
	slider := html.Input(ui.Attr("type", "range"))
	d, press := focusedIn(false, slider)

	press(input.KeyUp)

	assert.Equal(t, "50", d.Value(slider))
}

func TestARangeOfAnyStepHoldsAnyValue(t *testing.T) {
	slider := html.Input(
		ui.Attr("type", "range"),
		ui.Attr("max", "1"),
		ui.Attr("step", "Any"),
		ui.Attr("value", "0.3"),
	)
	d, press := focusedIn(true, slider)
	assert.Equal(t, "0.3", d.Value(slider))

	press(input.KeyRight)
	assert.Equal(t, "0.31", d.Value(slider), "a hundredth of the range")

	press(input.KeyPageUp)
	assert.Equal(t, "0.41", d.Value(slider), "a tenth of it")
}

func TestTheBoundsAndStepsThatSayNothingAreHTMLs(t *testing.T) {
	for _, c := range []struct {
		name, kind, low, high, step, value string
		key                                input.Key
		want                               string
	}{
		{"a range of step 0", "range", "0", "10", "0", "4.4", input.KeyRight, "5"},
		{"a range whose min is over its max", "range", "10", "0", "1", "5", input.KeyRight, "10"},
		{"a number of any step", "number", "0", "1000", "any", "333.333", input.KeyUp, "334.333"},
		{"a number of any step, down", "number", "0", "1000", "any", "0.3", input.KeyDown, "0"},
		{"a number with no step left", "number", "0", "5", "2", "5", input.KeyUp, "5"},
		{"a number under its min", "number", "0.5", "2", "any", "", input.KeyUp, "0.5"},
	} {
		t.Run(c.name, func(t *testing.T) {
			field := html.Input(
				ui.Attr("type", c.kind),
				ui.Attr("min", c.low),
				ui.Attr("max", c.high),
				ui.Attr("step", c.step),
				ui.Attr("value", c.value),
			)
			d, press := focusedIn(true, field)

			press(c.key)

			assert.Equal(t, c.want, d.Value(field), "as Chrome's")
		})
	}
}

func TestANumberOfAPageKeepsWhatWasTyped(t *testing.T) {
	number := func(typed string) *ui.Node {
		return html.Input(
			ui.Attr("type", "number"),
			ui.Attr("min", "0"),
			ui.Attr("max", "5"),
			ui.Attr("step", "2"),
			ui.Attr("value", typed),
		)
	}
	for _, typed := range []string{"9", "3", "-1"} {
		field := number(typed)
		page, press := focusedIn(true, field, html.Button(ui.Text("other")))
		press(input.KeyTab)
		assert.Equal(t, typed, page.Value(field), "its form refuses it")
		assert.False(t, page.Valid(field))

		field = number(typed)
		program, press := focusedIn(false, field, html.Button(ui.Text("other")))
		press(input.KeyTab)
		assert.Contains(t, []string{"0", "2", "4"}, program.Value(field), "a program's holds a number within its bounds")
	}
}

func TestEachStepOfANumberOfAPageIsAChange(t *testing.T) {
	for page, want := range map[bool][]int{true: {1, 2, 2}, false: {0, 0, 1}} {
		changes := 0
		number := html.Input(
			ui.Attr("type", "number"),
			ui.Attr("value", "5"),
			ui.OnChange(func() { changes++ }),
		)
		other := html.Button(ui.Text("other"))
		d, press := focusedIn(page, number, other)

		var heard []int
		for range 2 {
			press(input.KeyUp)
			heard = append(heard, changes)
		}
		press(input.KeyTab)
		heard = append(heard, changes)

		require.True(t, d.Focused(other))
		assert.Equal(t, want, heard, "in a browser's page: %v", page)
	}
}
