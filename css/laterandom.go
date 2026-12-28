package css

import (
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// drawnRandoms is substituted, what the value v of the property name stands for on
// el, with each random() given its number: keyed first, where a function of v
// brought it in, as one is at parse, to written, the name in the declaration.
func drawnRandoms(el rules.Element, name, written string, v, substituted []Component) []Component {
	if !onlyRandom(v) {
		substituted = keyRandoms(substituted, written)
	}

	return keyedRandoms(name, substituted, drawsFor(el))
}

// keyedRandoms is v with each random()'s sharing key fixed as the token
// path fixes it (randomKey), for a late value read on the tokens: a key
// that needs no element is its number, fixed n, and one the element is
// part of (element-scoped, or none, which is the element's, the
// property's and the place's) is the number draw gives it, or is kept as
// key "…" without draw, which the maths keep (parseKeyedRandom) and the
// element answers where the value is resolved (RandomNumber). A random()
// keyed to its place counts the functions as rewriteMath does, at any
// depth, in order.
func keyedRandoms(prop string, v []Component, draw func(key string) float64) []Component {
	if !hasRandom(v) {
		return v
	}
	at := 0
	out := make([]Component, len(v))
	copy(out, v)
	keyRandomsIn(out, prop, &at, draw)

	return out
}

// keyRandomsIn is keyedRandoms over v in place, at counting the random()
// functions met.
func keyRandomsIn(v []Component, prop string, at *int, draw func(key string) float64) {
	for i := range v {
		c := &v[i]
		if c.Kind != Function {
			continue
		}
		if isFn(*c, fnRandom) {
			*at++
			c.Args = keyedArgs(c.Args, prop, *at, draw)
		}
		if len(c.Args) > 0 {
			args := make([]Component, len(c.Args))
			copy(args, c.Args)
			c.Args = args
			keyRandomsIn(c.Args, prop, at, draw)
		}
	}
}

// keyedArgs is random()'s arguments with the sharing key made the fixed
// number it stands for, or without draw the key the element answers.
func keyedArgs(args []Component, prop string, at int, draw func(key string) float64) []Component {
	key, element, fixed, parts := sharingKey(args, prop, at)
	if fixed {
		return args
	}
	if !element {
		return withKey(fixedKey(values.RandomBase(key)), parts)
	}
	if draw != nil {
		return withKey(fixedKey(draw(key)), parts)
	}
	named := []Component{word(kwKey), wsComp(), {Token: Token{Kind: String, Text: key}}}

	return withKey(named, parts)
}

// drawsFor gives the number of a sharing key the element is part of, nil where el
// draws none. It is the element's own: a value holding it is shared with no other.
func drawsFor(el rules.Element) func(key string) float64 {
	source, draws := el.(values.RandomSource)
	if !draws {
		return nil
	}

	return source.RandomNumber
}

// literalRandoms is v with each random() of a fixed number, at any depth, as the
// number or the dimension it works out to; one that waits for a percentage or a
// unit is left.
func literalRandoms(v []Component) []Component {
	out := make([]Component, len(v))
	for i, c := range v {
		if hasRandom(c.Args) {
			c.Args = literalRandoms(c.Args)
		}
		if isFn(c, fnRandom) {
			bounds := splitOn(c.Args, func(c Component) bool { return c.Kind == Comma })
			literal, constant := literalRandom(bounds, false)
			if constant {
				c = literal
			}
		}
		out[i] = c
	}

	return out
}
