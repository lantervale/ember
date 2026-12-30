package css

import (
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/values"
)

// substitutes reports whether c is a function the cascade replaces on
// each element: var(), env(), attr(), if() and a custom function; or one
// of the math functions that read the element, sibling-index(),
// sibling-count() and random().
func substitutes(c Component) bool {
	if c.Kind != Function {
		return false
	}
	if isCall(c) {
		return true
	}
	switch strings.ToLower(c.Text) {
	case "var", "env", "attr", "if", fnSiblingIndex, fnSiblingCount, fnRandom:
		return true
	}
	return false
}

const (
	fnSiblingIndex = "sibling-index"
	fnSiblingCount = "sibling-count"
	fnRandom       = "random"
)

// ifValue is what if() c stands for: the value of its first branch
// whose condition holds, nothing when none does; tainted as a whole when
// a condition read a tainted value.
func (r reader) ifValue(c Component) ([]Component, bool) {
	outer := r.readTainted
	r.readTainted = false
	v, ok := r.branchValue(c)
	if r.readTainted {
		v = tainted(v)
	}
	r.readTainted = outer
	return v, ok
}

// branchValue is the value of c's first branch whose condition holds.
func (r reader) branchValue(c Component) ([]Component, bool) {
	for _, branch := range splitOn(c.Args, func(c Component) bool { return c.Kind == Semicolon }) {
		branch = trim(branch)
		if len(branch) == 0 {
			continue
		}
		colon := -1
		for i, b := range branch {
			if b.Kind == Colon {
				colon = i
				break
			}
		}
		if colon < 0 {
			return nil, false
		}
		holds, ok := r.condition(items(branch[:colon]))
		if !ok {
			return nil, false
		}
		if holds {
			return r.substitute(trim(branch[colon+1:]))
		}
	}
	return nil, true
}

// condition answers an if() condition: else, or style(), media() and
// supports() queries joined by and, or or not, false for one it can't
// read.
func (r reader) condition(cs []Component) (bool, bool) {
	if len(cs) == 1 && isWord(cs[0], "else") {
		return true, true
	}

	return joinedTests(cs, r.test)
}

// joinedTests answers cs, what test answers joined by and, or or not, false where it
// can't be read. Each part is asked, for the custom properties it reads.
func joinedTests(cs []Component, test func(Component) (bool, bool)) (bool, bool) {
	if len(cs) == 0 {
		return false, false
	}
	if isWord(cs[0], "not") {
		if len(cs) != 2 {
			return false, false
		}
		v, ok := test(cs[1])
		return !v, ok
	}
	result, ok := test(cs[0])
	joined := ""
	for i := 1; ok && i < len(cs); i += 2 {
		if i+1 >= len(cs) || !isWord(cs[i], "and", "or") || joined != "" && !isWord(cs[i], joined) {
			return false, false
		}
		joined = strings.ToLower(cs[i].Text)
		var next bool
		next, ok = test(cs[i+1])
		if joined == kwAnd {
			result = result && next
		} else {
			result = result || next
		}
	}
	return result, ok
}

// test answers one query of an if() condition.
func (r reader) test(c Component) (bool, bool) {
	switch {
	case c.Kind == LParen:
		return r.condition(items(c.Args))
	case c.Kind != Function:
		return false, false
	}
	switch strings.ToLower(c.Text) {
	case fnStyle:
		return r.styleCondition(c.Args)
	case "media":
		p := mediaParser{warn: func(Pos, string, ...any) {}}
		q := c.Args
		if feature(items(q)) {
			q = []Component{{Token: Token{Kind: LParen}, Args: q}}
		}
		return r.on.MediumMatches(p.list(q)), true
	case atSupports:
		args := trim(c.Args)
		if len(args) == 1 && args[0].Kind == Function {
			return undeclared().supportedIn(args[0]), true
		}
		return undeclared().supportedIn(Component{Token: Token{Kind: LParen}, Args: c.Args}), true
	}
	return false, false
}

// feature reports whether cs is a media feature without its
// parentheses, as media() takes one: a name and a colon or a comparison.
func feature(cs []Component) bool {
	return len(cs) > 1 && (cs[1].Kind == Colon || cs[1].Kind == Delim && strings.ContainsAny(cs[1].Text, "<>=")) ||
		len(cs) > 2 && cs[0].Kind != Ident
}

