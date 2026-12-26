package conditions

import "slices"

// Query asks a medium for its kind and for a condition.
type Query struct {
	condition *Condition
	not       bool
	other     bool
	malformed bool
}

// NewQuery holds where c does, or on any screen with a nil c.
func NewQuery(c *Condition) Query { return Query{condition: c} }

// Malformed is a query that never holds, whatever it asks.
func Malformed() Query { return Query{malformed: true} }

// Elsewhere is q asked of a medium that is no screen, such as paper.
func (q Query) Elsewhere() Query {
	q.other = true

	return q
}

// Not is the query that holds where q fails.
func (q Query) Not() Query {
	q.not = !q.not

	return q
}

func (q Query) matches(s *Subject) bool {
	if q.malformed {
		return false
	}

	result := answerOf(!q.other)
	if q.condition != nil {
		result = min(result, q.condition.answer(s))
	}
	if q.not {
		result = -result
	}

	return result == yes
}

// List is an @media rule's queries, one of which must hold.
type List struct {
	written string
	queries []Query
	// asked is the condition of a list made of one alone, nil for one read from a text.
	asked *Condition
}

// NewList holds where one of queries does, or everywhere with none; written
// is the list as its author wrote it.
func NewList(written string, queries ...Query) *List {
	return &List{written: written, queries: queries}
}

// Asking holds where c, a condition written in Go, does: it has no text of its own.
func Asking(c Condition) *List {
	return &List{
		queries: []Query{NewQuery(&c)},
		asked:   &c,
	}
}

// Asked is the condition l was made of (Asking), nil for a list read from a text.
func (l *List) Asked() *Condition { return l.asked }

// Written is the list as its author wrote it, "" for one of a condition in Go.
func (l *List) Written() string { return l.written }

// Matches reports whether one of l's queries holds for s, always with none.
func Matches(l *List, s *Subject) bool {
	if len(l.queries) == 0 {
		return true
	}

	return slices.ContainsFunc(l.queries, func(q Query) bool { return q.matches(s) })
}
