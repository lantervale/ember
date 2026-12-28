package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func valuesOn(d *ui.Document, n *ui.Node, names ...string) []string {
	values := make([]string, len(names))
	for i, name := range names {
		values[i], _ = css.ComputedValue(d, n, name)
	}

	return values
}

// The values of Chrome 158, measured on 28 December 2026.
func TestAllSetsEveryPropertyInItsPlace(t *testing.T) {
	const box = ".box { color: #090909; font-size: 20px; border: 3px solid red; direction: rtl; --kept: 1 }"
	names := []string{"color", "font-size", "border-top-width", "display", "direction", "--kept"}
	cases := map[string][]string{
		"all: unset":                            {"#090909", "20px", "0px", "inline", "rtl", "1"},
		"all: initial":                          {"#000000", "16px", "0px", "inline", "rtl", "1"},
		"all: inherit":                          {"#090909", "20px", "3px", "block", "rtl", "1"},
		"ALL: UNSET":                            {"#090909", "20px", "0px", "inline", "rtl", "1"},
		"all: unset; color: red":                {"#ff0000", "20px", "0px", "inline", "rtl", "1"},
		"color: red; all: unset":                {"#090909", "20px", "0px", "inline", "rtl", "1"},
		"color: red !important; all: unset":     {"#ff0000", "20px", "0px", "inline", "rtl", "1"},
		"all: unset !important; color: red":     {"#090909", "20px", "0px", "inline", "rtl", "1"},
		"direction: ltr; --kept: 2; all: unset": {"#090909", "20px", "0px", "inline", "ltr", "2"},
		"--to: unset; all: var(--none, unset)":  {"#090909", "20px", "0px", "inline", "rtl", "1"},
		"all: var(--none, inherit)":             {"#090909", "20px", "3px", "block", "rtl", "1"},
	}
	for style, want := range cases {
		t.Run(style, func(t *testing.T) {
			d := usual.Document(css.CSS(box))
			element := html.Div(css.Style(style))
			d.Body().Append(html.Div(ui.Class("box"), element))
			d.Layout(geom.V2(300, 300))

			assert.Equal(t, want, valuesOn(d, element, names...))
			assert.Empty(t, d.Warnings())
		})
	}
}

func TestAllRevertsToWhatStandsUnderIt(t *testing.T) {
	const sheet = `
		ul { padding-left: 7px; color: red; }
		.revert { all: revert; }
		@layer low { .layer { color: lime; padding-left: 9px; } }
		@layer high { .layer { all: revert-layer; } }
	`
	d := usual.Document(ui.BrowserSheets(), css.CSS(sheet))
	reverted, layered, link := html.Ul(ui.Class("revert")), html.Div(ui.Class("layer")), html.A(ui.Class("revert"))
	link.SetAttr("href", "#")
	d.Body().Append(reverted, layered, link)
	d.Layout(geom.V2(300, 300))

	assert.Equal(t, []string{"40px", "#000000", "block"}, valuesOn(d, reverted, "padding-left", "color", "display"),
		"the browser's own sheet")
	assert.Equal(t, []string{"9px", "#00ff00"}, valuesOn(d, layered, "padding-left", "color"), "the layer under")
	assert.Equal(t, []string{"underline", "pointer"}, valuesOn(d, link, "text-decoration-line", "cursor"))
}

func TestAllTurnsTheLinesBack(t *testing.T) {
	d := usual.Document(css.CSS(".turned { writing-mode: vertical-rl } .all { all: initial }"))
	element := html.Div(ui.Class("all"))
	d.Body().Append(html.Div(ui.Class("turned"), element))
	d.Layout(geom.V2(300, 300))

	assert.Equal(t, []string{"horizontal-tb"}, valuesOn(d, element, "writing-mode"))
}

// A reset takes a control's look away, its own frame and arrow with it.
func TestAllTakesAControlsLook(t *testing.T) {
	d := usual.Document(css.CSS("button, input, select { all: unset; background: white }"))
	button, field, choice := html.Button(ui.Text("OK")), html.Input(), html.Select()
	d.Body().Append(button, field, choice)
	d.Layout(geom.V2(300, 300))

	names := []string{"border-top-width", "border-top-left-radius", "padding-left", "appearance", "background-color"}
	for _, control := range []*ui.Node{button, field, choice} {
		assert.Equal(t, []string{"0px", "0px", "0px", "none", "#ffffff"}, valuesOn(d, control, names...))
	}
}

func TestAllFollowsTheRuleAndTheParent(t *testing.T) {
	d := usual.Document(css.CSS(".all { all: inherit }"))
	element := html.Div()
	parent := html.Div(css.Style("padding-left: 5px"), element)
	d.Body().Append(parent)
	padding := func() string {
		d.Layout(geom.V2(300, 300))

		return valuesOn(d, element, "padding-left")[0]
	}
	require.Equal(t, "0px", padding())

	element.AddClass("all")
	assert.Equal(t, "5px", padding())
	css.SetStyle(parent, "padding-left: 8px")
	assert.Equal(t, "8px", padding(), "the parent changed")
	element.RemoveClass("all")
	assert.Equal(t, "0px", padding())
}

func TestAllTakesAKeywordAlone(t *testing.T) {
	d := usual.Document(css.CSS("p { all: red; color: lime }"))
	element := html.P()
	d.Body().Append(element)
	d.Layout(geom.V2(300, 300))

	assert.Equal(t, []string{"#00ff00"}, valuesOn(d, element, "color"))
	require.Len(t, d.Warnings(), 1)
	require.ErrorContains(t, d.Warnings()[0], "initial, inherit, unset, revert or revert-layer")
}

// The values of Chrome 158, measured on 28 December 2026. all is no declaration of a custom
// property, so one rolled back finds what stands under both.
func TestACustomPropertyRollsBackToWhatStandsUnderIt(t *testing.T) {
	const sheet = `
		.box { --kept: parent; }
		@layer low { .past-all, .past, .to-browser, .twice { --kept: low; } }
		@layer high { .past-all { all: unset; } }
		@layer top { .past-all, .past { --kept: revert-layer; } .to-browser { --kept: revert; } }
		.reverted { --kept: one; }
		.reverted.more { --kept: revert; }
		.twice { --kept: one; }
		.twice.more { --kept: revert-layer; }
		.alone { --kept: revert-layer; }
		.beaten { --kept: one !important; --kept: revert; }
	`
	d := usual.Document(ui.BrowserSheets(), css.CSS(sheet))
	box := html.Div(ui.Class("box"))
	d.Body().Append(box)
	wants := map[string]string{
		"past-all": "low", "past": "low", "to-browser": "parent", "reverted more": "parent", "twice more": "low",
		"alone": "parent", "beaten": "one",
	}
	made := map[string]*ui.Node{}
	for class := range wants {
		made[class] = html.P(ui.Attr("class", class))
		box.Append(made[class])
	}
	d.Layout(geom.V2(300, 300))

	for class, want := range wants {
		assert.Equal(t, []string{want}, valuesOn(d, made[class], "--kept"), class)
	}
}

// Chrome passes over an all in a keyframe.
func TestAKeyframeTakesNoAll(t *testing.T) {
	d := usual.Document(css.CSS(`
		@keyframes fade { from, to { all: initial; opacity: 0.5; } }
		p { color: red; padding-left: 5px; animation: fade 10s paused; }
	`))
	element := html.P()
	d.Body().Append(element)
	d.Layout(geom.V2(300, 300))

	assert.Equal(t, []string{"0.5", "#ff0000", "5px"}, valuesOn(d, element, "opacity", "color", "padding-left"))
}
