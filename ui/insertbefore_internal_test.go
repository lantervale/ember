package ui

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// TestAPageChangedByInsertBeforeIsAsOneMadeSo moves and adds rows in a list whose style
// reads the place of each, against a page made with the rows in that order.
func TestAPageChangedByInsertBeforeIsAsOneMadeSo(t *testing.T) {
	const sheet = `
		div { height: 1px }
		.row { height: 10px }
		.row:first-child { height: 20px }
		.row:nth-child(3n) { height: 30px }
		.odd + .row { width: 40px }
		.row:last-child { width: 50px }
		.list:has(.odd + .odd) { margin-left: 7px }
	`
	size := geom.V2(300, 400)
	row := func(kind int) *Node {
		return Div(Class([]string{"row", "row odd"}[kind]), Div(Text("inside")))
	}
	page := func(rows ...*Node) (*Document, *Node) {
		list := Div(Class("list"))
		list.Append(rows...)
		d := usualDocument(sheetText(sheet))
		d.Body().Append(list)
		d.Layout(size)

		return d, list
	}

	for seed := range uint64(8) {
		r := rand.New(rand.NewPCG(seed, 1656))
		kinds := []int{0, 1, 0}
		d, list := page(row(0), row(1), row(0))
		for step := range 25 {
			rows := list.Children()
			at := r.IntN(len(rows))
			if r.IntN(2) == 0 {
				kind := r.IntN(2)
				list.InsertBefore(row(kind), rows[at])
				kinds = slices.Insert(kinds, at, kind)
			} else if from := r.IntN(len(rows)); from != at {
				list.InsertBefore(rows[from], rows[at])
				kind := kinds[from]
				kinds = slices.Delete(kinds, from, from+1)
				if from < at {
					at--
				}
				kinds = slices.Insert(kinds, at, kind)
			}
			d.Layout(size)

			made := make([]*Node, len(kinds))
			for i, kind := range kinds {
				made[i] = row(kind)
			}
			_, fresh := page(made...)

			for i, n := range list.Children() {
				want := dom.BorderBoxOf(fresh.Children()[i])
				require.Equal(t, want, dom.BorderBoxOf(n), "seed %d, step %d, row %d", seed, step, i)
			}
		}
	}
}
