package gpu //nolint:testpackage // tests the unexported GPU timing switch

import (
	"slices"
	"testing"
	"time"

	"github.com/lantervale/ember/internal/wgpu"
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

// timedSpan is the span called name from begin to end, in milliseconds.
func timedSpan(name string, begin, end float64) wgpu.SpanTime {
	ms := func(v float64) time.Duration { return time.Duration(v * float64(time.Millisecond)) }
	return wgpu.SpanTime{Name: name, Begin: ms(begin), End: ms(end)}
}

func TestPassesOfOneNameAddUpInTheirFrame(t *testing.T) {
	w := world.New()
	var spans spanTotals
	spans.add(timedSpan("pass picture", 0, 2))
	spans.add(timedSpan("effects picture", 2, 3))
	spans.add(timedSpan("pass picture", 3, 6))
	spans.record(w.Stats())
	spent := map[string]time.Duration{}
	for _, c := range w.Stats().Recorded() {
		spent[c.Name] = c.Spent
	}
	if spent["gpu pass picture"] != 5*time.Millisecond || spent["gpu effects picture"] != time.Millisecond {
		t.Fatalf("the frame recorded %v", spent)
	}
	spans.add(timedSpan("pass picture", 0, 1))
	spans.record(w.Stats())
	for _, c := range w.Stats().Recorded() {
		if c.Name == "gpu pass picture" && c.Spent != time.Millisecond {
			t.Fatalf("the next frame starts from %v", c.Spent)
		}
	}
}

func TestTheGPUsSpansOfAFrameKeepWhenEachRan(t *testing.T) {
	w := world.New()
	var spans spanTotals
	spans.add(timedSpan("pass picture", 0, 2))
	spans.add(timedSpan("effects picture", 2, 3))
	spans.add(timedSpan("effects picture", 3, 3.5))
	spans.record(w.Stats())
	want := []world.GPUSpan{
		{Name: "pass picture", End: 2 * time.Millisecond},
		{Name: "effects picture", Begin: 2 * time.Millisecond, End: 3 * time.Millisecond},
		{Name: "effects picture", Begin: 3 * time.Millisecond, End: 3500 * time.Microsecond},
	}
	if got := w.Stats().GPUSpans(); !slices.Equal(got, want) {
		t.Fatalf("the frame's spans are %v, want %v", got, want)
	}
	spans.add(timedSpan("pass picture", 0, 1))
	spans.record(w.Stats())
	if got := w.Stats().GPUSpans(); len(got) != 1 {
		t.Fatalf("the next frame's spans are %v, its own alone", got)
	}
}