// styleCondition answers what style() holds on the element: one query, or several in
// parentheses joined by and, or or not. What is neither is false, not an error.
func (r reader) styleCondition(args []Component) (bool, bool) {
	parts := items(args)
	if len(parts) == 0 || parts[0].Kind != LParen && !isWord(parts[0], "not") {
		return r.styleQuery(args)
	}

	holds, read := joinedTests(parts, func(c Component) (bool, bool) {
		if c.Kind != LParen {
			return false, false
		}

		return r.styleCondition(c.Args)
	})

	return holds && read, true
}

// styleQuery answers style(--name: value) on the element: whether its
// custom property computes to what value does; style(--name) whether it
// has a value other than its initial one.
func (r reader) styleQuery(args []Component) (bool, bool) {
	args = trim(args)
	if q, ok := parseRangeQuery(args); ok {
		return q.holds(r.rangeSide), true
	}
	if len(args) == 0 || args[0].Kind != Ident || !strings.HasPrefix(args[0].Text, "--") {
		// a query that isn't one of a custom property is false, not an error
		return false, true
	}
	name := args[0].Text
	own, has := r.named(name)
	r.noteTaint(own)
	rest := trim(args[1:])
	if len(rest) == 0 {
		registered := registryIn(r.on.Registered()).get(name)
		if registered != nil && r.frameOf(name) < 0 {
			return has && join(own) != registered.initial, true
		}
		return has, true
	}
	if rest[0].Kind != Colon {
		return false, true
	}
	want, ok := r.substitute(trim(rest[1:]))
	if !ok {
		return false, true
	}
	if keyword := wideKeyword(want); keyword != "" {
		return r.isKeyword(name, keyword, own, has), true
	}
	r.noteTaint(want)
	if kind, typed := r.typeOfCustom(name); typed {
		text, fits := r.typed(kind, want)
		return fits && has && text == join(own), true
	}
	return has && normalTokens(own) == normalTokens(want), true
}

// isKeyword reports whether own, the value of the custom property name where the
// reader stands, none unless has, is the one keyword stands for there. The
// keywords that roll the cascade back stand for none in a query.
func (r reader) isKeyword(name, keyword string, own []Component, has bool) bool {
	var want []Component
	var wanted bool
	at := r.frameOf(name)
	inCall := at >= 0 && at == len(r.frames)-1
	registered := registryIn(r.on.Registered()).get(name)
	isReset := len(r.frames) == 0 && registered != nil && !registered.inherits
	switch {
	case keyword == kwInitial, keyword == kwUnset && isReset:
		want, wanted = r.initialOf(name, inCall)
	case keyword == kwInherit, keyword == kwUnset && len(r.frames) == 0:
		want, wanted = r.inheritedOf(name)
	case keyword == kwUnset:
		// in a function, no value
	default:
		return false
	}
	r.noteTaint(want)

	return has == wanted && normalTokens(own) == normalTokens(want)
}

// initialOf is the initial value of the custom property name where the reader
// stands: a parameter's own in its call, a registration's on the element.
func (r reader) initialOf(name string, inCall bool) ([]Component, bool) {
	if inCall {
		value := r.parameter(len(r.frames)-1, name)
		return value, value != nil
	}
	registered := registryIn(r.on.Registered()).get(name)
	if registered == nil || registered.unset || len(r.frames) > 0 {
		return nil, false
	}

	return parsedVar(registered.initial), true
}

// inheritedOf is the custom property name as the reader's place inherits it:
// the caller's in a custom function, the parent's on an element.
func (r reader) inheritedOf(name string) ([]Component, bool) {
	if len(r.frames) > 0 {
		return r.fromCaller(len(r.frames)-1, name)
	}
	custom, has := r.on.ParentCustom(name)
	if !has {
		return nil, false
	}

	return settledTokens(custom), true
}

// typeOfCustom is the type the custom property name has where the reader stands,
// that of a parameter or of its registration; false where it takes any value.
func (r reader) typeOfCustom(name string) (syntax, bool) {
	if at := r.frameOf(name); at >= 0 {
		for _, prm := range r.frames[at].fn.params {
			if prm.name == name {
				return prm.syntax, !prm.syntax.universal
			}
		}

		return syntax{}, false
	}
	registered := registryIn(r.on.Registered()).get(name)
	if registered == nil {
		return syntax{}, false
	}

	return registered.syntax, true
}

// normalTokens writes v with its whitespace runs as one space.
func normalTokens(v []Component) string {
	return strings.Join(strings.Fields(join(trim(v))), " ")
}

