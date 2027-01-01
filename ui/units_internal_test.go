package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/lantervale/ember/geom"
)

func TestLengthsOfTheViewportFollowIt(t *testing.T) {
	box, plain := Div(Class("half")), Div(Class("plain"))
	d := usualDocument(
		sheetText(`body { margin: 0; } .half { width: 50vw; height: 10vh; } .plain { width: min(100%, 300px); }`),
	)
	d.Body().Append(box, plain)
	d.Layout(geom.V2(400, 300))
	assert.Equal(t, geom.V2(200, 30), geom.V2(d.BorderBox(box).W, d.BorderBox(box).H))
	assert.InDelta(t, 300, d.BorderBox(plain).W, 0.001)

	d.Layout(geom.V2(200, 600))
	assert.Equal(t, geom.V2(100, 60), geom.V2(d.BorderBox(box).W, d.BorderBox(box).H))
	assert.InDelta(t, 200, d.BorderBox(plain).W, 0.001)
}

func TestAViewportThatChangesStylesNothingWhereNoLengthReadsIt(t *testing.T) {
	d := usualDocument(sheetText(`div { width: 50%; height: 2em; }`))
	d.Body().Append(Div(), Div())
	d.Layout(geom.V2(400, 300))
	styled := d.trans.Restyled()
	d.Layout(geom.V2(500, 300))
	assert.Equal(t, styled, d.trans.Restyled())
}

func TestLengthsOfAFontFollowTheFontThatLands(t *testing.T) {
	held := make(chan struct{})
	d := usualDocument(FetchFonts(noneHeld(func(string, string) ([]byte, error) {
		<-held
		return gomono.TTF, nil
	})), sheetText(`@font-face { font-family: Landing; src: url(landing.ttf); }
div { font: 20px Landing; width: 10ch; height: 5px; }`))
	box := Div(Text("0"))
	d.Body().Append(box)
	d.Layout(geom.V2(400, 300))
	before := d.BorderBox(box).W
	require.Positive(t, before)

	close(held)
	d.pageFonts.Wait()
	d.Layout(geom.V2(400, 300))
	assert.InDelta(t, 10*0.6*20, d.BorderBox(box).W, 0.05, "ten zeros of the font that landed")
	assert.NotEqual(t, before, d.BorderBox(box).W)
}
