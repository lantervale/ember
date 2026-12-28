package cascade

import "github.com/lantervale/ember/internal/agent"

// NewUsualTransitions are Transitions given the sets a program usually gives: what the
// benchmarks measure, as a page has them.
func NewUsualTransitions() *Transitions {
	tr := NewTransitions()
	tr.AddDefault(agent.Defaults())
	tr.AddDefault(agent.Base())
	tr.AddDefault(agent.Controls())

	return tr
}
