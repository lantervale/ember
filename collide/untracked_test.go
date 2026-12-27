package collide //nolint:testpackage // white-box: shares the unexported thing, setup and walls helpers

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/world"
)

func logged(t *testing.T, act func()) string {
	t.Helper()
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)

	act()

	return out.String()
}

func TestAMoveWithoutATrackerSaysOnceWhatToAdd(t *testing.T) {
	hero := newThing(0, 0, NewBody(Box(10, 10)))
	space := NewSpace()
	space.AddSolid(walls{{X: 20, Y: -50, W: 10, H: 100}})
	w := world.New()
	w.AddEntities(hero)

	said := logged(t, func() {
		space.Move(hero, geom.V2(5, 0))
		space.Move(hero, geom.V2(5, 0))
	})

	if n := strings.Count(said, "AddSystems(collide.NewTracker(space))"); n != 1 {
		t.Fatalf("named the line to add %d times: %q", n, said)
	}
}

func TestAMoveThatIsRightSaysNothing(t *testing.T) {
	hero := newThing(0, 0, NewBody(Box(10, 10)))
	_, tracked := setup(hero)
	ghost := &thing{BasicEntity: world.NewBasic()}

	said := logged(t, func() {
		tracked.Move(hero, geom.V2(5, 0))
		tracked.Move(ghost, geom.V2(5, 0))
		NewSpace().Move(ghost, geom.V2(5, 0))
	})

	if said != "" {
		t.Fatalf("said %q", said)
	}
}

func TestABodyNotYetInATrackedWorldSaysNothing(t *testing.T) {
	_, space := setup()
	early := newThing(0, 0, NewBody(Box(10, 10)))

	said := logged(t, func() { space.Move(early, geom.V2(5, 0)) })

	if said != "" {
		t.Fatalf("said %q", said)
	}
}
