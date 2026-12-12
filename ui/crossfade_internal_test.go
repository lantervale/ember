package ui

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/stretchr/testify/require"
)

func TestACrossFadeComposesItsPicturesAtTheirShares(t *testing.T) {
	green := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for i := range green.Pix {
		green.Pix[i] = 0
	}
	for p := 0; p < 4*2; p++ {
		green.Pix[p*4+1], green.Pix[p*4+3] = 255, 255
	}
	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, green))
	url := "data:image/png;base64," + base64.StdEncoding.EncodeToString(file.Bytes())
	d := NewDocument()

	tex := d.image(`cross-fade(url("` + url + `") 50%, #ff0000 50%)`)

	require.NotNil(t, tex)
	assert.Equal(t, image.Pt(4, 2), tex.Image.Bounds().Size(), "sized as the one picture with a size")
	got, ok := color.RGBAModel.Convert(tex.Image.At(1, 1)).(color.RGBA)
	require.True(t, ok)
	assert.InDelta(t, 128, int(got.R), 1, "half the red")
	assert.InDelta(t, 128, int(got.G), 1, "half the green")
	assert.Equal(t, uint8(255), got.A, "the two halves make a whole")
	assert.Empty(t, d.Warnings())
}

func TestACrossFadeOfColoursAloneHasTheDefaultSize(t *testing.T) {
	d := NewDocument()

	tex := d.image("cross-fade(#ff0000 20%, #0000ff 20%)")

	require.NotNil(t, tex)
	assert.Equal(t, image.Pt(300, 150), tex.Image.Bounds().Size())
	got, ok := color.RGBAModel.Convert(tex.Image.At(0, 0)).(color.RGBA)
	require.True(t, ok)
	assert.InDelta(t, 102, int(got.A), 1, "two fifths of a whole, the rest clear")
}

func TestAComposedCrossFadeLandsAsAPictureDoes(t *testing.T) {
	d := NewDocument()

	d.image("cross-fade(#ff0000 50%, #0000ff 50%)")

	assert.Equal(t, []string{"cross-fade(#ff0000 50%, #0000ff 50%)"}, d.composedNew, "noted for the next landing")
	d.landImages()
	assert.Empty(t, d.composedNew, "landed")
}

func TestACrossFadeOfAPictureOfShapesIsComposedAtOnce(t *testing.T) {
	d := NewDocument()
	shapes := "data:image/x-shapes,SHAPES w=40 h=20"

	tex := d.image(`cross-fade(url("` + shapes + `") 75%, #ff0000 25%)`)

	require.NotNil(t, tex, "the shapes are drawn now, not off the frame")
	assert.Equal(t, image.Pt(40, 20), tex.Image.Bounds().Size(), "sized as the one picture with a size")
	got, ok := color.RGBAModel.Convert(tex.Image.At(10, 10)).(color.RGBA)
	require.True(t, ok)
	assert.InDelta(t, 64, int(got.R), 1, "a quarter red over the clear shapes")
	assert.InDelta(t, 64, int(got.A), 1)
	assert.Empty(t, d.Warnings())
}

func TestAGeneratedCrossFadeOfShapesIsSizedAtItsFirstLayout(t *testing.T) {
	d := shapesDoc(`div::before { content: cross-fade(url("a.shapes") 75%, url("b.shapes") 25%) }`,
		map[string][]byte{"a.shapes": []byte("w=400 h=400"), "b.shapes": []byte("w=300 h=200")})
	box := Div()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	before := dom.Data(box).Before
	require.NotNil(t, before, "a ::before")
	require.Len(t, before.Children(), 1, "its picture")
	got := before.Children()[0].Box()

	assert.Equal(t, geom.V2(375, 350), geom.V2(got.W, got.H), "the pictures' sizes weighted by their shares")
	assert.Empty(t, d.Warnings())
}
