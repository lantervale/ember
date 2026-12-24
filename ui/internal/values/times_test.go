package values_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// The transition lists are given as soon as one longhand is, an empty list
// among them; none given, the element keeps the transitions it had.
func TestTransitionsAreGivenByAnyOfTheirLists(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		lists values.Transitions
		want  bool
	}{
		{"none", values.Transitions{}, false},
		{"properties", values.Transitions{Properties: []string{"opacity"}}, true},
		{"durations", values.Transitions{Durations: []float32{1}}, true},
		{"easings", values.Transitions{Easings: []computed.Easing{{}}}, true},
		{"delays", values.Transitions{Delays: []float32{0}}, true},
		{"discrete, empty", values.Transitions{Discrete: []bool{}}, true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, c.want, c.lists.Given())
		})
	}
}
