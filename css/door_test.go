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
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// What css reads through the door is what ui's own methods give, until the cut takes
// them away: before a frame, after one, and after a change no frame has shown.
func TestTheDoorReadsWhatUIReads(t *testing.T) {
	t.Parallel()
	item := html.Div(ui.Class("item"), ui.Text("a word"))
	grid := html.Div(ui.Class("grid"), item)
	doc := usual.Document(css.CSS(`
:root { --gap: 4px }
.grid { display: grid; grid-template-columns: 40px 1fr; gap: var(--gap); width: 200px }
.item { transform: translate(50%, 10px) rotate(90deg); margin: 5%; position: relative; top: 10% }
.item::before { content: "x"; color: red }
.wide .item { padding-left: 7px }`))
	doc.Body().Append(grid)

	doc.Layout(geom.V2(400, 300))
	grid.AddClass("wide")

	padding, known := css.ComputedValue(doc, item, "padding-left")
	assert.True(t, known)
	assert.Equal(t, "7px", padding)
}

func TestTheDoorReadsAMovingValueAsUIDoes(t *testing.T) {
	t.Parallel()
	animated, changing := html.Div(ui.Class("animated")), html.Div(ui.Class("changing"))
	doc := usual.Document(css.CSS(`
div { width: 10px }
.changing { transition: width 1000ms linear }
.wide { width: 50px }`))
	doc.Body().Append(animated, changing)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)

	frames := []css.ScriptKeyframe{
		{Offset: 0, Declarations: "width: 0px"},
		{Offset: 1, Declarations: "width: 200px"},
	}
	timing := css.ScriptTiming{Duration: 100, Iterations: 1, Fill: "forwards", Easing: "linear"}
	css.Animate(doc, animated, frames, timing).Seek(25, true)
	changing.AddClass("wide")
	w.RunFrames(1)
	require.True(t, doc.SeekTransition(changing, "width", 0.5))
	w.RunFrames(1)

	assert.Equal(t, "50px", width(t, doc, animated))
	between, err := strconv.ParseFloat(strings.TrimSuffix(width(t, doc, changing), "px"), 64)
	require.NoError(t, err)
	assert.InDelta(t, 30, between, 2)
}

func TestTheDoorReadsARegisteredPropertyAsUIDoes(t *testing.T) {
	t.Parallel()
	item := html.Div()
	doc := usual.Document(css.CSS(`div { --size: calc(1px + 2px) }`))
	doc.Body().Append(item)
	size := css.PropertyDefinition{Name: "--size", Syntax: "<length>", Initial: "0px"}
	require.NoError(t, css.RegisterProperty(doc, size))

	computed, known := css.ComputedValue(doc, item, "--size")

	assert.True(t, known)
	assert.Equal(t, "3px", computed)
}

func TestAPropertyRegisteredEitherWayIsListedOnce(t *testing.T) {
	t.Parallel()
	doc := usual.Document()
	size := css.PropertyDefinition{Name: "--size", Syntax: "<length>", Initial: "1px"}
	tint := css.PropertyDefinition{Name: "--tint", Syntax: "<color>", Initial: "red", Inherits: true}
	assert.Empty(t, css.RegisteredProperties(doc))

	require.NoError(t, css.RegisterProperty(doc, size))
	require.NoError(t, css.RegisterProperty(doc, tint))
	require.Error(t, css.RegisterProperty(doc, tint), "registered already")

	want := []css.PropertyDefinition{size, tint}
	assert.Equal(t, want, css.RegisteredProperties(doc))
}

func TestASheetsTextIsReadAndChanged(t *testing.T) {
	t.Parallel()
	item := html.Div()
	doc := usual.Document()
	doc.Body().Append(item)
	last := css.AddSheet(doc, `div { width: 3px }`)
	css.InsertSheet(doc, last, `div { width: 5px; height: 5px }`, css.InMedia("screen"))
	first := doc.StyleSheets()[0]

	assert.Equal(t, "screen", css.MediaText(first))
	assert.Equal(t, `div { width: 3px }`, css.Text(last))
	assert.Equal(t, "3px", width(t, doc, item))

	require.NoError(t, css.InsertRule(last, 1, `div { width: 9px }`))
	assert.Equal(t, "9px", width(t, doc, item))

	css.Replace(last, `div { color: red }`)
	assert.Equal(t, "5px", width(t, doc, item))

	css.SetMedia(first, "print")
	assert.NotEqual(t, "5px", width(t, doc, item))
}
