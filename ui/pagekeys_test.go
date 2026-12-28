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
