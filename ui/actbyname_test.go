package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// automated is a World showing nodes, driven through automation.
func automated(t *testing.T, nodes ...*ui.Node) (*automation.Automation, *world.World) {
	t.Helper()
	d := usual.Document()
	d.Body().Append(nodes...)
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(d)
	auto := automation.New(automation.Recording())
	w := ember.New(ember.Automation(auto)).AddEntities(win)
	w.RunFrames(2)

	return auto, w
}

func TestAnActReachesEachOfTwoElementsOfOneName(t *testing.T) {
	var pressed []string
	button := func(which string) *ui.Node {
		return html.Button(ui.Text("Delete"), ui.OnClick(func() { pressed = append(pressed, which) }))
	}
	auto, w := automated(t, button("first"), button("second"), button("third"))

	for _, id := range []string{"delete#2", "delete", "delete#3"} {
		e, err := auto.Do(w, id, automation.ActPress, nil)

		require.NoError(t, err)
		assert.Equal(t, id, e.ID)
	}

	assert.Equal(t, []string{"second", "first", "third"}, pressed)
}

func TestAnActGoesToTheElementThatShows(t *testing.T) {
	var pressed []string
	button := func(which, look string) *ui.Node {
		return html.Button(
			ui.Text("Delete"),
			css.Style(look),
			ui.OnClick(func() { pressed = append(pressed, which) }),
		)
	}
	auto, w := automated(t, button("hidden", "display: none"), button("shown", ""))

	_, err := auto.Do(w, "delete", automation.ActPress, nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"shown"}, pressed)
}

func TestADragGoesToTheSecondTargetOfAName(t *testing.T) {
	var dropped []string
	target := func(which string) *ui.Node {
		return html.Button(ui.Text("Slot"), ui.OnDrop(func() { dropped = append(dropped, which) }))
	}
	auto, w := automated(
		t,
		html.Button(ui.Text("Sword"), ui.Draggable()),
		target("first"),
		target("second"),
	)

	_, err := auto.Do(w, "sword", automation.ActDrag, "slot#2")

	require.NoError(t, err)
	assert.Equal(t, []string{"second"}, dropped)
}
