package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

const cornerRadius = "border-top-left-radius"

// drawnCorner is the radius a control's first corner is drawn with, which ComputedValue does not
// tell of one that the control's own frame gives.
func drawnCorner(control *ui.Node) string {
	radius := dom.Data(control).Style.Radius.TopLeft.Width
	if radius.Percent != 0 {
		return fmt.Sprintf("%v%%", radius.Percent)
	}

	return fmt.Sprintf("%vpx", radius.Px)
}

func valueOn(t *testing.T, d *ui.Document, n *ui.Node, name string) string {
	t.Helper()
	value, known := css.ComputedValue(d, n, name)
	require.True(t, known, name)

	return value
}

func laidOut(d *ui.Document, nodes ...*ui.Node) {
	d.Body().Append(nodes...)
	d.Layout(geom.V2(600, 400))
}

// What the page sets on a control, and whether Chrome 158 still draws the control's own
// round corners: measured there on 28 December 2026, each control drawn as it is and with
// border-radius: 0.
func TestAControlThePageStylesLosesItsRoundCornersAsInChrome(t *testing.T) {
	const kept, square, squareField = "kept", "square", "square on a field"
	cases := map[string]string{
		"color: red":                            kept,
		"padding: 3px":                          kept,
		"outline: 1px solid red":                kept,
		"border-top-color: #767676":             square,
		"border-top-width: 1px":                 square,
		"border-top-style: solid":               square,
		"border-block-start-color: red":         square,
		"border: inherit":                       square,
		"border: initial":                       square,
		"border: unset":                         square,
		"border: revert":                        kept,
		"border-top-color: revert-layer":        kept,
		"border-bottom-left-radius: 0":          square,
		"border-radius: revert":                 kept,
		"border-image-source: none":             square,
		"border-image-slice: 1":                 square,
		"background-color: white":               square,
		"background-color: var(--none)":         square,
		"background-image: none":                square,
		"background-position-x: 0":              square,
		"background-size: auto":                 square,
		"background-attachment: scroll":         square,
		"background-origin: padding-box":        square,
		"background-clip: border-box":           square,
		"background-repeat: repeat":             kept,
		"background-blend-mode: normal":         kept,
		"background: inherit":                   square,
		"background: revert":                    kept,
		"box-shadow: none":                      kept,
		"box-shadow: var(--none)":               kept,
		"box-shadow: 0 0 1px red":               squareField,
		"animation: tint 1s paused":             kept,
		"border-top-color: red; border: revert": kept,
	}
	for declared, want := range cases {
		t.Run(declared, func(t *testing.T) {
			d := usual.Document(css.CSS("@keyframes tint { from { background-color: white } }\n" +
				"input, textarea, select, button { " + declared + " }"))
			field, area, choice := html.Input(), html.Textarea(), html.Select()
			button, submit := html.Button(ui.Text("OK")), html.Input(ui.Type("submit"))
			laidOut(d, field, area, choice, button, submit)

			corner := func(own string, square bool) string {
				if square {
					return "0px"
				}

				return own
			}
			ofField := corner("2px", want != kept)
			ofButton := corner("3px", want == square)
			assert.Equal(t, ofField, drawnCorner(field), "input")
			assert.Equal(t, ofField, drawnCorner(area), "textarea")
			assert.Equal(t, ofField, drawnCorner(choice), "select")
			assert.Equal(t, ofButton, drawnCorner(button), "button")
			assert.Equal(t, ofButton, drawnCorner(submit), "submit")
		})
	}
}

func TestAControlThePageStylesTakesTheRestOfItsFrameFromChromesSheet(t *testing.T) {
	d := usual.Document(css.CSS("input, select, button { background-color: white }"))
	field, choice, button := html.Input(), html.Select(), html.Button(ui.Text("OK"))
	laidOut(d, field, choice, button)

	assert.Equal(t, "2px", valueOn(t, d, field, "border-top-width"))
	assert.Equal(t, "inset", valueOn(t, d, field, "border-top-style"))
	assert.Equal(t, "1px", valueOn(t, d, choice, "border-top-width"))
	assert.Equal(t, "2px", valueOn(t, d, button, "border-top-width"))
	assert.Equal(t, "outset", valueOn(t, d, button, "border-top-style"))
	assert.Equal(t, "20px", valueOn(t, d, choice, "padding-right"), "a select keeps the room of its arrow")
}

func TestAStyledCheckboxKeepsItsLook(t *testing.T) {
	d := usual.Document(css.CSS("input { background-color: white; box-shadow: 0 0 1px red }"))
	check, radio := html.Input(ui.Type("checkbox")), html.Input(ui.Type("radio"))
	laidOut(d, check, radio)

	assert.Equal(t, "2px", drawnCorner(check))
	assert.Equal(t, "1px", valueOn(t, d, check, "border-top-width"))
	assert.Equal(t, "50%", drawnCorner(radio))
}

