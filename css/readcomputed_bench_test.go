package css //nolint:testpackage // reads computed values on the page the restyling benchmarks build

import (
	"testing"

	"github.com/lantervale/ember/internal/dom"
)

// BenchmarkReadComputed reads computed values as a page's getComputedStyle does, of
// each section of the page of design tokens, whose every declaration reads a token:
// one longhand of its own, one a shorthand gives, and all of them.
func BenchmarkReadComputed(b *testing.B) {
	root, sheets := tokens(b, true)
	tr := tokenStyles(root, sheets)
	var sections []*dom.Node
	dom.Walk(root, func(n *dom.Node) bool {
		if _, own := n.Attr("style"); own {
			sections = append(sections, n)
		}

		return true
	})

	one := func(name string) func(*testing.B) {
		return func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for _, n := range sections {
					inspect(tr.Element(n)).ComputedValue(name)
				}
			}
			perElement(b, len(sections))
		}
	}
	b.Run("a longhand", one("background-color"))
	b.Run("a shorthand's side", one("padding-left"))
	b.Run("all", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for _, n := range sections {
				inspect(tr.Element(n)).Computed()
			}
		}
		perElement(b, len(sections))
	})
}

func perElement(b *testing.B, count int) {
	b.Helper()
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(count), "ns/element")
}
