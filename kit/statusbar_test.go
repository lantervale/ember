package kit_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
	"github.com/stretchr/testify/assert"
)

func TestAStatusBarReadsItsTextAndDotsUnsavedWork(t *testing.T) {
	zoom := kit.Label("100%")
	bar := kit.StatusBar("walls.tsj · 41 tiles · 3 shapes", zoom)
	css.SetStyle(bar, "width: 300px")
	s := show(t, bar)
	assert.Equal(t, "walls.tsj · 41 tiles · 3 shapes", kit.Status(bar))
	assert.False(t, kit.Dot(bar))
	text := bar.Children()[0]
	assert.Greater(t, s.doc.BorderBox(zoom).X, s.doc.BorderBox(text).X, "added elements come after the text")

	kit.SetDot(bar, true)
	kit.SetStatus(bar, "props.tsj · 42 tiles · edited")
	s.frames(2)
	assert.True(t, kit.Dot(bar))
	dot := bar.Children()[2]
	assert.Greater(t, s.doc.BorderBox(dot).W, float32(0), "the dot shows while something is unsaved")
	assert.Greater(t, s.doc.BorderBox(dot).X, s.doc.BorderBox(zoom).X, "at the bar's right")
	assert.Equal(t, "props.tsj · 42 tiles · edited", kit.Status(bar))
	assert.InDelta(t, s.doc.BorderBox(bar).X+s.doc.BorderBox(bar).W, s.doc.BorderBox(dot).X+s.doc.BorderBox(dot).W+2,
		0.01, "its margin box ends the bar")

	kit.SetDot(bar, false)
	s.frames(2)
	assert.Zero(t, s.doc.BorderBox(bar.Children()[2]).W)
}

func TestALongStatusIsCutAtItsEnd(t *testing.T) {
	bar := kit.StatusBar("rooms-of-the-long-forgotten-ossuary.tsj · 412 tiles · 38 shapes · edited")
	css.SetStyle(bar, "width: 200px")
	show(t, bar)
	text := bar.Children()[0]
	assert.LessOrEqual(t, dom.BorderBoxOf(text).X+dom.BorderBoxOf(text).W, dom.BorderBoxOf(bar).X+dom.BorderBoxOf(bar).W,
		"the text stays in the bar")
}

func TestAStatusBarTakesArgs(t *testing.T) {
	zoom := kit.Label("100%")
	bar := kit.StatusBar("ready", ui.ID("status"), ui.Class("kit-compact"), zoom)
	assert.Equal(t, "status", bar.ID())
	assert.True(t, bar.HasClass("kit-compact"))
	c := bar.Children()
	assert.Equal(t, zoom, c[1])
	assert.True(t, c[len(c)-1].HasClass("kit-status-dot"), "the dot stays last")
}

func TestAProgramAlwaysChangesAStatusBar(t *testing.T) {
	bar := kit.StatusBar("ready", ui.Styled(style.Set(kit.MutedColor, style.RGB(0, 0, 255)), style.Gap(style.Px(20))))
	s := show(t, bar)

	assert.Equal(t, "#0000ff", computed(s, bar.Children()[0], "color"))
	assert.Equal(t, "20px", computed(s, bar, "column-gap"))
}
