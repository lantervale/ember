package css_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// scripted is the declaration a script's typed OM sets, as light hands it to ember
// beside the attribute's text.
func scripted(t *testing.T, text string) css.Declaration {
	t.Helper()
	decls, warns := css.ParseInline(text, css.Browser(), css.Scripted())
	require.Empty(t, warns)
	require.Len(t, decls, 1)

	return decls[0]
}

// scriptedBox is a box in a body 400 px wide, given declaration as a script set it.
func scriptedBox(t *testing.T, declaration css.Declaration, args ...ui.Arg) (*ui.Document, *ui.Node) {
	t.Helper()
	args = append(args, ui.Styled(declaration), ui.Text("one"))
	box := html.Div(args...)
	doc := usual.Document(css.CSS("body { margin: 0; width: 400px } div { height: 50px }"))
	doc.Body().Append(box)
	doc.Layout(geom.V2(400, 300))

	return doc, box
}

// Chrome keeps a corner radius a script's typed OM sets below zero, where it holds a
// text's calc() to 0: the radius is read back as set, and drawn as 0.
func TestARadiusAScriptSetsBelowZeroIsKept(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ property, value, flow, corner, want string }{
		{"border-top-left-radius", "calc(-3.14%)", "", "border-top-left-radius", "-3.14%"},
		{"border-top-left-radius", "calc(-30px)", "", "border-top-left-radius", "-30px"},
		{"border-bottom-right-radius", "calc(-3.14%)", "", "border-bottom-right-radius", "-3.14%"},
		{"border-end-end-radius", "calc(-3.14%)", "", "border-bottom-right-radius", "-3.14%"},
		{"border-end-end-radius", "calc(-3.14%)", "direction: rtl", "border-bottom-left-radius", "-3.14%"},
		{"border-end-end-radius", "calc(-3.14%)", "writing-mode: vertical-rl", "border-bottom-left-radius", "-3.14%"},
		{"border-top-left-radius", "calc(-30px) calc(-3.14%)", "", "border-top-left-radius", "-30px -3.14%"},
		{"border-top-left-radius", "calc(10px - 40px)", "", "border-top-left-radius", "-30px"},
		{"border-top-left-radius", "calc(2em)", "", "border-top-left-radius", "32px"},
	} {
		t.Run(c.property+" "+c.value+" "+c.flow, func(t *testing.T) {
			t.Parallel()
			var args []ui.Arg
			if c.flow != "" {
				args = append(args, css.Style(c.flow))
			}
			doc, box := scriptedBox(t, scripted(t, c.property+": "+c.value), args...)

			got, known := css.ComputedValue(doc, box, c.corner)

			assert.True(t, known)
			assert.Equal(t, c.want, got)
			assert.Empty(t, doc.Warnings())
		})
	}
}

// Every other property holds a script's value below zero to 0, as it holds a
// calculation, which is what Chrome computes for them.
func TestAScriptsValueBelowZeroIsHeldToZeroButForARadius(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ property, value, want string }{
		{"width", "calc(-30px)", "0px"},
		{"padding-left", "calc(-3.14%)", "0%"},
		{"row-gap", "calc(-30px)", "0px"},
		{"flex-basis", "calc(-3.14%)", "0%"},
	} {
		t.Run(c.property+" "+c.value, func(t *testing.T) {
			t.Parallel()
			doc, box := scriptedBox(t, scripted(t, c.property+": "+c.value))

			got, _ := css.ComputedValueBeforeLayout(doc, box, c.property)

			assert.Equal(t, c.want, got)
		})
	}
}

// The same text read as a style attribute's is a calculation, held to 0.
func TestATextsCalculationBelowZeroIsStillHeldToZero(t *testing.T) {
	t.Parallel()
	decls, warns := css.ParseInline("border-top-left-radius: calc(-3.14%)", css.Browser())
	require.Empty(t, warns)
	doc, box := scriptedBox(t, decls[0])

	got, _ := css.ComputedValue(doc, box, "border-top-left-radius")

	assert.Equal(t, "0%", got)
}

// A corner moving from a script's radius below zero starts there, so it stays square
// until the movement passes 0, as Chrome's does. The script then writes the attribute,
// which wins over its setting, written last.
func TestACornerMovingFromAScriptsRadiusBelowZeroStartsThere(t *testing.T) {
	t.Parallel()
	box := html.Div(ui.Styled(scripted(t, "border-top-left-radius: calc(-60px)")), ui.Text("one"))
	doc := usual.Document(css.CSS(`
body { margin: 0; width: 400px }
div { height: 50px; transition: border-top-left-radius 1s linear }`))
	doc.Body().Append(box)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)

	css.SetStyle(box, "border-top-left-radius: 60px")
	w.RunFrames(1)

	// The frame after each seek moves it on by a sixtieth of a second, 2 px.
	for elapsed, want := range map[float32]float64{0.25: 0, 0.5: 0, 0.75: 30} {
		require.True(t, doc.SeekTransition(box, "border-top-left-radius", elapsed))
		w.RunFrames(1)

		got, _ := css.ComputedValue(doc, box, "border-top-left-radius")
		assert.InDelta(t, want, pixelsOf(t, got), 2.5, "at %v s", elapsed)
	}
}

// pixelsOf is the number of a computed length in px.
func pixelsOf(t *testing.T, text string) float64 {
	t.Helper()
	number, err := strconv.ParseFloat(strings.TrimSuffix(text, "px"), 64)
	require.NoError(t, err, text)

	return number
}

// A script's radius stands beside the attribute's text, which reads back as it was
// written; the attribute written again wins, as any style written last does.
func TestAScriptsRadiusStandsBesideTheAttributesText(t *testing.T) {
	t.Parallel()
	box := html.Div(css.Style("border-top-left-radius: calc(-30px)"), ui.Text("one"))
	doc := usual.Document(css.CSS("body { margin: 0; width: 400px }"))
	doc.Body().Append(box)
	doc.Layout(geom.V2(400, 300))

	ui.SetStyled(box, scripted(t, "border-top-left-radius: calc(-30px)"))
	doc.Layout(geom.V2(400, 300))
	kept, _ := css.ComputedValue(doc, box, "border-top-left-radius")
	text := dom.StyleText(box)

	css.SetStyle(box, "border-top-left-radius: 5px")
	doc.Layout(geom.V2(400, 300))
	rewritten, _ := css.ComputedValue(doc, box, "border-top-left-radius")

	assert.Equal(t, "-30px", kept)
	assert.Equal(t, "border-top-left-radius: calc(-30px)", text)
	assert.Equal(t, "5px", rewritten)
}
