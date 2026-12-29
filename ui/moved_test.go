package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
)

func TestANodeMovedToAnotherDocumentKeepsTheBoxItsNewOneGaveIt(t *testing.T) {
	from, to := usual.Document(), usual.Document()
	moved := html.Div(css.Style("width: 50px; height: 20px"))
	from.Body().Append(moved)
	from.Layout(geom.V2(200, 100))
	moved.Remove()
	to.Body().Append(moved)
	to.Layout(geom.V2(200, 100))
	from.Layout(geom.V2(200, 100))
	assert.Equal(t, float32(50), dom.BorderBoxOf(moved).W, "the old document laying out after leaves it alone")
}
