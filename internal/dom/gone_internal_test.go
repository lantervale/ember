package dom

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

// TestElementsPutBackLeaveNoneBehind takes rows out and puts them back while css does not run: what
// their list keeps of them does not grow.
func TestElementsPutBackLeaveNoneBehind(t *testing.T) {
	for name, turn := range map[string]func(list, first, second *Node){
		"one": func(list, first, _ *Node) {
			first.Remove()
			list.Append(first)
		},
		"two in the same order": func(list, first, second *Node) {
			first.Remove()
			second.Remove()
			list.Append(first, second)
		},
		"two in the other order": func(list, first, second *Node) {
			first.Remove()
			second.Remove()
			list.Append(second, first)
		},
	} {
		t.Run(name, func(t *testing.T) {
			list, first, second, third := NewElement(Div), NewElement(P), NewElement(P), NewElement(P)
			list.Append(first, second, third)
			for _, n := range list.Children() {
				n.pipe.Style = &computed.Computed{}
				n.pipe.Settle(false)
			}
			third.Remove()

			for range 100 {
				turn(list, first, second)
			}

			assert.LessOrEqual(t, cap(list.pipe.gone()), 8)
			assert.Equal(t, []*Node{third}, list.pipe.TakeGone())
		})
	}
}
