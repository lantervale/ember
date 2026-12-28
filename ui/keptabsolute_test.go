package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// A badge the page places (position: absolute; top: 0) in a wrapper whose own layout is
// kept: content above grows, the wrapper moves down, the badge stays at the top (#1594).
func TestABadgeStaysAtThePagesTopWhenContentAboveGrows(t *testing.T) {
	badge := html.Div(css.Style("position: absolute; top: 0; left: 0; width: 50px; height: 10px"))
	wrapper := html.Div(badge, html.P(ui.Text("some words in the wrapper")))
	spacer := html.Div(css.Style("height: 40px"))
	l := liveDoc(t, spacer, wrapper)
	badgeBefore, ok := l.doc.BoxOf(badge)
	require.True(t, ok)
	wrapperBefore, _ := l.doc.BoxOf(wrapper)

	spacer.SetAttr("style", "height: 100px")
	l.frames(2)

	wrapperAfter, _ := l.doc.BoxOf(wrapper)
	assert.Equal(t, wrapperBefore.Y+60, wrapperAfter.Y, "the wrapper moved down with the spacer")
	badgeAfter, _ := l.doc.BoxOf(badge)
	assert.Equal(t, badgeBefore.Y, badgeAfter.Y, "the badge stays at the page's top")
}
