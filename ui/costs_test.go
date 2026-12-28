package ui_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// costedPage is a Document of a few hundred styled lines in a window.
func costedPage() (*world.World, *ui.Document) {
	win := platform.NewWindow(platform.Size(400, 300))
	doc := usual.Document()
	for i := range 300 {
		line := html.P(embercss.Style("color: rgb(10, 20, 30); padding: 2px"), ui.Text(fmt.Sprint("line ", i)))
		doc.Body().Append(line)
	}
	win.Add(doc)
	w := ember.New().AddEntities(win)
	return w, doc
}

func TestAFirstFrameCostsStyleLayoutAndPaint(t *testing.T) {
	w, doc := costedPage()
	w.RunFrames(1)
	costs := doc.Costs()
	assert.Positive(t, costs.Style)
	assert.Positive(t, costs.Layout)
	assert.Positive(t, costs.Paint)
}

func TestTheCostsAreThoseOfTheLastFrameAlone(t *testing.T) {
	w, doc := costedPage()
	w.RunFrames(1)
	first := doc.Costs()
	w.RunFrames(3)
	still := doc.Costs()
	assert.Less(t, still.Style, first.Style, "a frame where nothing changed styles nothing again")
	assert.Less(t, still.Layout, first.Layout, "and lays nothing out again")
}

func TestAFrameCountsTheElementsItRestyledAndTheBoxesItLaidOut(t *testing.T) {
	w, doc := costedPage()
	w.RunFrames(1)
	first := doc.Costs()
	assert.GreaterOrEqual(t, first.Restyled, 300, "every line, styled the first time")
	assert.GreaterOrEqual(t, first.LaidOut, 300)

	w.RunFrames(2)
	still := doc.Costs()
	assert.Zero(t, still.Restyled, "a frame where nothing changed restyles nothing")
	assert.Zero(t, still.LaidOut)

	embercss.SetStyle(doc.Body().Children()[0], "color: red")
	w.RunFrames(1)
	changed := doc.Costs()
	assert.Positive(t, changed.Restyled)
	assert.Less(t, changed.Restyled, 300, "the line changed and what inherits from it, not the page")
}

func TestAFrameCountsThePicturesThatArrivedInIt(t *testing.T) {
	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, image.NewNRGBA(image.Rect(0, 0, 4, 4))))
	win := platform.NewWindow(platform.Size(400, 300))
	doc := usual.Document(ui.FetchImages(func(string, ui.RequestModifiers) ([]byte, error) { return file.Bytes(), nil }))
	doc.Body().Append(html.Img(ui.Attr("src", "dot.png")))
	win.Add(doc)
	w := ember.New().AddEntities(win)

	arrived := 0
	until := time.Now().Add(5 * time.Second)
	for arrived == 0 && time.Now().Before(until) {
		w.RunFrames(1)
		arrived += doc.Costs().Pictures
	}
	assert.Equal(t, 1, arrived)
	w.RunFrames(2)
	assert.Zero(t, doc.Costs().Pictures, "and none after")
}

func TestAPictureDecodedOnTheFrameCountsItsTime(t *testing.T) {
	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, image.NewNRGBA(image.Rect(0, 0, 256, 256))))
	address := "data:image/png;base64," + base64.StdEncoding.EncodeToString(file.Bytes())
	win := platform.NewWindow(platform.Size(400, 300))
	doc := usual.Document()
	doc.Body().Append(html.Img(ui.Attr("src", address)))
	win.Add(doc)
	w := ember.New().AddEntities(win)

	w.RunFrames(1)
	costs := doc.Costs()
	assert.Equal(t, 1, costs.Pictures)
	assert.Positive(t, costs.Decode, "a data: picture is decoded on the frame")
	w.RunFrames(1)
	assert.Zero(t, doc.Costs().Decode, "once")
}

func TestAFramesRunsTellWhenEachPartRanAndForHowLong(t *testing.T) {
	w, doc := costedPage()
	w.RunFrames(1)
	spans := doc.Costs().Runs
	var kinds []string
	for i, s := range spans {
		kinds = append(kinds, s.Kind)
		assert.Positive(t, s.Took, "%s", s.Kind)
		if i > 0 {
			assert.False(t, s.Began.Before(spans[i-1].Began), "%s begins after %s", s.Kind, spans[i-1].Kind)
		}
	}
	require.NotEmpty(t, kinds)
	assert.Contains(t, kinds, "style")
	assert.Contains(t, kinds, "layout")
	assert.Equal(t, "paint", kinds[len(kinds)-1], "the frame ends painting")
	for _, s := range spans {
		if s.Kind != "style" || s.Parent == 0 {
			continue
		}
		parent := spans[s.Parent-1]
		assert.Equal(t, "layout", parent.Kind, "a style worked out for a layout is within it")
		assert.False(t, s.Began.Before(parent.Began))
		assert.LessOrEqual(t, s.Took, parent.Took)
	}

	w.RunFrames(1)
	assert.NotEqual(t, spans[0].Began, doc.Costs().Runs[0].Began, "each frame its own")
}

// profiledPage is a hero section of a few lines and, in view under it, a
// card in a stacking context of its own.
func profiledPage() (*world.World, *ui.Document) {
	win := platform.NewWindow(platform.Size(400, 300))
	doc := usual.Document()
	hero := html.Section(ui.ID("hero"))
	for i := range 5 {
		hero.Append(html.P(ui.Text(fmt.Sprint("line ", i))))
	}
	card := html.Div(ui.Class("card"), embercss.Style("position: relative; z-index: 1; opacity: 0.9"), ui.Text("card"))
	doc.Body().Append(hero, card)
	win.Add(doc)
	w := ember.New().AddEntities(win)
	return w, doc
}

// named are the names of runs of kind with a parent, by name.
func named(runs []ui.Run, kind string) map[string]ui.Run {
	out := map[string]ui.Run{}
	for _, r := range runs {
		if r.Kind == kind && r.Parent != 0 && r.Name != "" {
			out[r.Name] = r
		}
	}
	return out
}

func TestAProfiledFrameTimesItsSubtreesAndStackingContexts(t *testing.T) {
	w, doc := profiledPage()
	doc.Profile(true)
	w.RunFrames(1)
	runs := doc.Costs().Runs
	laid := named(runs, "layout")
	require.Contains(t, laid, "section#hero", "the hero's subtree laid out under the frame's layout")
	hero := laid["section#hero"]
	assert.Equal(t, "layout", runs[hero.Parent-1].Kind)
	painted := named(runs, "paint")
	assert.Contains(t, painted, "div.card", "the card's stacking context painted under the frame's paint")

	doc.Profile(false)
	embercss.SetStyle(doc.Body().Children()[0], "padding: 1px")
	w.RunFrames(1)
	assert.Empty(t, named(doc.Costs().Runs, "layout"), "nothing under the layout once it stops")
}

func TestAFrameNamesTheRestylesOfTheWholePageByTheirCause(t *testing.T) {
	w, doc := costedPage()
	w.RunFrames(2)
	assert.Nil(t, doc.Costs().WholeRestyles, "a frame where nothing changed restyles nothing whole")

	embercss.AddSheet(doc, "@font-face { font-family: Own; src: url(own.ttf) } p { color: green }")
	w.RunFrames(1)
	assert.Equal(t, []string{cascade.WholeSheets}, doc.Costs().WholeRestyles,
		"a sheet with a @font-face reaches further than its keys: the page restyles whole")

	w.RunFrames(1)
	assert.Nil(t, doc.Costs().WholeRestyles, "the next frame has none")
}
