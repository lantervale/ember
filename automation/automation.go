package automation

import (
	"errors"
	"fmt"

	"github.com/lantervale/ember/internal/slot"
	"github.com/lantervale/ember/world"
)

// Automation records a World's widgets and the game's actions, for tests
// and tools that drive a game in its own process. Games make one, pass it
// to ember.New with ember.Automation, and Define their actions on it.
type Automation struct {
	*Registry
}

// Option sets up an Automation.
type Option func(*Automation)

// Recording records the widgets each frame draws, for tests that read
// what a frame drew.
func Recording() Option { return func(a *Automation) { a.recording = true } }

// New returns an Automation set up by opts.
func New(opts ...Option) *Automation {
	a := &Automation{Registry: NewRegistry()}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

func (a *Automation) Build(w *world.World) {
	slot.Set(w, a.Registry)
	w.AddSystems(&frameSystem{world: w, reg: a.Registry})
}

// Do acts on the element id as Queue does, and runs w's frames until it is
// done: the element as it then is, or why it could not, such as a name that
// is not drawn. It is for tests, where w has no window open.
//
//	if _, err := auto.Do(w, "settings/save", automation.ActPress, nil); err != nil {
//		t.Fatal(err)
//	}
func (a *Automation) Do(w *world.World, id, kind string, value any) (Element, error) {
	if !a.Recording() {
		return Element{}, errors.New("automation: nothing is recorded: make it with automation.New(automation.Recording())")
	}

	done := a.Queue(id, kind, value)
	for range actTimeout + 1 {
		w.RunFrames(1)
		select {
		case result := <-done:
			w.RunFrames(1)
			return result.Element, result.Err
		default:
		}
	}
	return Element{}, fmt.Errorf("%w: %s: the World was not given this Automation, by ember.Automation", ErrNotFound, id)
}

// frameSystem publishes the UI of the frame that just ended, before the
// new frame's systems.
type frameSystem struct {
	world *world.World
	reg   *Registry
}

func (s *frameSystem) Phase() world.Phase      { return world.PreUpdate }
func (s *frameSystem) Priority() int           { return 1 << 30 }
func (s *frameSystem) Remove(world.Identifier) {}
func (s *frameSystem) Name() string            { return "automation" }

func (s *frameSystem) Update(world.Frame) { s.reg.EndFrame(s.world.Time().Frame) }
