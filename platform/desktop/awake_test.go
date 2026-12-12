package desktop //nolint:testpackage // white-box: drives the display's wakefulness with a system of its own

import (
	"slices"
	"testing"

	"github.com/lantervale/ember/platform"
)

// fakeDisplay is a system that records what it is asked.
type fakeDisplay struct {
	asked []string
}

func (f *fakeDisplay) hold(reason string) { f.asked = append(f.asked, "hold "+reason) }
func (f *fakeDisplay) release()           { f.asked = append(f.asked, "release") }

func awakening(display awakeSystem, requests ...*platform.KeepAwake) *wakefulness {
	a := &wakefulness{system: display}
	for _, r := range requests {
		a.requests.Add(r.ID(), r)
	}

	return a
}

func TestAHeldRequestKeepsTheDisplayAwakeOnce(t *testing.T) {
	display := &fakeDisplay{}
	a := awakening(display, platform.NewKeepAwake("Playing"))

	a.sync(false, true)
	a.sync(false, true)

	if !slices.Equal(display.asked, []string{"hold Playing"}) {
		t.Fatalf("held once while nothing changes: %v", display.asked)
	}
}

func TestTheDisplayIsGivenBack(t *testing.T) {
	cases := map[string]func(a *wakefulness, r *platform.KeepAwake) (scripted, windowed bool){
		"let go": func(_ *wakefulness, r *platform.KeepAwake) (bool, bool) {
			r.SetHeld(false)
			return false, true
		},
		"removed": func(a *wakefulness, r *platform.KeepAwake) (bool, bool) {
			a.requests.Remove(r)
			return false, true
		},
		"no window left": func(*wakefulness, *platform.KeepAwake) (bool, bool) {
			return false, false
		},
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			display := &fakeDisplay{}
			r := platform.NewKeepAwake("Playing")
			a := awakening(display, r)

			a.sync(false, true)
			scripted, windowed := change(a, r)
			a.sync(scripted, windowed)
			a.sync(scripted, windowed)

			if !slices.Equal(display.asked, []string{"hold Playing", "release"}) {
				t.Fatalf("given back once: %v", display.asked)
			}
		})
	}
}

func TestANewReasonIsHeldInPlaceOfTheOld(t *testing.T) {
	display := &fakeDisplay{}
	first := platform.NewKeepAwake("Playing")
	second := platform.NewKeepAwake("Watching the intro")
	a := awakening(display, first, second)

	a.sync(false, true)
	first.SetHeld(false)
	a.sync(false, true)

	want := []string{"hold Playing", "release", "hold Watching the intro"}
	if !slices.Equal(display.asked, want) {
		t.Fatalf("the request still held gives its reason: %v", display.asked)
	}
}

func TestNothingIsAskedWithoutAHeldRequestOrInAScriptedRun(t *testing.T) {
	display := &fakeDisplay{}
	let := platform.NewKeepAwake("Playing")
	let.SetHeld(false)

	awakening(display).sync(false, true)
	awakening(display, let).sync(false, true)
	awakening(display, platform.NewKeepAwake("Playing")).sync(true, true)

	if len(display.asked) != 0 {
		t.Fatalf("nothing asked: %v", display.asked)
	}
}
