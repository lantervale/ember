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
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// What css reads through the door is what ui's own methods give, until the cut takes
// them away: before a frame, after one, and after a change no frame has shown.
func TestTheDoorReadsWhatUIReads(t *testing.T) {
	t.Parallel()
	item := ui.Div(ui.Class("item"), ui.Text("a word"))
	grid := ui.Div(ui.Class("grid"), item)
	doc := ui.NewDocument(css.CSS(`
:root { --gap: 4px }
.grid { display: grid; grid-template-columns: 40px 1fr; gap: var(--gap); width: 200px }
.item { transform: translate(50%, 10px) rotate(90deg); margin: 5%; position: relative; top: 10% }
.item::before { content: "x"; color: red }
.wide .item { padding-left: 7px }`))
	doc.Body().Append(grid)

	assertReadAlike(t, doc, grid, item)
	doc.Layout(geom.V2(400, 300))
	assertReadAlike(t, doc, grid, item)
	grid.AddClass("wide")
	assertReadAlike(t, doc, grid, item)

	padding, known := css.ComputedValue(doc, item, "padding-left")
	assert.True(t, known)
	assert.Equal(t, "7px", padding)
}

func TestTheDoorReadsAMovingValueAsUIDoes(t *testing.T) {
	t.Parallel()
	animated, changing := ui.Div(ui.Class("animated")), ui.Div(ui.Class("changing"))
	doc := ui.NewDocument(css.CSS(`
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
	assertReadAlike(t, doc, animated, changing)
}

func TestTheDoorReadsARegisteredPropertyAsUIDoes(t *testing.T) {
	t.Parallel()
	item := ui.Div()
	doc := ui.NewDocument(css.CSS(`div { --size: calc(1px + 2px) }`))
	doc.Body().Append(item)
	size := css.PropertyDefinition{Name: "--size", Syntax: "<length>", Initial: "0px"}
	require.NoError(t, css.RegisterProperty(doc, size))

	computed, known := css.ComputedValue(doc, item, "--size")

	assert.True(t, known)
	assert.Equal(t, "3px", computed)
	assertReadAlike(t, doc, item)
}

func assertReadAlike(t *testing.T, doc *ui.Document, elements ...*ui.Node) {
	t.Helper()
	for _, n := range elements {
		assert.Equal(t, doc.MatchedRules(n), css.MatchedRules(doc, n))

		all := css.ComputedStyle(doc, n)
		require.NotEmpty(t, all)
		assert.Equal(t, doc.ComputedStyle(n), all)

		for _, property := range append(all, css.Property{Name: "no-such-property"}) {
			want, wantKnown := doc.ComputedValue(n, property.Name)
			got, known := css.ComputedValue(doc, n, property.Name)
			assert.Equal(t, want, got, property.Name)
			assert.Equal(t, wantKnown, known, property.Name)

			want, wantKnown = doc.ComputedValueBeforeLayout(n, property.Name)
			got, known = css.ComputedValueBeforeLayout(doc, n, property.Name)
			assert.Equal(t, want, got, property.Name)
			assert.Equal(t, wantKnown, known, property.Name)
		}

		want, wantKnown := doc.ComputedPseudoValue(n, "before", "color")
		got, known := css.ComputedPseudoValue(doc, n, "before", "color")
		assert.Equal(t, want, got)
		assert.Equal(t, wantKnown, known)
	}
}

func TestAPropertyRegisteredEitherWayIsListedOnce(t *testing.T) {
	t.Parallel()
	doc := ui.NewDocument()
	size := css.PropertyDefinition{Name: "--size", Syntax: "<length>", Initial: "1px"}
	tint := css.PropertyDefinition{Name: "--tint", Syntax: "<color>", Initial: "red", Inherits: true}
	assert.Empty(t, css.RegisteredProperties(doc))

	require.NoError(t, css.RegisterProperty(doc, size))
	require.NoError(t, doc.RegisterProperty(tint))
	require.Error(t, css.RegisterProperty(doc, tint), "registered already")

	want := []css.PropertyDefinition{size, tint}
	assert.Equal(t, want, css.RegisteredProperties(doc))
	assert.Equal(t, want, doc.RegisteredProperties())
}

func TestASheetsTextIsReadAndChanged(t *testing.T) {
	t.Parallel()
	item := ui.Div()
	doc := ui.NewDocument()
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
