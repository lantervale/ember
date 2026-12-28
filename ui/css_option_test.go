package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestASheetWrittenInTheCodeStylesTheDocument(t *testing.T) {
	box := html.Div(ui.ID("box"))
	d := usual.Document(css.CSS(`#box { width: 120px; height: 30px; }`))
	d.Body().Append(box)
	d.Layout(geom.V2(300, 200))
	assert.Equal(t, float32(120), d.BorderBox(box).W)
	assert.Equal(t, float32(30), d.BorderBox(box).H)
	assert.Empty(t, d.Warnings())
}

func TestByIDFindsAnElementByItsID(t *testing.T) {
	save := html.Button(ui.ID("save"), ui.Text("Save"))
	d := usual.Document()
	d.Body().Append(html.Div(html.Div(save)))
	assert.Same(t, save, d.ByID("save"))
	assert.Nil(t, d.ByID("missing"))

	other := html.Button(ui.ID("other"))
	d.Body().Append(other)
	require.Same(t, other, d.ByID("other"), "an element appended later")
	other.Remove()
	assert.Nil(t, d.ByID("other"), "an element removed")
}
