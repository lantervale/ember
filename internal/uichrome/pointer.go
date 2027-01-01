//go:build chrome

package uichrome

import (
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
)

// Pointer is one place of the mouse in a page's pointed comparison: where
// it is, in the window's points, and whether the left button is down.
type Pointer struct {
	At   geom.Vec2
	Down bool
}

// pointerSteps is how many of ember's steps each Pointer lasts.
const pointerSteps = 6

// captureMouse is ember's EMBER_CAPTURE_MOUSE script for path: the
// pointer at each place for pointerSteps steps, jumping between them, and
// the left button held through each run of places it is down for.
func captureMouse(path []Pointer) (string, int) {
	var parts []string
	held := -1
	for i, p := range path {
		from, to := i*pointerSteps, (i+1)*pointerSteps-1
		parts = append(parts, fmt.Sprintf("%g,%g@%d", p.At.X, p.At.Y, from), fmt.Sprintf("%g,%g@%d", p.At.X, p.At.Y, to))
		switch {
		case p.Down && held < 0:
			held = from
		case !p.Down && held >= 0:
			parts = append(parts, fmt.Sprintf("left:%d-%d", held, from))
			held = -1
		}
	}
	end := len(path) * pointerSteps
	if held >= 0 {
		parts = append(parts, fmt.Sprintf("left:%d-%d", held, end+pointerSteps))
	}
	return strings.Join(parts, ";"), end - 1
}

// Point moves Chrome's mouse through path, pressing the left button where
// a place is the first of a run that holds it down and letting it go at
// the first after.
func (s *Session) Point(path []Pointer) {
	s.t.Helper()
	down := false
	for _, p := range path {
		switch {
		case p.Down && !down:
			s.Mouse("mouseMoved", p.At, 0)
			s.Mouse("mousePressed", p.At, 1)
		case p.Down:
			s.Mouse("mouseMoved", p.At, 1)
		case down:
			s.Mouse("mouseMoved", p.At, 1)
			s.Mouse("mouseReleased", p.At, 1)
		default:
			s.Mouse("mouseMoved", p.At, 0)
		}
		down = p.Down
	}
}

// pointerTries is how many times Chrome is given the pointer's last place before
// the test gives up on it.
const pointerTries = 5

// hoverScript settles, within a second, on whether the innermost element Chrome
// hovers is the one at a place. A place over no element has none to wait for.
const hoverScript = `new Promise(settle => {
	const deadline = performance.now() + 1000;

	const look = () => {
		const under = document.elementFromPoint(%g, %g);
		const hovered = [...document.querySelectorAll(':hover')].at(-1);

		if (under === null || under === hovered) {
			settle(true);
			return;
		}
		if (performance.now() > deadline) {
			settle(false);
			return;
		}

		requestAnimationFrame(look);
	};

	look();
})`

// Hovers reports whether Chrome hovers what is at at, waiting a second for it: a
// mouse event is answered before the page has taken it.
func (s *Session) Hovers(at geom.Vec2) bool {
	s.t.Helper()

	var hovered bool
	s.Eval(fmt.Sprintf(hoverScript, at.X, at.Y), &hovered)

	return hovered
}

// pointUntilTaken moves Chrome's mouse through path and waits until the page
// hovers what is at its last place, moving there again when it does not.
func (s *Session) pointUntilTaken(path []Pointer) {
	s.t.Helper()
	s.Point(path)

	last := path[len(path)-1]
	button := 0
	if last.Down {
		button = 1
	}

	for range pointerTries {
		if s.Hovers(last.At) {
			return
		}

		s.t.Logf("Chrome has not taken the pointer to %v: moved there again", last.At)
		s.Mouse("mouseMoved", last.At, button)
	}

	s.t.Fatalf("Chrome never took the pointer to %v, after %d moves", last.At, pointerTries)
}

// pointedShots is how many pictures Chrome may take of a page under the pointer, while they differ from
// ember's: now and then one shows the page as if no pointer were over it, though Chrome says that it hovers
// what is there (ember#2205).
const pointedShots = 3

// offPage is a place over nothing of any page.
var offPage = geom.V2(-1, -1) //nolint:gochecknoglobals // a constant place