// attrValue is what attr() c stands for on the element: its attribute
// as a string, or parsed as the type or unit it names, else its
// fallback; false when it has neither.
func (r reader) attrValue(c Component) ([]Component, bool) {
	args := trim(c.Args)
	if len(args) == 0 || args[0].Kind != Ident {
		return nil, false
	}
	name := args[0].Text
	rest := trim(args[1:])
	var kind Component
	if len(rest) > 0 && rest[0].Kind != Comma {
		kind, rest = rest[0], trim(rest[1:])
	}
	var fallback []Component
	hasFallback := false
	if len(rest) > 0 {
		if rest[0].Kind != Comma {
			return nil, false
		}
		fallback, hasFallback = trim(rest[1:]), true
	}
	if v, ok := r.attrTyped(name, kind); ok {
		if kind.Kind != EOF && r.randomProp != "" {
			v = keyRandomsAt(v, "early-"+r.randomProp, &r.earlyAt)
		}
		return tainted(v), true
	}
	if hasFallback {
		v, ok := r.substitute(fallback)
		return tainted(v), ok
	}
	if kind.Kind == EOF || isWord(kind, "raw-string") {
		return tainted([]Component{{Token: Token{Kind: String}}}), true
	}
	return nil, false
}

// attributeTokens is v, the value of the attribute name, with its functions
// replaced where the reader stands; false where one is invalid, and for an
// attribute in a cycle with itself, other attributes or custom properties.
func (r reader) attributeTokens(name string, v []Component) ([]Component, bool) {
	entry := attributeEntry(name)
	if slices.Contains(r.stack, entry) {
		r.cycle(entry)
		return nil, false
	}

	r.stack = append(r.stack, entry)
	r.within = append(r.within, name)
	value, ok := r.substitute(v)
	r.within = r.within[:len(r.within)-1]
	r.stack = r.stack[:len(r.stack)-1]

	inCycle := r.cyclic[entry]
	if len(r.frames) > 0 {
		// another call has other locals for it to read
		delete(r.cyclic, entry)
	}

	return trim(value), ok && !inCycle
}

// attributeEntry is the attribute name on the stack of what is being resolved.
func attributeEntry(name string) string { return "attr(" + name + ")" }

// outsideAttributes is v with its functions replaced, v being written elsewhere
// than in the attributes being read: a plain attr() of one of them is no cycle.
func (r reader) outsideAttributes(v []Component) ([]Component, bool) {
	within := r.within
	r.within = nil
	replaced, ok := r.substitute(v)
	r.within = within

	return replaced, ok
}

// attrTyped is the element's attribute name as kind reads it: a string
// without one, else parsed as type(<syntax>), a number in a unit, a
// percentage with %, or a plain number with `number`.
func (r reader) attrTyped(name string, kind Component) ([]Component, bool) {
	if slices.Contains(r.within, name) {
		r.cycle(attributeEntry(name))
		return nil, false
	}
	text, ok := r.on.Attribute(name)
	if !ok {
		return nil, false
	}
	if kind.Kind == EOF || isWord(kind, "raw-string") {
		return []Component{{Token: Token{Kind: String, Text: text}}}, true
	}
	v := trim(componentsOf(text))
	if kind.Kind == Function && strings.EqualFold(kind.Text, "type") {
		syn, err := parseSyntax(join(kind.Args))
		if err != nil {
			return nil, false
		}
		if v, ok = r.attributeTokens(name, v); !ok {
			return nil, false
		}
		// a random() is taken, of the type, keyed by attrValue
		if len(v) == 0 || hasVar(v) && !onlyRandom(v) || checkRandoms(v) != nil {
			return nil, false
		}
		if _, typed := r.typed(syn, randomPlaceholders(v)); !typed {
			return nil, false
		}
		return v, true
	}
	var unit string
	switch {
	case kind.Kind == Ident:
		unit = kind.Text
	case kind.Kind == Delim && kind.Text == "%":
		unit = "%"
	default:
		return nil, false
	}
	if len(v) != 1 || v[0].Kind != Number {
		return nil, false
	}
	n := v[0]
	switch unit {
	case "%":
		n.Kind = Percentage
		return []Component{n}, true
	case kwNumber:
		return []Component{n}, true
	}
	if _, err := dimOf(Component{Token: Token{Kind: Dimension, Num: 1, Unit: unit}}); err != nil {
		return nil, false
	}
	n.Kind, n.Unit = Dimension, unit
	return []Component{n}, true
}

