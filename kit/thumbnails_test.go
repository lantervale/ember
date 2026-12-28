package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

func files() (*ui.Node, []*ui.Node) {
	var cells []*ui.Node
	for _, n := range []string{"flags", "floor", "props", "walls", "old", "dungeon"} {
		cells = append(cells, kit.Thumbnail(n, ""))
	}
	kit.SetDimmed(cells[5], true)
	args := []ui.Arg{css.Style("height: 260px")}
	for _, c := range cells {
		args = append(args, c)
	}
	return kit.Thumbnails(args...), cells
}

func TestThumbnailsLayTheirCellsOutInLines(t *testing.T) {
	g, cells := files()
	show(t, g)
	assert.Equal(t, float32(108), dom.BorderBoxOf(cells[0]).W, "118 a cell, 5 of margin each side")
	assert.Equal(t, float32(102), dom.BorderBoxOf(cells[0]).H)
	assert.Equal(t, dom.BorderBoxOf(cells[0]).Y, dom.BorderBoxOf(cells[2]).Y, "three to a line in 400 points")
	assert.Greater(t, dom.BorderBoxOf(cells[3]).Y, dom.BorderBoxOf(cells[0]).Y)
}

func TestThumbnailsSelectByClickAndActivateByADoubleClick(t *testing.T) {
	g, cells := files()
	s := show(t, g)
	changed, submitted := watch[ui.Changed](s), watch[ui.Submitted](s)
	s.click(cells[1])
	assert.Equal(t, 1, s.doc.Selected(g))
	require.Len(t, *changed, 1)
	assert.Same(t, g, (*changed)[0].Node)
	s.click(cells[1])
	assert.Len(t, *submitted, 1)
	s.click(cells[5])
	assert.Equal(t, 1, s.doc.Selected(g), "a dimmed cell can't be selected")
	assert.Equal(t, automation.RoleSelect, s.element(t, "props").Role)
}

func TestThumbnailsAreWalkedALineAtATime(t *testing.T) {
	g, cells := files()
	s := show(t, g)
	s.click(cells[0])
	s.key(input.KeyRight)
	assert.Equal(t, 1, s.doc.Selected(g))
	s.key(input.KeyDown)
	assert.Equal(t, 4, s.doc.Selected(g), "a line down")
	submitted := watch[ui.Submitted](s)
	s.key(input.KeyEnter)
	assert.Len(t, *submitted, 1)
}

func TestThumbnailSizeSetsTheCells(t *testing.T) {
	g := kit.Thumbnails(kit.ThumbnailSize(80, 90), kit.Thumbnail("a", ""))
	show(t, g)
	assert.Equal(t, float32(70), dom.BorderBoxOf(g.Children()[0]).W)
	assert.Equal(t, float32(80), dom.BorderBoxOf(g.Children()[0]).H)
}
