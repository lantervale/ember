package css

import (
	"strings"

	"github.com/lantervale/ember/internal/values"
)

// specifiedRelative writes c, a relative colour (a colour function's
// from), as Chrome serializes it specified: the function's modern name
// (rgb for rgba, hsl for hsla), its origin colour as specified, color()'s
// space, then its channels and alpha as written, numbers as numbers, the
// channels' names in lower case and their math simplified. False where c
// is no valid relative colour.
func specifiedRelative(name string, c Component) (string, bool) {
	if c.Kind != Function || !hasWord(c.Args, "from") {
		return "", false
	}
	fn := strings.ToLower(c.Text)
	sp, ok := values.FunctionSpaces[fn]
	if !ok && fn != fnColor {
		return "", false
	}
	if _, err := (colourParser{}).read(c); err != nil {
		return "", false
	}
	toks := items(c.Args)
	if len(toks) < 2 || !isWord(toks[0], "from") {
		return "", false
	}
	parts := []string{"from", specifiedComponent(name, toks[1])}
	toks = toks[2:]
	if fn == fnColor {
		sp = values.PredefinedSpaces[strings.ToLower(toks[0].Text)]
		parts = append(parts, values.SpaceNames[sp])
		toks = toks[1:]
	} else if spaceFunctions[sp] != "" {
		fn = spaceFunctions[sp]
	}
	if sp == values.SRGB && fn != fnColor {
		fn = fnRGB
	}
	scope := mathScope{channels: map[string]bool{kwAlpha: true}}
	for _, n := range values.Spaces[sp].Names {
		scope.channels[n] = true
	}
	for _, t := range toks {
		if isSlash(t) {
			parts = append(parts, "/")
			continue
		}
		text, written := relativeChannel(name, t, scope)
		if !written {
			return "", false
		}
		parts = append(parts, text)
	}
	return fn + "(" + strings.Join(parts, " ") + ")", true
}

// relativeChannel writes one channel of a relative colour: a channel's
// name or none in lower case, a math function simplified with the
// channels' names in it, any other as specified.
func relativeChannel(name string, t Component, scope mathScope) (string, bool) {
	if t.Kind == Ident {
		return strings.ToLower(t.Text), true
	}
	if t.Kind == Function {
		return scope.specified(t)
	}
	return specifiedComponent(name, t), true
}