// elementMath replaces in v the math functions that read the element:
// sibling-index() and sibling-count() by numbers, random() by one keyed
// to the element, the property and its place in the value.
func (r reader) elementMath(v []Component, prop string) []Component {
	if !readsElement(v) {
		return v
	}
	out := make([]Component, len(v))
	copy(out, v)
	at := 0
	r.rewriteMath(out, prop, &at)
	if _, known := properties.Known[prop]; known && hasRandom(v) && validate(prop, items(out)) != nil {
		// a grammar of integers takes a number worked out in calc()
		copy(out, v)
		at = 0
		r.wrapNumbers = true
		r.rewriteMath(out, prop, &at)
		r.wrapNumbers = false
	}
	if colored[prop] || prop == computed.PropFontPalette {
		// a colour's percentages are worked out
		return percentLiterals(out, true)
	}
	return out
}

func readsElement(v []Component) bool {
	for _, c := range v {
		if c.Kind == Function && (isFn(c, fnSiblingIndex) || isFn(c, fnSiblingCount) || isFn(c, fnRandom)) {
			return true
		}
		if readsElement(c.Args) {
			return true
		}
	}
	return false
}

func isFn(c Component, name string) bool { return strings.EqualFold(c.Text, name) }

func (r reader) rewriteMath(v []Component, prop string, at *int) {
	for i := range v {
		c := &v[i]
		if c.Kind != Function {
			c.Args = r.rewritten(c.Args, prop, at)
			continue
		}
		switch {
		case isFn(*c, fnSiblingIndex) && len(trim(c.Args)) == 0:
			at, _ := r.on.SiblingPlace()
			*c = Component{Token: Token{Kind: Number, Num: float64(at), Int: true}}
			continue
		case isFn(*c, fnSiblingCount) && len(trim(c.Args)) == 0:
			_, n := r.on.SiblingPlace()
			*c = Component{Token: Token{Kind: Number, Num: float64(n), Int: true}}
			continue
		case isFn(*c, fnRandom):
			*at++
			c.Args = r.randomKey(c.Args, prop, *at)
		}
		counted := countsAsMath(*c, c.Args)
		c.Args = r.rewritten(counted, prop, at)
		if isFn(*c, fnRandom) {
			if v, ok := r.randomLiteral(*c, r.wrapNumbers); ok {
				*c = v
			}
		}
	}
}

// rewritten is a copy of args, a function's or a parenthesis's, their maths replaced
// (rewriteMath).
func (r reader) rewritten(args []Component, prop string, at *int) []Component {
	if len(args) == 0 {
		return args
	}

	out := slices.Clone(args)
	r.rewriteMath(out, prop, at)

	return out
}

// randomKey gives random()'s arguments a fixed number in place of its
// sharing key: from its <dashed-ident> and its ua- identifier, and the
// element where element-scoped; one with no key (from a var() or a
// custom property) is keyed to the element, the property and the
// function's place in the value, so the one random() keeps its value on
// the element.
func (r reader) randomKey(args []Component, prop string, at int) []Component {
	key, element, fixed, parts := sharingKey(args, prop, at)
	if fixed {
		return args
	}
	if element {
		key = values.ElementKey(key, r.on.Path()) + r.invocation
	}
	base := values.RandomBase(key)

	return withKey(fixedKey(base), parts)
}

// sharingKey is the key random()'s arguments share their number by, from
// its <dashed-ident> and its ua- identifier, with the element where
// element-scoped; one with no key (from a var() or a custom property) is
// keyed to the element, the property and the function's place in the
// value, so the one random() keeps its value on the element. The results
// are the key, whether the element is part of it, whether the key is
// written fixed already, and the arguments after the key.
func sharingKey(args []Component, prop string, at int) (string, bool, bool, [][]Component) {
	s, keyed, parts := randomParts(Component{Args: args})
	if s.fixed != nil {
		return "", false, true, parts
	}
	key := s.name + "|"
	switch {
	case !keyed || s.name == "" && !s.element && s.scope == "":
		key, s.element = prop+"#"+strconv.Itoa(at), true
	case s.scope == kwPropertyScoped:
		key += uaPrefix + prop
	case s.scope == kwPropertyIndexScoped:
		key += uaPrefix + prop + "-" + strconv.Itoa(at)
	default:
		key += s.scope
	}

	return key, s.element, false, parts
}

// fixedKey is random()'s first argument fixed to base.
func fixedKey(base float64) []Component {
	return []Component{word(kwFixed), wsComp(), {Token: Token{Kind: Number, Num: base, Text: specifiedNumber(base)}}}
}

// withKey is random()'s arguments: key, then each of parts after a comma.
func withKey(key []Component, parts [][]Component) []Component {
	out := key
	for _, p := range parts {
		out = append(out, Component{Token: Token{Kind: Comma, Text: ","}})
		out = append(out, p...)
	}

	return out
}
