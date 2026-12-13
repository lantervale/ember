package gpu

import (
	"time"

	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/world"
)

// spanTotals adds up the GPU's spans of one frame by name, in the order
// they were first read: the passes of one name, such as the pictures of
// one element and the effects they run, count as one cost. It keeps each
// span as it ran too, for a profiler's lane.
type spanTotals struct {
	order []string
	spent map[string]time.Duration
	spans []world.GPUSpan
}

// add adds the span s to the frame's.
func (s *spanTotals) add(span wgpu.SpanTime) {
	if s.spent == nil {
		s.spent = map[string]time.Duration{}
	}
	if _, seen := s.spent[span.Name]; !seen {
		s.order = append(s.order, span.Name)
	}
	s.spent[span.Name] += span.Took()
	s.spans = append(s.spans, world.GPUSpan{Name: span.Name, Begin: span.Begin, End: span.End})
}

// record gives stats each total as "gpu <name>" and the frame's spans,
// and starts the next frame from none. A frame whose timings did not
// come back leaves stats as they were.
func (s *spanTotals) record(stats *world.Stats) {
	if len(s.order) == 0 {
		return
	}
	for _, name := range s.order {
		stats.Record("gpu "+name, s.spent[name])
	}
	stats.RecordGPUSpans(s.spans)
	s.order = s.order[:0]
	s.spans = s.spans[:0]
	clear(s.spent)
}
