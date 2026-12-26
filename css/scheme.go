package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// systemColor is the system colour c names in the dark scheme or the
// light one, false when c names none.
func systemColor(c Component, dark bool) (Color, bool) {
	named, known := systemColourOf(c)
	if !known {
		return Color{}, false
	}
	if dark {
		return named.Dark, true
	}

	return named.Light, true
}

// systemColourOf is the system colour c names, false when c names none.
func systemColourOf(c Component) (values.System, bool) {
	if c.Kind != Ident {
		return values.System{}, false
	}

	return values.SystemColour(strings.ToLower(c.Text))
}

// lightDark splits light-dark()'s arguments into its two colours.
func lightDark(args []Component) (Component, Component, bool) {
	var parts [3]Component
	n := 0
	for _, a := range args {
		if a.Kind == Whitespace {
			continue
		}
		if n == len(parts) {
			return Component{}, Component{}, false
		}
		parts[n] = a
		n++
	}
	if n != 3 || parts[1].Kind != Comma || parts[0].Kind == Comma || parts[2].Kind == Comma {
		return Component{}, Component{}, false
	}
	return parts[0], parts[2], true
}

// inScheme is v, a value of a property that takes colours, with its
// system colours and light-dark() resolved in the dark scheme or the
// light one, as hex colours; v itself when it holds neither. Elsewhere a
// system colour's name is a word like any other (animation-name: mark).
func inScheme(v []Component, dark bool) []Component {
	var out []Component
	for i, c := range v {
		r, ok := schemeResolved(c, dark)
		if !ok {
			continue
		}
		if out == nil {
			out = make([]Component, len(v))
			copy(out, v)
		}
		out[i] = r
	}
	if out == nil {
		return v
	}
	return out
}

// schemeResolved is c resolved in a scheme, false when the scheme changes
// nothing of it.
func schemeResolved(c Component, dark bool) (Component, bool) {
	switch {
	case c.Kind == Function && strings.EqualFold(c.Text, "light-dark"):
		light, d, ok := lightDark(c.Args)
		if !ok {
			return c, false
		}
		pick := light
		if dark {
			pick = d
		}
		if r, deeper := schemeResolved(pick, dark); deeper {
			return r, true
		}
		return pick, true
	case c.Kind == Ident:
		col, ok := systemColor(c, dark)
		if !ok {
			return c, false
		}
		ch := eightBit
		text := fmt.Sprintf("%02x%02x%02x", ch(col.R), ch(col.G), ch(col.B))
		if col.A < 1 {
			text += fmt.Sprintf("%02x", ch(col.A))
		}
		return Component{Token: Token{Kind: Hash, Pos: c.Pos, Text: text}}, true
	case len(c.Args) > 0:
		args := inScheme(c.Args, dark)
		if len(args) > 0 && &args[0] == &c.Args[0] {
			return c, false
		}
		c.Args = args
		return c, true
	}
	return c, false
}

// colorScheme reads color-scheme: normal, or the schemes named, words
// of the page's own among them, with only before or after.
func colorScheme(v []Component) computed.ColorScheme {
	var s computed.ColorScheme
	for _, c := range v {
		switch strings.ToLower(c.Text) {
		case "light":
			s |= computed.SchemeLight
		case "dark":
			s |= computed.SchemeDark
		case "only":
			s |= computed.SchemeOnly
		}
	}
	return s
}

// checkColorScheme checks color-scheme: normal, or one name or more
// (light, dark or a word of the page's own) and only at most once,
// first or last.
func checkColorScheme(v []Component) error {
	if len(v) == 1 && isWord(v[0], "normal") {
		return nil
	}
	names, only := 0, 0
	for i, c := range v {
		switch {
		case c.Kind != Ident || isWord(c, "normal", kwNone, "inherit", "initial", "unset", "revert", "default"):
			return fmt.Errorf("color-scheme takes normal, or scheme names and only, not %q", c.String())
		case isWord(c, "only"):
			if only > 0 || i != 0 && i != len(v)-1 {
				return fmt.Errorf("only stands once, first or last")
			}
			only++
		default:
			names++
		}
	}
	if names == 0 {
		return fmt.Errorf("color-scheme names no scheme")
	}
	return nil
}
