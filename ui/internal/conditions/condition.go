package conditions

import "slices"

type op uint8

const (
	opUnknown op = iota
	opNot
	opAll
	opAny
	opFeature
	// opProperty is a container's custom property.
	opProperty
	// opCompare compares values of custom properties.
	opCompare
	// opScroll is a feature of a container's scroll state.
	opScroll
)

// Condition is a question, or several joined, asked of a Subject. Its zero
// value is a question ui doesn't know, which neither holds nor fails.
type Condition struct {
	op   op
	kids []Condition
	// feature and bounds are a feature's: every bound must hold; none asks
	// whether the feature is on at all.
	feature *Feature
	bounds  []Bound
	// name is a custom property's or a scroll state's, word the value
	// asked of a feature that has words, value the one asked of a custom
	// property, as the language keeps it, and valued set when it is.
	name   string
	word   string
	value  any
	valued bool
	// comparison is opCompare's.
	comparison Unread
}

// Unknown is a question ui doesn't know.
func Unknown() Condition { return Condition{} }

// Not holds where c fails.
func Not(c Condition) Condition {
	return Condition{op: opNot, kids: []Condition{c}}
}

// All holds where each of cs does.
func All(cs ...Condition) Condition {
	return Condition{op: opAll, kids: cs}
}

// AnyOf holds where one of cs does, never with none.
func AnyOf(cs ...Condition) Condition {
	return Condition{op: opAny, kids: cs}
}

// On holds where f is a number other than 0, or a word that doesn't mean off.
func On(f *Feature) Condition {
	return Condition{op: opFeature, feature: f}
}

// Is holds where f is word.
func Is(f *Feature, word string) Condition {
	return Condition{op: opFeature, feature: f, word: word}
}

// Within holds where f is within each of bounds.
func Within(f *Feature, bounds ...Bound) Condition {
	return Condition{op: opFeature, feature: f, bounds: bounds}
}

// Has holds in a container that has the custom property name.
func Has(name string) Condition {
	return Condition{op: opProperty, name: name}
}

// HasValue holds in a container whose custom property name is value, as
// the language keeps it.
func HasValue(name string, value any) Condition {
	return Condition{op: opProperty, name: name, value: value, valued: true}
}

// Compared holds in a container whose Reader finds that the comparison v
// does.
func Compared(v Unread) Condition {
	return Condition{op: opCompare, comparison: v}
}

// Scroll holds in a container whose scroll state name is word, or is on with
// no word.
func Scroll(name, word string) Condition {
	return Condition{op: opScroll, name: name, word: word}
}

// Holds reports whether c does for s.
func Holds(c *Condition, s *Subject) bool { return c.answer(s) == yes }

func (c *Condition) answer(s *Subject) answer {
	switch c.op {
	case opNot:
		return -c.kids[0].answer(s)
	case opAll:
		result := yes
		for i := range c.kids {
			result = min(result, c.kids[i].answer(s))
		}

		return result
	case opAny:
		result := no
		for i := range c.kids {
			result = max(result, c.kids[i].answer(s))
		}

		return result
	case opFeature:
		return c.featureAnswer(s)
	case opProperty:
		value, has := s.vars.Get(c.name)

		return answerOf(has && (!c.valued || value.Value == c.value))
	case opCompare:
		return answerOf(s.reader.Compare(c.comparison))
	case opScroll:
		return c.scrollAnswer(s)
	case opUnknown:
	}

	return unknown
}

func (c *Condition) featureAnswer(s *Subject) answer {
	f := c.feature
	if f.axes&^s.sized != 0 {
		return unknown
	}
	if f.kind == Word {
		return c.wordAnswer(s.medium)
	}

	is := f.of(s.medium)
	if len(c.bounds) == 0 {
		return answerOf(is != 0)
	}
	for _, b := range c.bounds {
		if !b.holds(is, s) {
			return no
		}
	}

	return yes
}

func (c *Condition) wordAnswer(m Media) answer {
	f := c.feature
	is := f.word(m)
	if c.word == "" {
		return answerOf(is != f.off)
	}
	if is == c.word {
		return yes
	}

	return answerOf(f.also != nil && f.also(m) == c.word)
}

// axes are the axes c's size features read.
func (c *Condition) axes() Axes {
	var a Axes
	if c.feature != nil {
		a = c.feature.axes
	}
	for i := range c.kids {
		a |= c.kids[i].axes()
	}

	return a
}

func (c *Condition) readsViewport() bool {
	if slices.ContainsFunc(c.bounds, func(b Bound) bool { return b.value.viewport }) {
		return true
	}

	return slices.ContainsFunc(c.kids, func(k Condition) bool { return k.readsViewport() })
}

func (c *Condition) readsScroll() bool {
	if c.op == opScroll {
		return true
	}

	return slices.ContainsFunc(c.kids, func(k Condition) bool { return k.readsScroll() })
}