// pointAgain has the pointer go through path once more, from off the page. Where path holds the button down,
// which would press anew, it is moved to its last place alone.
func (s *Session) pointAgain(path []Pointer) {
	s.t.Helper()

	if slices.ContainsFunc(path, func(p Pointer) bool { return p.Down }) {
		last := path[len(path)-1]
		button := 0
		if last.Down {
			button = 1
		}
		s.Mouse("mouseMoved", last.At, button)

		return
	}

	s.Mouse("mouseMoved", offPage, 0)
	s.drawn()
	s.pointUntilTaken(path)
}

// pointedShot takes a picture each time it is called, and before all but the first has the pointer go through
// path again.
func (s *Session) pointedShot(path []Pointer) func() (image.Image, error) {
	took := 0

	return func() (image.Image, error) {
		s.t.Helper()
		took++
		if took > 1 {
			s.pointAgain(path)
		}
		s.drawn()

		return s.Shot(), nil
	}
}

// drawn waits until Chrome drew the page twice more: what an event changed is then in the picture.
func (s *Session) drawn() {
	s.t.Helper()
	s.Eval(`new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))`, nil)
}

// WithinPointing compares the page at pkg with Chrome, as Within does, with
// the mouse moved through path in both and its left button held where a
// place says: ember's capture plays it as EMBER_CAPTURE_MOUSE, and
// Chrome, given the exported page at rest, gets the same mouse events
// through its DevTools before its picture is taken. name tells this
// comparison's report and result from the page's others.
func WithinPointing(t testing.TB, pkg, name string, w, h int, path []Pointer, threshold float64) Diff {
	t.Helper()
	dir, reports := t.TempDir(), t.TempDir()
	if out := os.Getenv("EMBER_UI_REPORTS"); out != "" {
		reports = out
	}
	shot, page := filepath.Join(dir, "ember.png"), filepath.Join(dir, "page.html")
	run := func(env ...string) {
		out, err := onceMore(t, filepath.Base(pkg), func() ([]byte, error) {
			cmd := exec.CommandContext(t.Context(), "go", "run", pkg)
			cmd.Env = append(pageEnv(os.Environ(), filepath.Join(dir, "crash")), "EMBER_UI_ZOOM=1")
			cmd.Env = append(cmd.Env, env...)

			return cmd.CombinedOutput()
		})
		if err != nil {
			t.Fatalf("%s: %v: %s", pkg, err, out)
		}
	}
	mouse, last := captureMouse(path)
	run("EMBER_CAPTURE="+shot, fmt.Sprintf("EMBER_CAPTURE_FRAME=%d", last), "EMBER_CAPTURE_MOUSE="+mouse)
	run("EMBER_UI_EXPORT=" + page)
	a := load(t, shot)
	html, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	size := geom.V2(float32(w), float32(h))
	html, _ = fit(html, size, true)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = rw.Write(html)
	}))
	defer srv.Close()
	s := Open(t, srv.URL, size, float32(a.Bounds().Dx())/float32(w))
	// The page drawn before the pointer moves: what Chrome builds at its
	// first frame, such as a box's styled bars, then takes the moves as
	// they come.
	s.drawn()
	s.pointUntilTaken(path)
	shoot := s.pointedShot(path)
	d, took, err := settled(a, pointedShots, threshold, func() (image.Image, error) {
		b, failed := shoot()
		if failed == nil && b.Bounds().Size() != a.Bounds().Size() {
			return nil, fmt.Errorf("ember's capture is %v, Chrome's %v", a.Bounds().Size(), b.Bounds().Size())
		}

		return b, failed
	})
	if err != nil {
		t.Fatal(err)
	}
	if took > 1 {
		t.Logf("Chrome's picture was taken %d times, the pointer given again before each but the first", took)
	}
	full := filepath.Base(pkg) + "@" + name
	report := filepath.Join(reports, full+".png")
	f, err := os.Create(report) //nolint:gosec // the folder the gate names in EMBER_UI_REPORTS
	if err == nil {
		if err = png.Encode(f, d.Report); err != nil {
			t.Logf("%s: %v", report, err)
		}
		f.Close()
	}
	t.Logf("%s: mean difference %.4f, %d of %d pixels differ; report %s", full, d.Mean, d.Pixels, d.Total, report)
	check(t, "page", full, d, threshold)
	return d
}
