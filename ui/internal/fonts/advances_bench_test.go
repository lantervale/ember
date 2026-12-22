package fonts //nolint:testpackage // benchmarks unexported internals

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/ui/internal/computed"
)

// BenchmarkAdvanceOfAPage measures a page's worth of words as a layout
// does, each word once, a third of them seen before, as the article of
// the bench's corpus has them.
func BenchmarkAdvanceOfAPage(b *testing.B) {
	s := Builtin()
	f := computed.Font{Family: []string{"Go"}, Size: 16, Weight: 400}
	sentence := "the war began in Europe when Germany invaded Poland and the allies declared war; " +
		"the article tells of the years that followed, their battles and their cost, "
	text := strings.Fields(strings.Repeat(sentence, 40))
	b.ReportAllocs()
	for b.Loop() {
		s.advances.forget()
		for _, w := range text {
			s.Advance(f, w)
		}
	}
}

// BenchmarkAdvanceSeenBefore measures words a layout before measured.
func BenchmarkAdvanceSeenBefore(b *testing.B) {
	s := Builtin()
	f := computed.Font{Family: []string{"Go"}, Size: 16, Weight: 400}
	text := strings.Fields("the war began in Europe when Germany invaded Poland and the allies declared war")
	for _, w := range text {
		s.Advance(f, w)
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, w := range text {
			s.Advance(f, w)
		}
	}
}
