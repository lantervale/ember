package css //nolint:testpackage // benchmarks with the package's unexported test helpers (el, page)

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

const cardRules = `
.card {
	container: card / inline-size;
}

@container card (min-width: 20em) {
	.item {
		color: #f00;
	}
}

@container card (width < 200px) and (not style(--dense: yes)) {
	.item {
		padding: 4px;
	}
}

@media (min-width: 40em) and (prefers-color-scheme: light) {
	.item {
		margin: 2px;
	}
}
`

// BenchmarkContainersResized is 100 containers of 20 elements crossing the
// widths their rules ask about, answered then restyled.
func BenchmarkContainersResized(b *testing.B) {
	narrow := boxes{}
	wide := boxes{}
	var cards []*dom.Node
	for range 100 {
		var items []*dom.Node
		for range 20 {
			items = append(items, el(dom.Div, "", "item"))
		}
		card := with(el(dom.Div, "", "card"), items...)
		narrow[card] = [2]float32{100, 50}
		wide[card] = [2]float32{600, 50}
		cards = append(cards, card)
	}
	root := page(cards...)

	rules, warns := Parse("bench.css", cardRules)
	if len(warns) > 0 {
		b.Fatal(warnings(warns))
	}
	sheets := []*Sheet{rules}
	tr := cascade.NewTransitions()
	tr.Compute(root, sheets)
	laidOut(root)

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sizes := narrow
		if i%2 == 0 {
			sizes = wide
		}

		requery(tr, root, sheets, sizes)
		laidOut(root)
	}
}
