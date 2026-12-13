package twod //nolint:testpackage // white-box: shares twod's test helpers, reaches unexported state

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
)

// named draws a picture under a name, one in it under another, and one
// after both under the name there was before.
type named struct{ Item }

func (n *named) Draw(c *Canvas) {
	before := c.NamePictures("backdrop div.hero")
	c.BeginPicture()
	c.Rect(geom.Rect{W: 20, H: 10}, color.White)
	outer := c.NamePictures("filter span")
	c.BeginPicture()
	c.Rect(geom.Rect{W: 5, H: 5}, color.White)
	c.DrawPicture(c.EndPicture(0))
	c.NamePictures(outer)
	c.DrawPicture(c.EndPicture(0))
	c.NamePictures(before)
	c.BeginPicture()
	c.Rect(geom.Rect{W: 2, H: 2}, color.White)
	c.DrawPicture(c.EndPicture(0))
}

func TestAPicturesPassIsNamedAsTheCanvasWasToldWhenItBegan(t *testing.T) {
	w, win, _ := app()
	win.Add(Build(&named{Item: Base()}, "named"))
	w.RunFrames(1)

	var names []string
	for _, p := range draw.PassesFor(w, win) {
		names = append(names, p.Name)
	}
	require.Len(t, names, 3)
	assert.ElementsMatch(t, []string{"backdrop div.hero", "filter span", "picture"}, names)
}

// backdropped is a picture begun unnamed, then shown through an effect
// while the canvas names pictures after what asks for the effect, as a
// backdrop filter shows what is under it.
type backdropped struct{ Item }

func (b *backdropped) Draw(c *Canvas) {
	c.BeginPicture()
	c.Rect(geom.Rect{W: 20, H: 10}, color.White)
	under := c.EndPicture(0)
	before := c.NamePictures("div#hero")
	c.DrawPicture(under, c.Effect(tint))
	c.NamePictures(before)
}

func TestAPictureShownThroughEffectsIsNamedAfterWhatAskedForThem(t *testing.T) {
	w, win, _ := app()
	win.Add(Build(&backdropped{Item: Base()}, "backdropped"))
	w.RunFrames(1)

	passes := draw.PassesFor(w, win)
	require.Len(t, passes, 1)
	assert.Equal(t, "div#hero", passes[0].Name, "its effects cost the element that asked for them")
}
