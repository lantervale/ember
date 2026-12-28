package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// An element that a moving transform or filter has hold its fixed boxes is styled again when the
// move starts and when it ends, and at no frame between.
func TestAMovingHolderIsStyledAtItsStartAndItsEndAlone(t *testing.T) {
	for _, move := range []string{
		"@keyframes a { to { transform: scale(2) } } #box { animation: a 1s linear }",
		"@keyframes a { to { filter: blur(2px) } } #box { animation: a 1s linear }",
		"@keyframes a { to { rotate: 90deg } } #box { animation: a 0.25s linear 4 alternate }",
	} {
		t.Run(move, func(t *testing.T) {
			sheet, warns := Parse("test.css", move)
			assert.Empty(t, warns)
			sheets := []*rules.Sheet{sheet}
			root := page(with(el(dom.Div, "box"), el(dom.P, "inside")))
			moving := cascade.NewTransitions()
			moving.Compute(root, sheets)

			for range 9 {
				moving.Step(0.1)
				moving.Compute(root, sheets)
				assert.Zero(t, moving.Restyles().Own, "while it runs")
			}
			moving.Step(0.2)
			moving.Compute(root, sheets)
			assert.Equal(t, 1, moving.Restyles().Own, "once it ended")
			moving.Step(0.1)
			moving.Compute(root, sheets)
			assert.Zero(t, moving.Restyles().Own, "after it")
		})
	}
}
