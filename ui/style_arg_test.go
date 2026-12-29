package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
)

func TestAStyleArgumentKeepsWhatEarlierArgumentsDeclared(t *testing.T) {
	child := html.Div(css.Style("height: 10px"))
	p := kit.Panel(kit.Padding(24), css.Style("width: 380px"), css.Style("padding-top: 4px"), child)
	assert.Equal(t, "width: 380px; padding-top: 4px", dom.StyleText(p), "the kit's padding is a setting, not text")

	d := usual.Document(kit.Theme())
	d.Body().Append(p)
	d.Layout(geom.V2(640, 400))
	assert.InDelta(t, 24, d.BorderBox(child).X-d.BorderBox(p).X, 1.5, "the padding stays beside the width")
	assert.InDelta(t, 4, d.BorderBox(child).Y-d.BorderBox(p).Y, 1.5, "a later declaration wins")
}
