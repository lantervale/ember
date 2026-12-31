//go:build chrome

package ui_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAllSetsWhatItSetsInChrome gives each kind of element an all of each keyword, before
// and after other declarations, under a parent whose own values show what is inherited. The
// page of the test holds ember's own sheet as a page's, so it cannot ask about a revert.
func TestAllSetsWhatItSetsInChrome(t *testing.T) {
	const sheet = `
		.box { color: #090909; font-size: 20px; text-align: right; border: 3px solid red; padding: 2px;
			cursor: pointer; direction: rtl; --kept: 1; }
		.all.under { all: unset; }
	`
	properties := []string{
		"display", "color", "font-size", "text-align", "border-top-width", "border-top-style",
		"background-color", "padding-left", "margin-top", "direction", "list-style-type", "cursor",
		"text-decoration-line", "unicode-bidi", "position", "opacity", "--kept",
	}
	tags := map[string]func(...ui.Arg) *ui.Node{
		"button": html.Button, "input": html.Input, "textarea": html.Textarea, "ul": html.Ul, "li": html.Li,
		"h1": html.H1, "p": html.P, "a": html.A, "span": html.Span, "div": html.Div, "strong": html.Strong,
	}
	styles := []string{
		"all: unset", "all: initial", "all: inherit",
		"all: unset; color: red; display: block", "color: red; display: block; all: unset",
		"color: red !important; all: initial", "all: unset !important; color: red", "direction: ltr; all: unset",
		"all: initial; all: inherit", "all: red; color: red",
	}

	d := usual.Document(ui.BrowserSheets(), css.CSS(sheet))
	var names []string
	var made []*ui.Node
	for name, tag := range tags {
		for _, style := range styles {
			for _, class := range []string{"tried", "tried all under"} {
				element := tag(ui.Attr("class", class), css.Style(style))
				d.Body().Append(html.Div(ui.Class("box"), element))
				names, made = append(names, name+" | "+style+" | "+class), append(made, element)
			}
		}
	}
	size := geom.V2(500, 300)
	listed, err := json.Marshal(properties)
	require.NoError(t, err)
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".tried")].map(element => {
		const style = getComputedStyle(element);
		const hex = value => value.replace(/^rgba?\((\d+), (\d+), (\d+)(, 0)?\)$/, (_, r, g, b, clear) =>
			"#" + [r, g, b].map(c => Number(c).toString(16).padStart(2, "0")).join("") + (clear ? "00" : ""));
		return `+string(listed)+`.map(name => hex(style.getPropertyValue(name)));
	});`)
	require.NoError(t, err)
	var want [][]string
	require.NoError(t, json.Unmarshal(found, &want))
	require.Len(t, want, len(made))

	// a button is of Windows' own grey in Chrome there, and of one grey everywhere in ember
	const buttonFace, windowsButtonFace = "#efefef", "#f0f0f0"
	d.Layout(size)
	for i, element := range made {
		for k, name := range properties {
			got, _ := css.ComputedValue(d, element, name)
			if got == buttonFace && want[i][k] == windowsButtonFace && !sharedColours("light", "ButtonFace") {
				continue
			}
			assert.Equal(t, want[i][k], got, "%s: %s", names[i], name)
		}
	}
	assert.True(t, slices.ContainsFunc(want, func(values []string) bool { return values[0] == "inline" }))
}
