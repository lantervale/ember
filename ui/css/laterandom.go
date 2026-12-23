package css

// keyedRandoms is v with each random()'s sharing key fixed as the token
// path fixes it (randomKey), for a late value read on the tokens: a key
// that needs no element is its number, fixed n, and one the element is
// part of (element-scoped, or none, which is the element's, the
// property's and the place's) is kept as key "…", which the maths keep
// (parseKeyedRandom) and the element answers where the value is resolved
// (RandomNumber). A random() keyed to its place counts the functions as
// rewriteMath does, at any depth, in order.
func keyedRandoms(prop string, v []Component) []Component {
	if !hasRandom(v) {
		return v
	}
	at := 0
	out := make([]Component, len(v))
	copy(out, v)
	keyRandomsIn(out, prop, &at)

	return out
}

// keyRandomsIn is keyedRandoms over v in place, at counting the random()
// functions met.
func keyRandomsIn(v []Component, prop string, at *int) {
	for i := range v {
		c := &v[i]
		if c.Kind != Function {
			continue
		}
		if isFn(*c, fnRandom) {
			*at++
			c.Args = keyedArgs(c.Args, prop, *at)
		}
		if len(c.Args) > 0 {
			args := make([]Component, len(c.Args))
			copy(args, c.Args)
			c.Args = args
			keyRandomsIn(c.Args, prop, at)
		}
	}
}

// keyedArgs is random()'s arguments with the sharing key made the fixed
// number it stands for, or the key the element answers.
func keyedArgs(args []Component, prop string, at int) []Component {
	key, element, fixed, parts := sharingKey(args, prop, at)
	if fixed {
		return args
	}
	if !element {
		return withKey(fixedKey(randomBase(key)), parts)
	}
	named := []Component{word(kwKey), wsComp(), {Token: Token{Kind: String, Text: key}}}

	return withKey(named, parts)
}
