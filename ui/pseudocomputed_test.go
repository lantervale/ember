package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

func TestAPseudoElementsComputedValueIsWhatItsRulesGiveIt(t *testing.T) {
	item := html.Li(ui.ID("item"), ui.Text("item"))
	list := html.Ul(item)
	win := platform.NewWindow(platform.Size(640, 360))
	doc := usual.Document(css.CSS(`li { color: rgb(1, 2, 3); text-transform: uppercase;
  text-indent: 1px; text-align: center; }
#item::marker { font-size: 25px; color: rgb(0, 100, 200); display: none; position: absolute; }
#item::first-line { background-color: rgb(10, 20, 30); letter-spacing: 12px; margin-left: 9px; }
#item::before { content: "a"; padding-left: 3px; }`))
	doc.Body().Append(list)
	win.Add(doc)
	ember.New().AddEntities(win).RunFrames(2)
	weight, _ := css.ComputedValue(doc, item, "font-weight")

	for _, c := range []struct{ pseudo, name, want string }{
		{"marker", "font-size", "25px"},
		{"marker", "color", "#0064c8"},
		{"marker", "position", "static"},
		{"marker", "font-weight", weight},
		{"marker", "unicode-bidi", "isolate"},
		{"marker", "font-variant-numeric", "tabular-nums"},
		{"marker", "text-transform", "none"},
		{"marker", "text-indent", "0px"},
		{"marker", "text-align", "start"},
		{"first-line", "background-color", "#0a141e"},
		{"first-line", "letter-spacing", "12px"},
		{"first-line", "margin-left", "0px"},
		{"first-line", "color", "#010203"},
		{"before", "padding-left", "3px"},
		{"before", "content", `"a"`},
		{"after", "color", "#010203"},
	} {
		got, ok := css.ComputedPseudoValue(doc, item, c.pseudo, c.name)
		assert.True(t, ok, c.pseudo+" "+c.name)
		assert.Equal(t, c.want, got, c.pseudo+" "+c.name)
	}

	_, ok := css.ComputedPseudoValue(doc, item, "no-such-pseudo", "color")
	assert.False(t, ok, "a pseudo-element ui does not know")
	_, ok = css.ComputedPseudoValue(doc, item, "marker", "no-such-property")
	assert.False(t, ok, "a property ui does not know")
}

func TestAPseudoElementTakesWhatCSSPseudoLetsIt(t *testing.T) {
	item := html.Li(ui.ID("item"), ui.Text("item"))
	list := html.Ul(item)
	win := platform.NewWindow(platform.Size(640, 360))
	doc := usual.Document(css.CSS(`#item::marker { font-kerning: none; font-variant-caps: small-caps;
  direction: rtl; hyphens: none; word-break: break-all; tab-size: 10; animation-duration: 2s; }
#item::first-line { background-blend-mode: hue; font-feature-settings: "smcp"; text-underline-position: under; }
#item::first-letter { font-size-adjust: 0.5; animation-name: foo; }`))
	doc.Body().Append(list)
	win.Add(doc)
	ember.New().AddEntities(win).RunFrames(2)

	for _, c := range []struct{ pseudo, name, want string }{
		{"marker", "font-kerning", "none"},
		{"marker", "font-variant-caps", "small-caps"},
		{"marker", "direction", "rtl"},
		{"marker", "hyphens", "none"},
		{"marker", "word-break", "break-all"},
		{"marker", "tab-size", "10"},
		{"marker", "animation-duration", "2s"},
		{"first-line", "background-blend-mode", "hue"},
		{"first-line", "font-feature-settings", `"smcp"`},
		{"first-line", "text-underline-position", "under"},
		{"first-letter", "font-size-adjust", "0.5"},
		{"first-letter", "animation-name", "foo"},
	} {
		got, _ := css.ComputedPseudoValue(doc, item, c.pseudo, c.name)
		assert.Equal(t, c.want, got, c.pseudo+" "+c.name)
	}
}

// TestABackdropReadsAsItComputes reads a modal dialog's ::backdrop, and
// the dialog, as Chrome does: display: contents as block, a static
// position as absolute, and the backdrop the browser's colour.
func TestABackdropReadsAsItComputes(t *testing.T) {
	dialog := html.Dialog(ui.Text("dialog"))
	win := platform.NewWindow(platform.Size(640, 360))
	doc := usual.Document(css.CSS(`dialog { display: contents; position: static }
dialog::backdrop { display: contents; position: static }`))
	doc.Body().Append(dialog)
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)
	doc.ShowModal(dialog)
	w.RunFrames(1)

	for _, c := range []struct{ name, want string }{
		{"display", "block"},
		{"position", "absolute"},
		{"background-color", "#0000001a"},
	} {
		got, ok := css.ComputedPseudoValue(doc, dialog, "backdrop", c.name)
		assert.True(t, ok, c.name)
		assert.Equal(t, c.want, got, c.name)
	}
	display, _ := css.ComputedValue(doc, dialog, "display")
	assert.Equal(t, "block", display, "the dialog itself, in the top layer")
	position, _ := css.ComputedValue(doc, dialog, "position")
	assert.Equal(t, "absolute", position, "the dialog itself, in the top layer")
}
