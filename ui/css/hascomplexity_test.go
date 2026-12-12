package css //nolint:testpackage // reads computed styles off dom

import (
	"testing"
	"time"

	"github.com/lantervale/ember/ui/internal/dom"
)

// hasEvaluated is how many answers has() has worked out so far.
func hasEvaluated() int {
	hasPass.Lock()
	defer hasPass.Unlock()

	return hasPass.evaluated
}

// A rule's :has() on an ancestor is asked of it once through a pass,
// whatever the number of subjects under it: css/selectors/invalidation/
// has-complexity restyles 25,000 spans under one main with its eight
// rules, each :has() worked out once for the one anchor; the wall bound
// is a backstop, the count holds under any load.
func TestHasOnAnAncestorIsAskedOncePerPass(t *testing.T) {
	main := el(dom.Div, "main")
	container := el(dom.Div, "container")
	subject := el(dom.Div, "subject", "subject")
	for range 25000 {
		container.Append(el(dom.Span, ""))
	}
	root := page(with(main, container, subject))
	sheets := []*Sheet{sheet(t, `
div, span { color: #808080 }
#main:has(span) .subject { color: #f00 }
#main:has(span + span) .subject { color: #0f0 }
#main:has(span + final) .subject { color: #00f }
#main:has(nonexistent + span) .subject { color: #000 }
#main:has(span) span { color: #000 }
#main:has(nonexistent) span { color: #000 }
#main:has(div div span) .subject { color: #800080 }
`)}
	const hasRules = 7

	compute := func(step string, want string) {
		before := hasEvaluated()
		start := time.Now()
		Compute(root, sheets)
		took := time.Since(start)
		evaluated := hasEvaluated() - before

		t.Logf("%s in %s, has() worked out %d times", step, took, evaluated)
		if evaluated > hasRules {
			t.Errorf("%s: has() worked out %d times, more than its %d rules", step, evaluated, hasRules)
		}
		if took > 30*time.Second {
			t.Errorf("%s in %s, more than 30 s", step, took)
		}
		if got := styleOf(subject).Color; got != hex(want) {
			t.Errorf("%s: the subject is %v, not %s", step, got, want)
		}
	}
	compute("25,000 spans restyled", "#0f0")

	for range 24999 {
		container.Append(el(dom.Span, ""))
	}
	container.Append(dom.NewNamedElement("final"))
	compute("25,000 more and a final", "#00f")

	div := el(dom.Div, "")
	for range 25000 {
		div.Append(el(dom.Span, ""))
	}
	container.Append(div)
	compute("a div of 25,000 spans", "#800080")

	container.Remove(div)
	compute("the div removed", "#00f")
}
