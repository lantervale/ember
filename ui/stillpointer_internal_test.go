package ui

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
	"github.com/lantervale/ember/world"
)

const moves = `
	@keyframes drift { from { transform: translate(-60px, 0); } to { transform: translate(60px, 30px); } }
	@keyframes turn { from { transform: rotate(0deg); } to { transform: rotate(180deg); } }
	@keyframes pulse { from { transform: scale(0); opacity: 0; } to { transform: scale(2); opacity: 1; } }
	@keyframes widen { from { width: 10px; } to { width: 200px; } }
	@keyframes appear { from { visibility: hidden; } to { visibility: visible; } }
	@keyframes rise { from { z-index: 0; } to { z-index: 5; } }
	body { margin: 0; }
`

func stillPage(sheet string, nodes ...*Node) (*Document, *platform.Window, *world.World) {
	d := usualDocument(ScrollingViewport(), sheetText(moves+sheet))
	d.Body().Append(nodes...)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(d)

	return d, win, ember.New().AddEntities(win)
}

// TestAStillPointerIsNotSearchedForWhileSomethingMovesElsewhere has a dot pulse far from the
// pointer, and then under it.
func TestAStillPointerIsNotSearchedForWhileSomethingMovesElsewhere(t *testing.T) {
	dot := Div(Class("dot"))
	d, win, w := stillPage(`
		.dot::before {
			content: "";
			display: block;
			width: 20px;
			height: 20px;
			animation: pulse 1s infinite;
		}
		.dot { position: absolute; top: 100px; left: 200px; width: 20px; height: 20px; }
	`, dot)

	win.Input().SetMouse(geom.V2(50, 50))
	w.RunFrames(5)
	for range 60 {
		w.RunFrames(1)
		require.True(t, d.replay.quiet, "the dot moves elsewhere")
	}

	win.Input().SetMouse(geom.V2(210, 110))
	w.RunFrames(5)
	assert.False(t, d.replay.quiet, "the dot moves under the pointer")
}

// TestABoxThatFliesPastAStillPointerIsFoundInEachFrameItIsThere has a box cross the page in a
// third of a second, plain and within boxes that turn or shrink its way.
func TestABoxThatFliesPastAStillPointerIsFoundInEachFrameItIsThere(t *testing.T) {
	for name, round := range map[string]string{
		"plain":  "",
		"turned": "transform: rotate(90deg);",
		"scaled": "transform: scale(0.5);",
		"moved":  "transform: translate(40px, 20px);",
	} {
		t.Run(name, func(t *testing.T) {
			flying := Div(Class("flying"))
			d, win, w := stillPage(`
				@keyframes fly { from { transform: translate(-300px, 0); } to { transform: translate(300px, 0); } }
				.round { position: absolute; top: 100px; left: 100px; width: 200px; height: 100px; }
				.flying { width: 30px; height: 100px; animation: fly 0.33s infinite; }
			`, Div(Class("round"), Attr("style", round), flying))
			win.Input().SetMouse(geom.V2(205, 155))
			w.RunFrames(3)

			there, quiet := 0, 0
			for frame := range 300 {
				w.RunFrames(1)
				fresh := hitNode(d.boxAt(d.pointerAt))
				require.Same(t, fresh, hitNode(d.replay.hit), "frame %d, quiet %v", frame, d.replay.quiet)
				if fresh == flying {
					there++
				}
				if d.replay.quiet {
					quiet++
				}
			}
			assert.Positive(t, there, "frames with the box under the pointer")
			assert.Greater(t, quiet, 100, "frames that searched for nothing")
		})
	}
}

// TestWhatMovesUnderAStillPointerIsFound holds the answer a frame keeps for a pointer that stays
// to a search of every frame, on pages of boxes that move, one in another.
func TestWhatMovesUnderAStillPointerIsFound(t *testing.T) {
	t.Cleanup(kept.Set(kept.On, nil))
	quiet, found := 0, 0
	for seed := range uint64(200) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			r := rand.New(rand.NewPCG(seed, 7))
			d, win, w := stillPage("", movingBoxes(r, stylesOf(r), 0)...)
			w.RunFrames(1)
			for range 4 {
				win.Input().SetMouse(geom.V2(r.Float32()*400, r.Float32()*300))
				ScrollTo(d, d.HTML(), geom.V2(0, r.Float32()*200))
				var last *Node
				for frame := range 40 {
					w.RunFrames(1)
					fresh := hitNode(d.boxAt(d.pointerAt))
					require.Same(t, fresh, hitNode(d.replay.hit), "frame %d, quiet %v", frame, d.replay.quiet)
					if d.replay.quiet {
						quiet++
					}
					if frame > 0 && fresh != last {
						found++
					}
					last = fresh
				}
			}
		})
	}

	assert.Greater(t, quiet, 1000, "frames that searched for nothing")
	assert.Greater(t, found, 100, "times that something else came under the pointer")
}

// stylesOf are the few kinds of box one page is made of: one whose width moves lays its page out
// at every frame, which leaves nothing to keep.
func stylesOf(r *rand.Rand) []string {
	styles := []string{
		"",
		"position: relative; z-index: 1;",
		"position: absolute; top: 20px; left: 90px;",
		"position: fixed; top: 60px; left: 30px;",
		"position: sticky; top: 0;",
		"overflow: auto; height: 60px;",
		"transform: rotate(20deg);",
		"animation: drift 0.7s infinite alternate;",
		"animation: turn 1.3s infinite;",
		"animation: pulse 0.9s 2;",
		"animation: widen 0.8s infinite;",
		"animation: appear 0.5s infinite;",
		"position: relative; animation: rise 0.6s infinite;",
	}
	r.Shuffle(len(styles), func(i, j int) { styles[i], styles[j] = styles[j], styles[i] })

	return styles[:4]
}

func movingBoxes(r *rand.Rand, styles []string, deep int) []*Node {
	var boxes []*Node
	for range 1 + r.IntN(3) {
		size := fmt.Sprintf("width: %dpx; min-height: %dpx;", 40+r.IntN(200), 20+r.IntN(60))
		style := size + styles[r.IntN(len(styles))]
		b := Div(Attr("style", style))
		if deep < 2 {
			b.Append(movingBoxes(r, styles, deep+1)...)
		}
		boxes = append(boxes, b)
	}

	return boxes
}
