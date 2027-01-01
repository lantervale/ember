package ui_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// imageButton is an input of type image in a form, in a page for browsers that has a picture go.png
// of 40 by 30.
func imageButton(t *testing.T, args ...ui.Arg) (*live, *ui.Node, *ui.Node) {
	t.Helper()
	files := fstest.MapFS{
		"s.css":  {Data: []byte(`body { margin: 0; font: 16px Arial }`)},
		"go.png": {Data: pngOf(40, 30)},
	}
	button := html.Input(append([]ui.Arg{ui.Type("image")}, args...)...)
	form := html.Form(button)
	l := liveDocWith(t, []ui.DocumentOption{
		ui.BrowserSheets(),
		ui.ScrollingViewport(),
		css.Stylesheet(files, "s.css"),
	}, form)
	l.frames(2)

	return l, button, form
}

func TestAnImageButtonIsAsLargeAsItsPicture(t *testing.T) {
	src := ui.Attr("src", "go.png")
	for name, c := range map[string]struct {
		args []ui.Arg
		want geom.Vec2
	}{
		"its picture's":        {args: []ui.Arg{src}, want: geom.V2(40, 30)},
		"a width":              {args: []ui.Arg{src, ui.Attr("width", "80")}, want: geom.V2(80, 60)},
		"a height":             {args: []ui.Arg{src, ui.Attr("height", "60")}, want: geom.V2(80, 60)},
		"both":                 {args: []ui.Arg{src, ui.Attr("width", "60"), ui.Attr("height", "20")}, want: geom.V2(60, 20)},
		"in capitals":          {args: []ui.Arg{src, ui.Type("IMAGE")}, want: geom.V2(40, 30)},
		"a border and spaces":  {args: []ui.Arg{src, ui.Attr("border", "3"), ui.Attr("hspace", "4")}, want: geom.V2(46, 36)},
		"none, an empty alt":   {args: []ui.Arg{ui.Attr("alt", "")}, want: geom.V2(0, 0)},
		"none, a style's size": {args: []ui.Arg{css.Style("width: 100px; height: 50px")}, want: geom.V2(100, 50)},
	} {
		t.Run(name, func(t *testing.T) {
			l, button, _ := imageButton(t, c.args...)

			box := l.doc.BorderBox(button)

			assert.Equal(t, c.want, geom.V2(box.W, box.H))
		})
	}
}

// TestAnImageButtonWithoutItsPictureSaysWhatItIs: its alt, else its title, else its value, else Submit,
// after the icon of 16 points.
func TestAnImageButtonWithoutItsPictureSaysWhatItIs(t *testing.T) {
	widthOf := func(args ...ui.Arg) float32 {
		l, button, _ := imageButton(t, args...)
		return l.doc.BorderBox(button).W
	}
	saying := func(alt string) float32 { return widthOf(ui.Attr("alt", alt)) }
	title, value := ui.Attr("title", "A title"), ui.Value("Its value, longer")

	assert.Greater(t, saying("Go"), float32(16))
	assert.InDelta(t, saying("Go"), widthOf(ui.Attr("alt", "Go"), title, ui.Attr("src", "none.png")), 0.01)
	assert.InDelta(t, saying("A title"), widthOf(title, value), 0.01)
	assert.InDelta(t, saying("Its value, longer"), widthOf(value), 0.01)
	assert.InDelta(t, saying("Submit"), widthOf(), 0.01)
}

func TestAnImageButtonSendsItsForm(t *testing.T) {
	for name, press := range map[string]func(*live, *ui.Node){
		"by the pointer": func(l *live, button *ui.Node) { l.clickAt(button) },
		"by Enter": func(l *live, button *ui.Node) {
			l.doc.Focus(button)
			l.key(input.KeyEnter)
		},
	} {
		t.Run(name, func(t *testing.T) {
			l, button, form := imageButton(t, ui.Attr("src", "go.png"))

			press(l, button)

			require.Contains(t, l.clicks, button)
			assert.Equal(t, []*ui.Node{form}, l.submitted())
		})
	}
}

func TestADisabledImageButtonSendsNothing(t *testing.T) {
	l, button, _ := imageButton(t, ui.Attr("src", "go.png"), ui.Disabled())

	l.clickAt(button)

	assert.Empty(t, l.submitted())
	assert.True(t, dom.StateOf(button).Has(dom.Disabled))
}

func TestAnInputTurnedIntoAnImageButtonShowsItsPicture(t *testing.T) {
	l, button, _ := imageButton(t, ui.Attr("src", "go.png"), ui.Type("submit"))
	require.NotEqual(t, float32(40), l.doc.BorderBox(button).W)

	button.SetAttr("type", "image")
	l.frames(2)
	assert.InDelta(t, 40, l.doc.BorderBox(button).W, 0.01)

	button.SetAttr("type", "submit")
	l.frames(2)
	assert.NotEqual(t, float32(40), l.doc.BorderBox(button).W)
}

func TestAnImageButtonIsAButtonToAutomation(t *testing.T) {
	l, _, _ := imageButton(t, ui.ID("go"), ui.Attr("src", "go.png"), ui.Attr("alt", "Search"))

	said := recordedAs(t, l, "go")

	assert.Equal(t, automation.RoleButton, said.Role)
	assert.Equal(t, "Search", said.Label)
}

// TestAnImageButtonIsNeitherValidNorInvalid: a browser asks no constraint of it, where a submit button
// is valid. It is its form's default button as that one is.
func TestAnImageButtonIsNeitherValidNorInvalid(t *testing.T) {
	image, submit := html.Input(ui.Type("image")), html.Input(ui.Type("submit"))
	l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets()}, html.Form(image), html.Form(submit))
	l.frames(1)

	assert.False(t, dom.StateOf(image).Has(dom.Valid))
	assert.False(t, dom.StateOf(image).Has(dom.Invalid))
	assert.True(t, dom.StateOf(image).Has(dom.Default))
	assert.True(t, dom.StateOf(submit).Has(dom.Valid))
}
