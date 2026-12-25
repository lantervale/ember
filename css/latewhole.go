package css

import (
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/rules"
)

// lateWhole is lateOf for a value whose functions ask more than a late value may
// (settlesLate): a custom function, an if() and an attr() of a type read the
// registered properties, the medium, the scheme and the functions being called. A
// reader of the element replaces them all, and the maths that read the element
// with them; what it gives is the element's own.
func lateWhole[Specified any](
	name, written string,
	v []Component,
	read func([]Component) (Specified, bool),
) *rules.Late[Specified] {
	grammar := checks[name]
	settle := func(el rules.Element) (rules.Value[Specified], bool) {
		var none rules.Value[Specified]
		on, answering := el.(cascade.Answers)
		if !answering {
			return none, false
		}

		on.Alone()
		substituted, ok := readerOn(on).settle(name, written, v)
		if !ok {
			return none, false
		}
		if keyword := globalKeyword(substituted); keyword != "" {
			return rules.Value[Specified]{Keyword: rules.KeywordNamed(keyword)}, true
		}
		specified, ok := readBy(grammar, read, substituted)

		return rules.Value[Specified]{Specified: specified}, ok
	}

	return &rules.Late[Specified]{For: settle}
}

// settle is the value v of the property name, written in its declaration as
// written, with every function replaced; false where that leaves nothing valid.
func (r reader) settle(name, written string, v []Component) ([]Component, bool) {
	substituted, ok := r.substituteKeyed(written, v)
	if !ok || urlTainted(substituted, false) {
		return nil, false
	}

	settled := items(r.elementMath(substituted, name))

	return settled, len(settled) > 0
}
