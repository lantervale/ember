package css

import (
	"hash/fnv"
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui/internal/dom"
)

// substitutes reports whether c is a function the cascade replaces on
// each element: var(), env(), attr(), if() and a custom function; or one
// of the math functions that read the element, sibling-index(),
// sibling-count() and random().
func substitutes(c Component) bool {
	if c.Kind != Function {
		return false
	}
	if strings.HasPrefix(c.Text, "--") {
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
	if len(cs) == 0 {
		return false, false
	}
	if isWord(cs[0], "not") {
		if len(cs) != 2 {
			return false, false
		}
		v, ok := r.test(cs[1])
		return !v, ok
	}
	result, ok := r.test(cs[0])
	joined := ""
	for i := 1; ok && i < len(cs); i += 2 {
		if i+1 >= len(cs) || !isWord(cs[i], "and", "or") || joined != "" && !isWord(cs[i], joined) {
			return false, false
		}
		joined = strings.ToLower(cs[i].Text)
		var next bool
		next, ok = r.test(cs[i+1])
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
		return r.styleQuery(c.Args)
	case "media":
		p := mediaParser{warn: func(Pos, string, ...any) {}}
		q := c.Args
		if feature(items(q)) {
			q = []Component{{Token: Token{Kind: LParen}, Args: q}}
		}
		return r.on.mediumMatches(p.list(q)), true
	case atSupports:
		args := trim(c.Args)
		if len(args) == 1 && args[0].Kind == Function {
			return supportedIn(args[0]), true
		}
		return supportedIn(Component{Token: Token{Kind: LParen}, Args: c.Args}), true
	}
	return false, false
}

// feature reports whether cs is a media feature without its
// parentheses, as media() takes one: a name and a colon or a comparison.
func feature(cs []Component) bool {
	return len(cs) > 1 && (cs[1].Kind == Colon || cs[1].Kind == Delim && strings.ContainsAny(cs[1].Text, "<>=")) ||
		len(cs) > 2 && cs[0].Kind != Ident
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
	own, has := r.on.lookup(name)
	r.noteTaint(own)
	registered := r.on.registration(name)
	rest := trim(args[1:])
	if len(rest) == 0 {
		if registered != nil {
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
	r.noteTaint(want)
	if registered != nil {
		w, typed := r.on.typed(registered.syntax, want)
		return typed && has && w == join(own), true
	}
	return has && normalTokens(own) == normalTokens(want), true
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

// attrTyped is the element's attribute name as kind reads it: a string
// without one, else parsed as type(<syntax>), a number in a unit, a
// percentage with %, or a plain number with `number`.
func (r reader) attrTyped(name string, kind Component) ([]Component, bool) {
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
		// a random() is taken, of the type, keyed by attrValue
		if err != nil || len(v) == 0 || hasVar(v) && !onlyRandom(v) || checkRandoms(v) != nil {
			return nil, false
		}
		if _, typed := r.on.typed(syn, randomPlaceholders(v)); !typed {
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
	if _, known := properties[prop]; known && hasRandom(v) && validate(prop, items(out)) != nil {
		// a grammar of integers takes a number worked out in calc()
		copy(out, v)
		at = 0
		r.wrapNumbers = true
		r.rewriteMath(out, prop, &at)
		r.wrapNumbers = false
	}
	if colored[prop] || prop == propFontPalette {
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
		if len(c.Args) > 0 {
			args := make([]Component, len(c.Args))
			copy(args, c.Args)
			c.Args = args
			r.rewriteMath(c.Args, prop, at)
		}
		if isFn(*c, fnRandom) {
			if v, ok := r.randomLiteral(*c, r.wrapNumbers); ok {
				*c = v
			}
		}
	}
}

// siblings are the element's place among its parent's elements, from 1,
// and how many they are; a pseudo-element's are its element's.
func siblings(n *dom.Node) (int, int) {
	for n != nil && n.Pseudo() != dom.NoPseudo {
		n = n.Parent()
	}
	if n == nil || n.Parent() == nil {
		return 1, 1
	}
	index, count := 0, 0
	for _, k := range n.Parent().Children() {
		if k.IsText() || k.Pseudo() != dom.NoPseudo {
			continue
		}
		count++
		if k == n {
			index = count
		}
	}
	return index, count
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
		key = r.elementKey(key)
	}
	base := randomBase(key)

	return withKey(fixedKey(base), parts)
}

// elementKey is key made the element's own: the element's path and the
// invocation of the custom function being called, if any, added to it.
func (r reader) elementKey(key string) string {
	return key + "@" + r.on.path() + r.invocation
}

// RandomNumber is values.RandomSource's: the number in [0, 1) of a
// random() term's sharing key on the element, the key made the element's
// own first, as an element-scoped key is.
func (x *ctx) RandomNumber(key string) float64 {
	return randomBase(x.reader().elementKey(key))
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

// randomBase is the number in [0, 1) the key stands for: its FNV hash,
// mixed (SplitMix64's finalizer) so that keys a character apart, as
// ua-scale-1 and ua-scale-2, are far apart.
func randomBase(key string) float64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(key))
	z := h.Sum64()
	z ^= z >> 30
	z *= 0xbf58476d1ce4e5b9
	z ^= z >> 27
	z *= 0x94d049bb133111eb
	z ^= z >> 31
	return float64(z>>11) / (1 << 53)
}

// nodeKey names n for random()'s keys: its path from the root.
func nodeKey(n *dom.Node) string {
	var b strings.Builder
	for ; n != nil; n = n.Parent() {
		i, _ := siblings(n)
		b.WriteString(strconv.Itoa(i))
		b.WriteByte('.')
	}
	return b.String()
}
