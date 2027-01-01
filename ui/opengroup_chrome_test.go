//go:build chrome

package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestDetailsOfOneNameAreAsInChrome presses the summaries of a few details in turn, in Chrome and
// here, and holds which are open after each.
func TestDetailsOfOneNameAreAsInChrome(t *testing.T) {
	folds := func() []*ui.Node {
		return []*ui.Node{
			question("a", "g"),
			question("b", "g", ui.Open()),
			question("c", "g", ui.Open()),
			question("d", "G", ui.Open()),
			question("e", "", ui.Open()),
		}
	}
	presses := []int{0, 2, 2, 3, 1, 4}

	d := usual.Document()
	d.Body().Append(folds()...)
	srv, _ := uichrome.Serve(t, d, nil, 0)
	s := uichrome.Open(t, srv.URL, geom.V2(400, 600), 1)
	const open = `[...document.querySelectorAll("details")].filter((d) => d.open).map((d) => d.id).join(" ")`
	var first string
	s.Eval(open, &first)
	chromes := []string{first}
	for _, at := range presses {
		var middle []float32
		s.Eval(`(() => {
			const box = document.querySelectorAll("summary")[`+string(rune('0'+at))+`].getBoundingClientRect();
			return [box.x + box.width / 2, box.y + box.height / 2];
		})()`, &middle)
		s.Click(middle[0], middle[1], 0)

		var now string
		s.Eval(open, &now)
		chromes = append(chromes, now)
	}

	q := newQuestions(t, folds()...)
	ours := []string{q.open(t)}
	for _, at := range presses {
		summary := q.around.Children()[at].Children()[0]
		q.live.clickAt(summary)
		ours = append(ours, q.open(t))
	}

	assert.Equal(t, []string{"b d e", "a d e", "c d e", "d e", "e", "b e", "b"}, chromes)
	assert.Equal(t, chromes, ours)
}
