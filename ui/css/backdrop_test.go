package css //nolint:testpackage // uses the package's unexported test helpers (el, page, sheet, styleOf)

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func modal(id string) *dom.Node {
	d := el(dom.Dialog, id)
	d.SetAttr("open", "")
	d.SetState(dom.Modal, true)

	return d
}

func backdropOf(n *dom.Node) *computed.Computed {
	g := dom.Data(n).Backdrop
	if g == nil {
		return nil
	}
	return dom.Data(g).Style
}

// TestAModalDialogsBackdropIsABoxOfItsOwn styles ::backdrop as Chrome
// does: every property, inheriting from its element, in the top layer, a
// static or relative one computing to absolute.
func TestAModalDialogsBackdropIsABoxOfItsOwn(t *testing.T) {
	boxed, static, rel := modal("boxed"), modal("static"), modal("rel")
	root := page(boxed, static, rel)
	Compute(root, []*Sheet{sheet(t, `
dialog { --bg: #008000; visibility: hidden }
dialog::backdrop { visibility: visible; width: 100px; height: 50px; background-color: var(--bg) }
#boxed::backdrop { position: absolute; top: 100px; left: 30px }
#static::backdrop { position: static }
#rel::backdrop { position: relative }
`)})

	bd := backdropOf(boxed)
	require.NotNil(t, bd, "a modal dialog has a backdrop")
	assert.Equal(t, computed.Absolute, bd.Position)
	assert.Equal(t, computed.Px(100), bd.Inset.Top)
	assert.Equal(t, computed.Px(30), bd.Inset.Left)
	assert.Equal(t, computed.Px(100), bd.Size.Width)
	assert.True(t, bd.Visible, "its own visibility over the element's")
	assert.Equal(t, color.Hex("#008000"), bd.Background, "a custom property inherited from the dialog")
	assert.Equal(t, "auto", bd.Overlay, "in the top layer")
	assert.Equal(t, dom.Backdrop, dom.Data(boxed).Backdrop.Pseudo())

	assert.Equal(t, computed.Absolute, backdropOf(static).Position, "static computes to absolute")
	assert.Equal(t, computed.Absolute, backdropOf(rel).Position, "relative computes to absolute")
}

func TestTheBrowsersBackdropCoversTheViewport(t *testing.T) {
	d := modal("d")
	root := page(d)
	Compute(root, nil)

	bd := backdropOf(d)
	require.NotNil(t, bd)
	assert.Equal(t, computed.FixedPosition, bd.Position)
	assert.Equal(t, computed.Px(0), bd.Inset.Top)
	assert.Equal(t, computed.Px(0), bd.Inset.Right)
	assert.Equal(t, computed.Px(0), bd.Inset.Bottom)
	assert.Equal(t, computed.Px(0), bd.Inset.Left)
	assert.Equal(t, color.RGBA(0, 0, 0, 0.1), bd.Background)
}

// TestOnlyAnElementOfTheTopLayerHasABackdrop leaves without one a dialog
// shown not modal, one closed, and one whose ::backdrop is display: none,
// and drops it as the dialog leaves the top layer.
func TestOnlyAnElementOfTheTopLayerHasABackdrop(t *testing.T) {
	shown := el(dom.Dialog, "shown")
	shown.SetAttr("open", "")
	none, closed := modal("none"), el(dom.Dialog, "closed")
	later := modal("later")
	root := page(shown, none, closed, later)
	sheets := []*Sheet{sheet(t, `#none::backdrop { display: none }`)}
	Compute(root, sheets)

	assert.Nil(t, dom.Data(shown).Backdrop, "not modal")
	assert.Nil(t, dom.Data(none).Backdrop, "display: none")
	assert.Nil(t, dom.Data(closed).Backdrop, "closed")
	require.NotNil(t, dom.Data(later).Backdrop)

	later.SetState(dom.Modal, false)
	later.SetAttr("class", "x")
	Compute(root, sheets)
	assert.Nil(t, dom.Data(later).Backdrop, "out of the top layer")
}

// TestABackdropFollowsItsElementsClass restyles the backdrop when its
// element's class changes, as backdrop-dynamic-style-change does.
func TestABackdropFollowsItsElementsClass(t *testing.T) {
	d := modal("d")
	root := page(d)
	sheets := []*Sheet{sheet(t, `::backdrop { background-color: #f00 } .green::backdrop { background-color: #008000 }`)}
	Compute(root, sheets)
	require.NotNil(t, backdropOf(d))
	assert.Equal(t, color.Hex("#f00"), backdropOf(d).Background)

	d.SetAttr("class", "green")
	Compute(root, sheets)
	assert.Equal(t, color.Hex("#008000"), backdropOf(d).Background)
}

// TestAnElementOfTheTopLayerIsPositionedAndABox computes a static or
// relative position of a modal dialog to absolute and display: contents
// to block, as CSS Positioned Layout says and Chrome does; a dialog shown
// not modal keeps them.
func TestAnElementOfTheTopLayerIsPositionedAndABox(t *testing.T) {
	static, rel, contents := modal("static"), modal("rel"), modal("contents")
	shown := el(dom.Dialog, "shown")
	shown.SetAttr("open", "")
	root := page(static, rel, contents, shown)
	Compute(root, []*Sheet{sheet(t, `
dialog { position: static }
#rel { position: relative }
#contents { display: contents }
`)})

	assert.Equal(t, computed.Absolute, styleOf(static).Position)
	assert.Equal(t, computed.Absolute, styleOf(rel).Position)
	assert.Equal(t, computed.Block, styleOf(contents).Display)
	assert.Equal(t, computed.Static, styleOf(shown).Position, "not in the top layer")
}

// TestAnOpenPopoversBackdropIsClear leaves a dialog shown as a popover a
// clear backdrop, as Chrome's sheet does, where a modal dialog's is the
// browser's 10% black.
func TestAnOpenPopoversBackdropIsClear(t *testing.T) {
	d := el(dom.Dialog, "d")
	d.SetAttr("popover", "")
	d.SetState(dom.PopoverOpen, true)
	root := page(d)
	Compute(root, nil)

	bd := backdropOf(d)
	require.NotNil(t, bd, "an open popover has a backdrop")
	assert.Equal(t, color.Color{}, bd.Background)
	assert.True(t, bd.PointerNone, "and takes no pointer")
}
