package css //nolint:testpackage // reads the styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// What the default look gives a backdrop, no other sheet written.

func TestTheBrowsersBackdropCoversTheViewport(t *testing.T) {
	d := modal("d")
	root := page(d)
	cascade.Compute(root, nil)

	bd := backdropOf(d)
	require.NotNil(t, bd)
	assert.Equal(t, computed.FixedPosition, bd.Position)
	assert.Equal(t, computed.Px(0), bd.Inset.Top)
	assert.Equal(t, computed.Px(0), bd.Inset.Right)
	assert.Equal(t, computed.Px(0), bd.Inset.Bottom)
	assert.Equal(t, computed.Px(0), bd.Inset.Left)
	assert.Equal(t, color.RGBA(0, 0, 0, 0.1), bd.Background)
}

// TestAnOpenPopoversBackdropIsClear leaves a dialog shown as a popover a
// clear backdrop, as Chrome's sheet does, where a modal dialog's is the
// browser's 10% black.
func TestAnOpenPopoversBackdropIsClear(t *testing.T) {
	d := el(dom.Dialog, "d")
	d.SetAttr("popover", "")
	d.SetState(dom.PopoverOpen, true)
	root := page(d)
	cascade.Compute(root, nil)

	bd := backdropOf(d)
	require.NotNil(t, bd, "an open popover has a backdrop")
	assert.Equal(t, color.Color{}, bd.Background)
	assert.True(t, bd.PointerNone, "and takes no pointer")
}
