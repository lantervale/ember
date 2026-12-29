package conditions

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// ContainerQuery asks a container, the nearest above the element that has its
// name, if it gives one, and answers its size features; its condition is nil
// for the name alone.
type ContainerQuery struct {
	name      string
	condition *Condition
	axes      Axes
	// scroll is set when the condition asks a scroll state, which only a
	// scroll-state container answers.
	scroll bool
}

// NewContainerQuery asks c of the nearest container named name, any with "".
func NewContainerQuery(name string, c *Condition) ContainerQuery {
	q := ContainerQuery{name: name, condition: c}
	if c != nil {
		q.axes = c.axes()
		q.scroll = c.readsScroll()
	}

	return q
}

// ContainerRule is an @container rule's queries, one of which must hold.
type ContainerRule struct {
	written string
	queries []ContainerQuery
	// viewport is set when one of its lengths is in a unit the viewport
	// measures.
	viewport bool
}

// NewContainerRule holds where one of queries does; written is the rule's
// prelude as its author wrote it.
func NewContainerRule(written string, queries ...ContainerQuery) *ContainerRule {
	viewport := slices.ContainsFunc(queries, func(q ContainerQuery) bool {
		return q.condition != nil && q.condition.readsViewport()
	})

	return &ContainerRule{written: written, queries: queries, viewport: viewport}
}

// Written is the rule's prelude as its author wrote it.
func (r *ContainerRule) Written() string { return r.written }

// ReadsStyle reports whether one of r's queries reads the container's
// custom properties: style(--x), style(--x: v) or a comparison of them.
func (r *ContainerRule) ReadsStyle() bool {
	return slices.ContainsFunc(r.queries, func(q ContainerQuery) bool {
		return q.condition != nil && q.condition.readsStyle()
	})
}

// Containers gives what a condition asks of each container.
type Containers interface {
	Subject(container *dom.Node) *Subject
}

// Contained reports whether one of r's queries holds for e, or for its
// pseudo-element when self, whose container may be e itself.
func Contained(r *ContainerRule, e *dom.Node, self bool, in Containers) bool {
	for i := range r.queries {
		if r.queries[i].answer(e, self, in) == yes {
			return true
		}
	}

	return false
}

// ReadsViewport reports whether a length of r is in a unit the viewport
// measures.
func ReadsViewport(r *ContainerRule) bool { return r.viewport }

// AnswersMoved reports whether some query of r answers otherwise for a than
// for b.
func AnswersMoved(r *ContainerRule, a, b *Subject) bool {
	for i := range r.queries {
		c := r.queries[i].condition
		if c != nil && c.answer(a) != c.answer(b) {
			return true
		}
	}

	return false
}

func (q *ContainerQuery) answer(e *dom.Node, self bool, in Containers) answer {
	a := e
	if !self && a != nil {
		a = dom.ParentOf(a)
	}

	for ; a != nil; a = dom.ParentOf(a) {
		st := dom.Data(a).Style
		if st == nil || !q.picks(st) {
			continue
		}
		if q.condition == nil {
			return yes
		}

		return q.condition.answer(in.Subject(a))
	}

	return unknown
}

func (q *ContainerQuery) picks(st *computed.Computed) bool {
	if q.name != "" && !slices.Contains(st.ContainerNames, q.name) {
		return false
	}
	if q.axes&^AxesOf(st.ContainerType) != 0 {
		return false
	}

	return !q.scroll || st.ContainerScrollState
}
