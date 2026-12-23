package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// A late value is one only an element can settle (decision 0299, phase 5): a
// declaration read through var() or env() keeps, beside its tokens, a
// style.Late of the property's own type, made once at parse. The engine calls
// it on each element and handles no token for it: what comes back is a
// specified value it places, a keyword of the cascade, or false, the property
// then unset. Today a width read through variables and the environment is
// late this way; the other late functions stay on the token path.

// settlesLate reports whether the late functions of v, at any depth, are
// those a late value replaces: var() and env().
func settlesLate(v []Component) bool {
	for _, c := range v {
		if c.Kind == Function && substitutes(c) && !isFn(c, "var") && !isFn(c, "env") {
			return false
		}
		if !settlesLate(c.Args) {
			return false
		}
	}

	return true
}

// lateOf is the late value of the described longhand name whose value v is
// read through variables and the environment: on an element, the var() and
// env() of v are replaced by what the element answers, the result is held to
// the property's grammar as a substituted value is, then read with the
// property's own read.
func lateOf[Specified any](
	name string,
	v []Component,
	read func([]Component) (Specified, bool),
) *style.Late[Specified] {
	grammar := checks[name]
	settle := func(el style.Element) (style.Value[Specified], bool) {
		var none style.Value[Specified]
		substituted, ok := replaceVariables(el, v)
		if !ok {
			return none, false
		}
		substituted = items(substituted)
		if len(substituted) == 0 {
			return none, false
		}
		if keyword := globalKeyword(substituted); keyword != "" {
			return style.Value[Specified]{Keyword: rules.KeywordNamed(keyword)}, true
		}
		if urlTainted(substituted, false) {
			return none, false
		}
		if grammar != nil && grammar(substituted) != nil {
			return none, false
		}
		specified, ok := read(substituted)
		if !ok {
			return none, false
		}

		return style.Value[Specified]{Specified: specified}, true
	}

	return &style.Late[Specified]{For: settle}
}

// replaceVariables is v with each var() and env() replaced by what it stands
// for on el, at any depth; false where one stands for nothing. A value that
// is one such function is what it stands for, nothing copied.
func replaceVariables(el style.Element, v []Component) ([]Component, bool) {
	if !hasVar(v) {
		return v, true
	}
	if whole, alone := soleWord(v); alone && whole.Kind == Function && (isFn(whole, "var") || isFn(whole, "env")) {
		return replacedValue(el, whole)
	}
	out := make([]Component, 0, len(v))
	for _, c := range v {
		switch {
		case c.Kind == Function && (isFn(c, "var") || isFn(c, "env")):
			value, ok := replacedValue(el, c)
			if !ok {
				return nil, false
			}
			out = append(out, value...)
		case len(c.Args) > 0:
			args, ok := replaceVariables(el, c.Args)
			if !ok {
				return nil, false
			}
			c.Args = args
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}

	return out, true
}

// replacedValue is what var() or env() c stands for on el: the custom
// property or the environment variable it names, a custom property tainted
// whole when any part of it is, else its fallback with its own functions
// replaced; false when it has neither.
func replacedValue(el style.Element, c Component) ([]Component, bool) {
	args := trim(c.Args)
	if len(args) == 0 || args[0].Kind != Ident {
		return nil, false
	}
	name := args[0].Text
	rest := trim(args[1:])
	if isFn(c, "env") && len(rest) > 0 && rest[0].Kind != Comma {
		// envValue refuses it before it looks the name up
		return nil, false
	}
	var kept any
	var answered bool
	switch {
	case isFn(c, "var") && strings.HasPrefix(name, "--"):
		kept, answered = el.Custom(name)
	case isFn(c, "env"):
		kept, answered = el.Environment(name)
	default:
		return nil, false
	}
	if answered {
		value, ours := kept.([]Component)
		if !ours {
			return nil, false
		}

		return taintedWhole(value), true
	}
	if len(rest) == 0 || rest[0].Kind != Comma {
		return nil, false
	}

	return replaceVariables(el, trim(rest[1:]))
}

// lateAsks is what the element noted of the questions a late value asked
// while it was settled: tokenPath when a variable it read holds what the
// token path works out on the element (the sibling functions, random());
// unshared when an answer was the document's and not the custom
// properties' (the environment), so the value is kept for no other element.
type lateAsks struct {
	tokenPath, unshared bool
}

// Custom is style.Element's: the custom property name on the element, as the
// language keeps it ([]Component behind the interface), false where it is not
// set or in a cycle. In the model the custom properties are the one question
// a late value asks, and the map that holds them is the record of it: a
// settled value is shared by the elements whose map it is (settled), and a
// property set later gives the element another map. A value that holds the
// sibling functions or random(), which the element answers where the value
// is used, is noted (lateAsks): the token path works it out, as before.
func (x *ctx) Custom(name string) (any, bool) {
	value, ok := x.lookup(name)
	if !ok {
		return nil, false
	}
	if readsElement(value) {
		x.late.tokenPath = true
	}

	return value, true
}

// Environment is style.Element's: the environment variable name, as the
// language keeps it, false where the environment defines no such name. Its
// answer is the document's, not the custom properties': noted (lateAsks),
// so the settled value is kept for no other element, as a substituted one
// that read the environment was not.
func (x *ctx) Environment(name string) (any, bool) {
	x.late.unshared = true
	value, ok := x.env.variable(name)
	if !ok {
		return nil, false
	}

	return value, true
}

// settled is d's late value settled on the element (prop.settle), kept for
// the elements whose custom properties are the same map as the substituted
// values are (subCache); settled on each element when the cache is off, or
// when an answer was not the custom properties' (lateAsks.unshared). False
// in the last place when a variable it read holds what the element itself
// answers (lateAsks.tokenPath): the value is then the token path's, and
// kept for no one.
func (x *ctx) settled(p prop, d *Declaration, late any) (any, rules.Keyword, bool, bool) {
	key, keyed := x.subKeyOf(d)
	if keyed {
		if e, found := x.varsCache.subs.findSettled(key); found {
			return e.specified, e.keyword, e.ok, true
		}
	}
	x.late = lateAsks{}
	specified, keyword, ok := p.settle(x, late)
	asked := x.late
	x.late = lateAsks{}
	if asked.tokenPath {
		return nil, rules.NoKeyword, false, false
	}
	if keyed && !asked.unshared {
		x.varsCache.subs.storeSettled(key, lateEntry{specified: specified, keyword: keyword, ok: ok})
	}

	return specified, keyword, ok, true
}
