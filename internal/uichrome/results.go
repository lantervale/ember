//go:build chrome

package uichrome

import (
	"embed"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// platformThresholds are the thresholds of another system than macOS, whose
// Chrome rasterises a little differently: thresholds/<GOOS>.json maps a
// result's name to the threshold it has there, in place of the one its test
// gives (macOS's).
//
//go:embed thresholds
var platformThresholds embed.FS

//nolint:gochecknoglobals // read once from the embedded thresholds
var overrides = sync.OnceValue(func() map[string]float64 {
	m := map[string]float64{}
	if data, err := platformThresholds.ReadFile("thresholds/" + runtime.GOOS + ".json"); err == nil {
		if err = json.Unmarshal(data, &m); err != nil {
			panic("chrome: thresholds/" + runtime.GOOS + ".json: " + err.Error())
		}
	}
	return m
})

// Result is one page's comparison with Chrome, as the parity report lists
// it.
type Result struct {
	// Kind is "card" for a kit component's review card, "page" for a pixel page.
	Kind      string  `json:"kind"`
	Name      string  `json:"name"`
	Mean      float64 `json:"mean"`
	Threshold float64 `json:"threshold"`
	Pixels    int     `json:"pixels"`
	Total     int     `json:"total"`
	OK        bool    `json:"ok"`
	// Note is a "retry" row's reading: the X server's sockets at the refusal
	// and at the second run, and what that run did.
	Note string `json:"note,omitempty"`
}

// ResultsFile is the file in EMBER_UI_RESULTS that each comparison adds a
// line of JSON to.
const ResultsFile = "results.jsonl"

// Within compares the page at pkg with Chrome, as Pixels does, and fails t
// when its mean difference passes threshold.
func Within(t testing.TB, pkg string, w, h int, threshold float64) Diff {
	t.Helper()
	d := Pixels(t, pkg, w, h)
	check(t, "page", filepath.Base(pkg), d, threshold)
	return d
}

// WithinAnimated is Within for a page that plays an animation to its end:
// headless Chrome may shoot it before the animation turns, its virtual
// time spent before the real time the animation waits for, so Chrome
// shoots it again, up to animatedShots times, while its picture is not
// within threshold. ember's picture is the end alone: one it drew wrong
// is unlike every one of Chrome's.
func WithinAnimated(t testing.TB, pkg string, w, h int, threshold float64) Diff {
	t.Helper()
	name := filepath.Base(pkg)
	limit := thresholdFor(strings.TrimPrefix(name, "kit-"), threshold, overrides())
	d := pixelsAt(t, pkg, w, h, 1, animatedShots, limit)
	check(t, "page", name, d, threshold)
	return d
}

// animatedShots is how many times WithinAnimated has Chrome shoot a page
// at most: a shot of the animation unturned came one run in three on an
// M4, one in 243 runs five times in a row.
const animatedShots = 5

// WithinWith is Within on a Chrome running with the Blink features named
// on, as MatchWith.
func WithinWith(t testing.TB, pkg string, w, h int, threshold float64, feature ...string) Diff {
	t.Helper()
	features = feature
	defer func() { features = nil }()
	return Within(t, pkg, w, h, threshold)
}

// WithinZoomed is Within for a page at a Document zoom (PixelsZoomed).
func WithinZoomed(t testing.TB, pkg string, w, h int, zoom float32, threshold float64) Diff {
	t.Helper()
	d := PixelsZoomed(t, pkg, w, h, zoom)
	check(t, "page", pageName(pkg, zoom), d, threshold)
	return d
}

// check fails t when d passes threshold (or this system's, from
// thresholds/<GOOS>.json), and with EMBER_UI_RESULTS set adds the result there.
func check(t testing.TB, kind, name string, d Diff, threshold float64) {
	t.Helper()
	name = strings.TrimPrefix(name, "kit-")
	threshold = thresholdFor(name, threshold, overrides())
	ok := d.Mean <= threshold
	if !ok {
		t.Errorf("mean difference %.4f, more than %.4f", d.Mean, threshold)
	}
	record(t, Result{Kind: kind, Name: name, Mean: d.Mean, Threshold: threshold, Pixels: d.Pixels, Total: d.Total, OK: ok})
}

// record adds r to EMBER_UI_RESULTS's file, when that folder is set.
func record(t testing.TB, r Result) {
	t.Helper()
	dir := os.Getenv("EMBER_UI_RESULTS")
	if dir == "" {
		return
	}
	line, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // the folder the gate names in EMBER_UI_RESULTS
		t.Fatal(err)
	}
	f, err := os.OpenFile( //nolint:gosec // the folder the gate names in EMBER_UI_RESULTS
		filepath.Join(dir, ResultsFile),
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0o644,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err = f.Write(append(line, '\n')); err != nil {
		t.Fatal(err)
	}
}

// thresholdFor is name's threshold on this system: the override when there
// is one, else the test's own.
func thresholdFor(name string, given float64, overrides map[string]float64) float64 {
	if v, ok := overrides[name]; ok {
		return v
	}
	return given
}

// WithinClassicBars is Within on a Chrome drawing its classic bars, in
// gutters beside the content, as ui draws a box's bars by default: those
// of macOS, so it runs there alone; on Linux and Windows Chrome's
// classic bars have a look of their own.
func WithinClassicBars(t testing.TB, pkg string, w, h int, threshold float64) Diff {
	t.Helper()
	if runtime.GOOS != darwin {
		t.Skip("chrome: classic bars are macOS's look on macOS alone")
	}
	classicBars = true
	defer func() { classicBars = false }()
	return Within(t, pkg, w, h, threshold)
}
