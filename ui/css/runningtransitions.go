//ember:token-free
package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
)

// RunningTransition is a transition of a longhand of an element, as
// scripts list it with getAnimations(): its times in seconds, Elapsed
// counted from its making, its delay included.
type RunningTransition struct {
	Property string
	Elapsed  float32
	Delay    float32
	Duration float32
}

// TransitionsOf are n's transitions not yet over, by their longhand's
// name.
func (t *Transitions) TransitionsOf(n *dom.Node) []RunningTransition {
	a := t.nodes[n]
	if a == nil {
		return nil
	}

	var out []RunningTransition
	for i, r := range a.runs {
		if r.ended {
			continue
		}
		running := RunningTransition{
			Property: longhands[i].name,
			Elapsed:  r.elapsed,
			Delay:    r.delay,
			Duration: r.length,
		}
		out = append(out, running)
	}
	slices.SortFunc(out, func(a, b RunningTransition) int { return strings.Compare(a.Property, b.Property) })

	return out
}

// SeekTransition puts n's transition of property at elapsed seconds from
// its making; false when none runs.
func (t *Transitions) SeekTransition(n *dom.Node, property string, elapsed float32) bool {
	t.touch()
	a := t.nodes[n]
	if a == nil {
		return false
	}
	i, ok := properties.Index[property]
	if !ok {
		return false
	}
	r := a.runs[i]
	if r == nil {
		return false
	}

	r.elapsed = elapsed
	restyle(n)

	return true
}
