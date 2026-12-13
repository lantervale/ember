package gpu

import (
	"time"

	"github.com/lantervale/ember/world"
)

// spanTotals adds up the GPU's spans of one frame by name, in the order
// they were first read: the passes of one name, such as the pictures of
// one element and the effects they run, count as one cost.
type spanTotals struct {
	order []string
	spent map[string]time.Duration
}

// add adds d to the span called name.
func (s *spanTotals) add(name string, d time.Duration) {
	if s.spent == nil {
		s.spent = map[string]time.Duration{}
	}
	if _, seen := s.spent[name]; !seen {
		s.order = append(s.order, name)
	}
	s.spent[name] += d
}

// record gives stats each total as "gpu <name>", and starts the next
// frame from none.
func (s *spanTotals) record(stats *world.Stats) {
	for _, name := range s.order {
		stats.Record("gpu "+name, s.spent[name])
	}
	s.order = s.order[:0]
	clear(s.spent)
}
