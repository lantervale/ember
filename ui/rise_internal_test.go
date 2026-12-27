package ui

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/cull"
	"github.com/lantervale/ember/ui/paint"
	"github.com/stretchr/testify/assert"
)

func TestABoxALineClampStartsToHideStacksWithWhatItHolds(t *testing.T) {
	defer cull.Set(cull.Check, func(what string) { t.Error(what) })()
	d := usualDocument(sheetText(`
.clamp { line-clamp: 2; white-space: pre; }
.faint { opacity: 0.5; float: left; width: 50px; height: 20px; }
.high { position: relative; z-index: 5; }
`))
	said := dom.NewText("one")
	d.Body().Append(Div(Class("clamp"),
		P(said),
		Div(Class("faint"), Div(Class("high"), Text("held"))),
		P(Text("last"))))
	size := geom.V2(400, 300)
	d.Layout(size)
	paint.Inked(d.inked())

	said.SetText("one\ntwo\nthree")
	d.Layout(size)
	paint.Inked(d.inked())
	assert.True(t, d.tree.InkKept)
}
