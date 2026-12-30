package css

import (
	"strings"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

// A reader replaces the functions of a declaration only an element can
// answer, var(), env(), attr(), if(), a custom function and the maths that
// read the element, by what they stand for. It is the language's half of
// computing a style (decision 0299): it reads tokens and asks the element,
// through answers, for all the rest. One is made for each reading (readerOn).
type reader struct {
	*reading
	on cascade.Answers
}

// readerOn is a reader of one value, or of an element's custom properties, that
// asks on.
func readerOn(on cascade.Answers) reader { return reader{reading: &reading{}, on: on} }

// reading is where a reader stands in the declaration it reads.
type reading struct {
	// randomProp is the property whose declaration is being
	// substituted, and earlyAt how many random()s its typed attr()s
	// gave, keyed ua-early-<property>-<n>.
	randomProp string
	earlyAt    int
	// refused is why a registered custom property has not its value.
	refused computed.Refusal
	// calls counts the custom functions the declaration calls, and
	// invocation names the one being called, which an element-scoped
	// random() in it is keyed to besides the element.
	calls      int
	invocation string
	// randomAt counts the random()s the declaration's if() conditions
	// read.
	randomAt int
	// wrapNumbers has a random() worked out to a number other than an
	// integer written in calc(), for a grammar of integers.
	wrapNumbers bool
	// frames are the custom functions being called, the innermost last.
	frames []*frame
	// entering are the custom functions a default is being worked out
	// for, before they are called, the innermost last.
	entering []*functionEntry
	// inContent is set while content's value is substituted, whose attr()
	// of a name alone content reads itself.
	inContent bool
	// readTainted is set while an if() is answered once one of its
	// conditions read a tainted value (taint.go).
	readTainted bool
	// raw are the custom properties the element declares, and vars those
	// worked out so far, nil for an invalid one (customproperties.go).
	raw  map[string]*Declaration
	vars map[string][]Component
	// resolving are the custom properties being resolved, and stack the
	// same, the innermost last, after font-size or line-height while their
	// var()s are, among the attributes whose value is read; cyclic are those found in a cycle, which compute as
	// invalid.
	resolving map[string]bool
	stack     []string
	cyclic    map[string]bool
	// within are the attributes whose own text is being read, the innermost
	// last: none in the custom property, the local or the function that text
	// names (outsideAttributes).
	within []string
	// fontRead is set once a registered custom property read a unit of
	// the element's font, lineRead once one read lh.
	fontRead, lineRead bool
}

// substitute replaces every var() in v, and the other functions the
// cascade replaces as it does (substitutes); false where one is invalid, or
// where the value gets longer than maxValueText.
func (r reader) substitute(v []Component) ([]Component, bool) {
	if !hasVar(v) {
		return v, true
	}

	out, _, ok := r.substituteAfter(v, 0)

	return out, ok
}

// substituteAfter is substitute of v, a part of a value that is written
// characters long before it, and how long the value is with v.
func (r reader) substituteAfter(v []Component, written int) ([]Component, int, bool) {
	if !hasVar(v) {
		return v, written + writtenLength(v), true
	}

	out := make([]Component, 0, len(v))
	for _, c := range v {
		if val, ok, replaced := r.replaced(c); replaced {
			written += writtenLength(val)
			if !ok || written > maxValueText {
				return nil, written, false
			}
			out = append(out, val...)
			continue
		}

		if len(c.Args) == 0 {
			written += componentLength(c)
			out = append(out, c)
			continue
		}

		args, longer, ok := r.substituteAfter(c.Args, written+len(c.Text)+bracketsLength)
		if !ok {
			return nil, longer, false
		}
		written = longer
		c.Args = args
		out = append(out, c)
	}

	return out, written, true
}

// replaced is what c stands for when it is a function substitute
// replaces here: var(), env(), if(), attr() and a custom function's
// call; replaced is false for any other component.
func (r reader) replaced(c Component) ([]Component, bool, bool) {
	if c.Kind != Function {
		return nil, false, false
	}
	var val []Component
	var ok bool
	switch {
	case strings.EqualFold(c.Text, "var"):
		val, ok = r.varValue(c)
	case strings.EqualFold(c.Text, "env"):
		val, ok = r.envValue(c)
	case strings.EqualFold(c.Text, "if"):
		val, ok = r.ifValue(c)
	case strings.EqualFold(c.Text, "attr") && (!r.inContent || len(trim(c.Args)) != 1):
		val, ok = r.attrValue(c)
	case isCall(c):
		val, ok = r.call(c)
	default:
		return nil, false, false
	}
	return val, ok, true
}

// varValue is what var() c stands for: the custom property of the
// custom functions being called or of the element, else its fallback.
func (r reader) varValue(c Component) ([]Component, bool) {
	args := trim(c.Args)
	if len(args) == 0 || args[0].Kind != Ident || !strings.HasPrefix(args[0].Text, "--") {
		return nil, false
	}
	val, ok := r.named(args[0].Text)
	if ok {
		return taintedWhole(val), true
	}
	rest := trim(args[1:])
	if len(rest) == 0 || rest[0].Kind != Comma {
		return nil, false
	}
	return r.substitute(trim(rest[1:]))
}

// named is the custom property name where the reader stands: that of the custom
// functions being called, else the element's.
func (r reader) named(name string) ([]Component, bool) {
	value, ok, found := r.frameVar(name)
	if found {
		return value, ok
	}

	return r.lookup(name)
}

// envValue is what env() c stands for: its variable, else its fallback,
// false when it has neither.
func (r reader) envValue(c Component) ([]Component, bool) {
	args := trim(c.Args)
	if len(args) == 0 || args[0].Kind != Ident {
		return nil, false
	}
	rest := trim(args[1:])
	if len(rest) > 0 && rest[0].Kind != Comma {
		return nil, false
	}
	if kept := environmentOf(r.on, args[0].Text); kept.ours {
		return kept.value, true
	}
	if len(rest) == 0 {
		return nil, false
	}
	return r.substitute(trim(rest[1:]))
}

// substituteKeyed is value, which a declaration gives prop as it names it,
// substituted, each random() it then holds given the key Chrome writes for it
// (keyRandoms), as one a var() or an attr() brought in is keyed only once
// substituted; a typed attr()'s own random()s are keyed ua-early-<property>-<n>.
func (r reader) substituteKeyed(prop string, value []Component) ([]Component, bool) {
	r.randomProp, r.earlyAt, r.calls, r.randomAt = prop, 0, 0, 0
	v, ok := r.substitute(value)
	r.randomProp = ""
	if ok && hasRandom(v) && !onlyRandom(value) {
		v = keyRandoms(v, prop)
	}
	return v, ok
}
