package css

import (
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// wholeReading is an element that lends its reader whole, for what a function
// asks besides the questions of style.Element: a custom function, an if() and an
// attr() of a type read the registered properties, the medium, the scheme and the
// functions being called. What it answers is the element's own.
type wholeReading interface {
	wholeReader() reader
}

// wholeReader is wholeReading's: no other element shares a value read with it.
func (x *ctx) wholeReader() reader {
	x.late.unshared = true

	return x.reader()
}

// lateWhole is lateOf for a value whose functions ask more than a late value may
// (settlesLate): the element's reader replaces them all, and the maths that read
// the element with them.
func lateWhole[Specified any](
	name, written string,
	v []Component,
	read func([]Component) (Specified, bool),
) *style.Late[Specified] {
	grammar := checks[name]
	settle := func(el style.Element) (style.Value[Specified], bool) {
		var none style.Value[Specified]
		own, lends := el.(wholeReading)
		if !lends {
			return none, false
		}

		substituted, ok := own.wholeReader().settle(name, written, v)
		if !ok {
			return none, false
		}
		if keyword := globalKeyword(substituted); keyword != "" {
			return style.Value[Specified]{Keyword: rules.KeywordNamed(keyword)}, true
		}
		specified, ok := readBy(grammar, read, substituted)

		return style.Value[Specified]{Specified: specified}, ok
	}

	return &style.Late[Specified]{For: settle}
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
