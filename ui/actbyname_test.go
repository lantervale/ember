package ui_test

import (
	"slices"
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

// The Documents of a World share its names: the second Delete is the second of them all,
// whichever Document holds it.
func TestAnActReachesTheSecondOfANameInAnotherDocument(t *testing.T) {
	var pressed []string
	button := func(which string) *ui.Node {
		return html.Button(ui.Text("Delete"), ui.OnClick(func() { pressed = append(pressed, which) }))
	}
	win := platform.NewWindow(platform.Size(400, 300))
	for _, which := range []string{"first", "second"} {
		doc := usual.Document()
		doc.Body().Append(button(which))
		win.Add(doc)
	}
	auto := automation.New(automation.Recording())
	w := ember.New(ember.Automation(auto)).AddEntities(win)
	w.RunFrames(2)

	for _, id := range []string{"delete#2", "delete"} {
		e, err := auto.Do(w, id, automation.ActPress, nil)

		require.NoError(t, err)
		assert.Equal(t, id, e.ID)
	}

	assert.Equal(t, []string{"second", "first"}, pressed)
}

func TestTwoActsQueuedOnOneNameBothGoToTheElementThatShows(t *testing.T) {
	var pressed []string
	button := func(which, look string) *ui.Node {
		return html.Button(
			ui.Text("Delete"),
			css.Style(look),
			ui.OnClick(func() { pressed = append(pressed, which) }),
		)
	}
	auto, w := automated(t, button("hidden", "display: none"), button("shown", ""))

	auto.Queue("delete", automation.ActPress, nil)
	auto.Queue("delete", automation.ActPress, nil)
	w.RunFrames(4)

	assert.Equal(t, []string{"shown", "shown"}, pressed)
}

// rebuilt is a system that builds a screen anew each frame, as one drawn from a state is.
type rebuilt struct {
	build func()
}

func (r *rebuilt) Update(world.Frame)      { r.build() }
func (r *rebuilt) Remove(world.Identifier) {}

func TestAnActReachesTheSecondOfANameBuiltAnewEachFrame(t *testing.T) {
	var pressed []string
	button := func(which string) *ui.Node {
		return html.Button(ui.Text("Delete"), ui.OnClick(func() { pressed = append(pressed, which) }))
	}
	screen := html.Div()
	auto, w := automated(t, screen)
	w.AddSystems(&rebuilt{build: func() {
		for _, old := range slices.Clone(screen.Children()) {
			screen.Remove(old)
		}
		screen.Append(button("first"), button("second"))
	}})
	w.RunFrames(2)

	_, err := auto.Do(w, "delete#2", automation.ActPress, nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"second"}, pressed)
}
