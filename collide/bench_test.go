package collide //nolint:testpackage // white-box: shares the unexported thing helpers and newHorde

import (
	"math/rand/v2"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/world"
)

// horde is 20,000 enemies of 16×10 boxes spread over a disc as bench2d's
// 20k scene spreads them, each moved a step towards the origin by step.
type horde struct {
	w      *world.World
	space  *Space
	things []*thing
}

func newHorde() *horde {
	r := rand.New(rand.NewPCG(1, 2))
	h := &horde{w: world.New(), space: NewSpace(Grid(32))}
	h.w.AddSystems(NewTracker(h.space))
	for range 20000 {
		at := geom.FromAngle(r.Float32() * 2 * geom.Pi).Scale(1712 * geom.Sqrt(r.Float32()))
		t := newThing(at.X, at.Y, NewBody(Box(16, 10), Offset(0, -5), Group(2), CollidesWith(2)))
		h.things = append(h.things, t)
		h.w.AddEntities(t)
	}
	h.w.On(world.FixedUpdate, "step", func(world.Frame) {
		for _, t := range h.things {
			h.space.Move(t, t.at.Scale(-1).Normalize().Scale(1))
		}
	})
	return h
}

func BenchmarkHorde20k(b *testing.B) {
	h := newHorde()
	h.w.RunFrames(60)
	before := cpu()
	for b.Loop() {
		h.w.RunFrames(1)
	}
	b.ReportMetric(float64(cpu()-before)/float64(b.N)/1e6, "cpu-ms/op")
}
