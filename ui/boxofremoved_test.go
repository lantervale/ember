package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// A node out of the Document has no box, though no layout ran since its
// ancestor was taken out: a script reads a size of 0 there. From WPT's
// auto-006.
func TestANodeOutOfTheDocumentHasNoBox(t *testing.T) {
	doc := usual.Document()
	target := html.Div(css.Style("width: 100px; height: 50px"))
	parent := html.Div(target)
	doc.Body().Append(parent)
	doc.Layout(geom.V2(800, 600))

	doc.Body().Remove(parent)

	_, laid := doc.BoxOf(target)
	assert.False(t, laid)
	_, laid = doc.BoxesOf(target)
	assert.False(t, laid)
}
