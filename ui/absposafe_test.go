package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestASafeAbsoluteBoxThatOverflowsStaysInItsContainingBlock(t *testing.T) {
	item := html.Div(css.Style("position: absolute; inset: 5px; margin: 10px; width: 30px; height: 30px; " +
		"box-sizing: content-box; justify-self: safe end"))
	container := html.Div(css.Style("position: relative; display: inline-block; width: 40px; height: 40px; " +
		"border: solid 4px; box-sizing: content-box"))
	container.Append(item)
	d := usual.Document()
	d.Body().Append(container)
	d.Layout(geom.V2(800, 600))

	got, ok := d.BoxesOf(item)
	require.True(t, ok)
	cb, _ := d.BoxesOf(container)

	assert.InDelta(t, 10, got.Border.X-cb.Padding.X, 0.01, "its margin box from the containing block's start")
}