// The look goes and comes back with the rule, the class or the declaration that took it.
func TestAControlsLookFollowsTheStyleThatTookIt(t *testing.T) {
	d := usual.Document(css.CSS(".plain { border: 1px solid red } input:focus { background-color: white }"))
	field, other := html.Input(), html.Input()
	d.Body().Append(field, other)
	w := shown(t, d)
	radius := func() string {
		w.RunFrames(2)

		return drawnCorner(field)
	}
	require.Equal(t, "2px", radius())

	field.AddClass("plain")
	assert.Equal(t, "0px", radius(), "a class")
	field.RemoveClass("plain")
	assert.Equal(t, "2px", radius())

	d.Focus(field)
	assert.Equal(t, "0px", radius(), "a state")
	d.Focus(other)
	assert.Equal(t, "2px", radius())

	css.SetStyle(field, "background: white")
	assert.Equal(t, "0px", radius(), "the style attribute")
	css.SetStyle(field, "")
	assert.Equal(t, "2px", radius())

	ui.SetStyled(field, style.BackgroundColor(style.Hex("#ffffff")))
	assert.Equal(t, "0px", radius(), "a typed style")
}

func TestABaseStyleLeavesAControlItsLook(t *testing.T) {
	base := style.New(style.BackgroundColor(style.Hex("#eeeeee")))
	d := usual.Document()
	field := html.Input(ui.BaseStyle(base))
	laidOut(d, field)

	assert.Equal(t, "2px", drawnCorner(field))
	assert.Equal(t, "#eeeeee", valueOn(t, d, field, "background-color"))
}

// Of the old words of appearance one takes a frame away, and from a select that drops down
// alone: measured in Chrome 158, each word on each control.
func TestASelectOfAppearanceMenulistButtonLosesItsRoundCornersAsInChrome(t *testing.T) {
	corners := func(word string) map[string]string {
		d := usual.Document(css.CSS("input, select, textarea, button { appearance: " + word + " }"))
		controls := map[string]*ui.Node{
			"select":          html.Select(),
			"select size":     html.Select(ui.Attr("size", "3")),
			"select multiple": html.Select(ui.Attr("multiple", "")),
			"input":           html.Input(),
			"textarea":        html.Textarea(),
			"button":          html.Button(ui.Text("OK")),
		}
		found := map[string]string{}
		for name, control := range controls {
			laidOut(d, control)
			found[name] = drawnCorner(control)
		}
		assert.Equal(t, "20px", valueOn(t, d, controls["select"], "padding-right"), "it keeps the room of its arrow")

		return found
	}
	want := corners("auto")
	assert.Equal(t, "2px", want["select"])

	assert.Equal(t, want, corners("menulist"))
	assert.Equal(t, want, corners("button"))

	want["select"] = "0px"
	assert.Equal(t, want, corners("menulist-button"))
}

// Chrome paints the round corners of a control's own frame apart from its style, and answers 0px.
// What a page copies back from there leaves the control as Chrome draws it then: square.
func TestTheCornersOfAControlsOwnFrameAreNoneOfItsStyle(t *testing.T) {
	d := usual.Document(css.CSS(".round { border-radius: 5px }"))
	controls := []*ui.Node{
		html.Input(), html.Input(ui.Type("search")), html.Textarea(), html.Select(), html.Button(ui.Text("OK")),
		html.Input(ui.Type("submit")), html.Input(ui.Type("reset")), html.Input(ui.Type("button")),
	}
	laidOut(d, controls...)

	for _, control := range controls {
		kind, _ := control.Attr("type")
		t.Run(control.TagName()+" "+kind, func(t *testing.T) {
			drawn := drawnCorner(control)
			require.NotEqual(t, "0px", drawn)

			for _, name := range []string{cornerRadius, "border-start-end-radius", "border-radius"} {
				assert.Equal(t, "0px", valueOn(t, d, control, name), name)
			}

			control.AddClass("round")
			d.Layout(geom.V2(600, 400))
			assert.Equal(t, "5px", valueOn(t, d, control, cornerRadius), "the page's own")
			control.RemoveClass("round")

			css.SetStyle(control, cornerRadius+": "+valueOn(t, d, control, cornerRadius))
			d.Layout(geom.V2(600, 400))
			assert.Equal(t, "0px", drawnCorner(control), "copied back")
		})
	}
}

func TestTheCornersOfABaseStyleAreToldAsTheyAre(t *testing.T) {
	d := usual.Document()
	field := html.Input(ui.BaseStyle(style.New(style.BorderRadius(style.Px(7)))))
	check, radio := html.Input(ui.Type("checkbox")), html.Input(ui.Type("radio"))
	laidOut(d, field, check, radio)

	assert.Equal(t, "7px", valueOn(t, d, field, cornerRadius))
	assert.Equal(t, "2px", valueOn(t, d, check, cornerRadius), "drawn from its style whatever the page sets")
	assert.Equal(t, "50%", valueOn(t, d, radio, cornerRadius))
}
