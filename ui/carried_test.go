package ui_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// titled is a page whose tip shows, and the tip.
func titled(t *testing.T) (*live, *ui.Node) {
	t.Helper()
	row, link, _ := titledRow()
	l := liveDoc(t, row)
	l.rest(l.doc.BorderBox(link).Center(), 40)
	tip := l.doc.TitleTip()
	require.NotNil(t, tip)

	return l, tip
}

func shownValue(l *live, n *ui.Node, property string) string {
	value, _ := css.ComputedValue(l.doc, n, property)

	return value
}

func TestATitlesTipIsNoneOfThePagesNodes(t *testing.T) {
	l, tip := titled(t)

	root := l.doc.Body().Parent()
	assert.False(t, slices.Contains(root.Children(), tip))
	dom.Walk(root, func(n *ui.Node) bool {
		assert.NotSame(t, tip, n)
		return true
	})
	assert.Positive(t, l.doc.BorderBox(tip).W, "it is laid out all the same")
}

func TestATipThatShowsLeavesTheLastChildTheLast(t *testing.T) {
	l, _ := titled(t)
	css.AddSheet(l.doc, "body:last-child { padding-left: 7px }")
	l.frames(2)

	assert.Equal(t, "7px", shownValue(l, l.doc.Body(), "padding-left"))
}

func TestASheetAddedWhileATipShowsStylesIt(t *testing.T) {
	l, tip := titled(t)
	before := l.doc.BorderBox(tip)
	css.AddSheet(l.doc, ".ember-title-tip { padding: 20px; color: #0f0 }")
	l.frames(2)

	assert.Greater(t, l.doc.BorderBox(tip).H, before.H)
	assert.Equal(t, "#0f0", shownValue(l, tip, "color"))
}

func TestATipInheritsFromThePagesRoot(t *testing.T) {
	l, tip := titled(t)
	css.AddSheet(l.doc, "html { letter-spacing: 3px }")
	l.frames(2)

	assert.Equal(t, "3px", shownValue(l, tip, "letter-spacing"))
}

func TestATipThatHidesIsNoLongerDrawn(t *testing.T) {
	l, tip := titled(t)
	l.rest(geom.V2(1, 599), 40)

	assert.Nil(t, l.doc.TitleTip())
	assert.Nil(t, tip.Parent())
}

func TestATipHasNoPlaceAmongSiblings(t *testing.T) {
	l, tip := titled(t)
	css.AddSheet(l.doc, ".ember-title-tip { padding-left: calc(sibling-index() * 5px + sibling-count() * 1px) }")
	l.frames(2)

	assert.Equal(t, "6px", shownValue(l, tip, "padding-left"), "it stands alone")
}

func TestATipsGeneratedBoxCountsAndQuotes(t *testing.T) {
	row, link, _ := titledRow()
	l := liveDoc(t, row)
	css.AddSheet(l.doc, `
		.ember-title-tip { counter-increment: tips }
		.ember-title-tip::before { content: counter(tips) open-quote }`)
	l.rest(l.doc.BorderBox(link).Center(), 40)
	tip := l.doc.TitleTip()
	require.NotNil(t, tip)

	assert.Equal(t, "1“", dom.Data(tip).Before.Text())
}

func TestAVariableNamedByATipsOwnStyleIsKnownFromItsFirstStyle(t *testing.T) {
	gap := style.Custom("tip-gap", style.Px(13))
	l, tip := titled(t)
	css.AddSheet(l.doc, ".ember-title-tip { padding-left: var(--tip-gap) }")
	l.frames(2)

	ui.Styled(style.PaddingRight(style.Var(gap))).Apply(tip)
	l.doc.Layout(geom.V2(800, 600))

	assert.Equal(t, "13px", shownValue(l, tip, "padding-right"))
	assert.Equal(t, "13px", shownValue(l, tip, "padding-left"), "a sheet reads it")
}
