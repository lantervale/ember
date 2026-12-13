package gpu //nolint:testpackage // tests the unexported GPU timing switch

import (
	"testing"
	"time"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/world"
)

func TestTheGPUIsTimedOnlyWhileTheProfilerShows(t *testing.T) {
	w := world.New()
	w.AddEntities(platform.NewWindow())
	w.AddPlugins(twod.Plugin{})
	if timing(w) {
		t.Fatal("with F3 closed, no timer query runs")
	}
	twod.ShowProfiler(w, true)
	timed := 0
	for range 2 * gpuSample {
		w.Tick(1.0 / 60)
		if timing(w) {
			timed++
		}
	}
	if timed != 2 {
		t.Fatalf("F3 open times the passes one frame in %d: %d of %d", gpuSample, timed, 2*gpuSample)
	}
	twod.ShowProfiler(w, false)
	if timing(w) {
		t.Fatal("and closing it stops them")
	}
}

func TestTheGPUIsTimedEveryFrameWhileAProfilerAsks(t *testing.T) {
	w := world.New()
	w.AddEntities(platform.NewWindow())
	w.AddPlugins(twod.Plugin{})
	w.Stats().TimeGPU(true)
	for range gpuSample {
		w.Tick(1.0 / 60)
		if !timing(w) {
			t.Fatal("a frame is left untimed while a profiler asks")
		}
	}
	w.Stats().TimeGPU(false)
	if timing(w) {
		t.Fatal("the timers still run once it stops asking")
	}
}

func TestPassesOfOneNameAddUpInTheirFrame(t *testing.T) {
	w := world.New()
	var spans spanTotals
	spans.add("pass picture", 2*time.Millisecond)
	spans.add("effects picture", time.Millisecond)
	spans.add("pass picture", 3*time.Millisecond)
	spans.record(w.Stats())
	spent := map[string]time.Duration{}
	for _, c := range w.Stats().Recorded() {
		spent[c.Name] = c.Spent
	}
	if spent["gpu pass picture"] != 5*time.Millisecond || spent["gpu effects picture"] != time.Millisecond {
		t.Fatalf("the frame recorded %v", spent)
	}
	spans.add("pass picture", time.Millisecond)
	spans.record(w.Stats())
	for _, c := range w.Stats().Recorded() {
		if c.Name == "gpu pass picture" && c.Spent != time.Millisecond {
			t.Fatalf("the next frame starts from %v", c.Spent)
		}
	}
}
