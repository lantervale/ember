package css

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	shortSynthesis     = "font-synthesis"
	propSynthWeight    = "font-synthesis-weight"
	propSynthStyle     = "font-synthesis-style"
	propSynthSmallCaps = "font-synthesis-small-caps"
	propSynthPosition  = "font-synthesis-position"
	kwObliqueOnly      = "oblique-only"
	kwSmallCaps        = "small-caps"
	kwPosition         = "position"
)

// synthesisLonghands are font-synthesis's longhands, each with the word
// the shorthand gives it auto by, in the shorthand's order.
//
//nolint:gochecknoglobals // a lookup table
var synthesisLonghands = []struct{ name, word string }{
	{propSynthWeight, "weight"},
	{propSynthStyle, fnStyle},
	{propSynthSmallCaps, kwSmallCaps},
	{propSynthPosition, kwPosition},
}

// synthesisWords are each longhand's words and the bits of
// style.FontSynthesis they set; auto sets none.
//
//nolint:gochecknoglobals // a lookup table
var synthesisWords = map[string]map[string]computed.FontSynthesis{
	propSynthWeight:    {kwAuto: 0, kwNone: computed.NoSyntheticBold},
	propSynthStyle:     {kwAuto: 0, kwNone: computed.NoSyntheticItalic, kwObliqueOnly: computed.ObliqueOnly},
	propSynthSmallCaps: {kwAuto: 0, kwNone: computed.NoSyntheticSmallCaps},
	propSynthPosition:  {kwAuto: 0, kwNone: computed.NoSyntheticPosition},
}

var (
	_ = writes(propSynthWeight, synthesisText(propSynthWeight), always)
	_ = writes(propSynthStyle, synthesisText(propSynthStyle), always)
	_ = writes(propSynthSmallCaps, synthesisText(propSynthSmallCaps), always)
	_ = writes(propSynthPosition, synthesisText(propSynthPosition), always)
	_ = writesShorthand(shortSynthesis, fontSynthesisText)
)

// synthesisBits are the bits of style.FontSynthesis the longhand name
// sets.
func synthesisBits(name string) computed.FontSynthesis {
	var bits computed.FontSynthesis
	for _, b := range synthesisWords[name] {
		bits |= b
	}
	return bits
}

// synthesisProp is the longhand name, which sets its own bits of the
// font's Synthesis and leaves the others.
func synthesisProp(name string) prop {
	bits := synthesisBits(name)
	return prop{
		set: func(x *ctx, v []Component) {
			s := &x.c.Font.Synthesis
			*s = *s&^bits | synthesisWords[name][strings.ToLower(v[0].Text)]
		},
		inherit: func(dst, src *computed.Computed) {
			d := &dst.Font.Synthesis
			*d = *d&^bits | src.Font.Synthesis&bits
		},
		anim: anim{kind: discrete},
	}
}

// synthesisText writes the longhand name from the style: its one word.
func synthesisText(name string) func(s *computed.Computed) string {
	bits := synthesisBits(name)
	return func(s *computed.Computed) string {
		value := s.Font.Synthesis & bits
		for word, b := range synthesisWords[name] {
			if b == value {
				return word
			}
		}
		return ""
	}
}

// fontSynthesisText writes font-synthesis from its longhands: the words
// of those not none (oblique-only for its own), none for none of them.
func fontSynthesisText(v []string) string {
	var words []string
	for i, l := range synthesisLonghands {
		switch v[i] {
		case kwAuto:
			words = append(words, l.word)
		case kwObliqueOnly:
			words = append(words, kwObliqueOnly)
		case kwNone:
		default:
			return ""
		}
	}
	if len(words) == 0 {
		return kwNone
	}
	return strings.Join(words, " ")
}

// checkSynthesisLonghand checks the longhand name's one word.
func checkSynthesisLonghand(name string) func(v []Component) error {
	return func(v []Component) error {
		if len(v) == 1 && v[0].Kind == Ident {
			if _, ok := synthesisWords[name][strings.ToLower(v[0].Text)]; ok {
				return nil
			}
		}
		if name == propSynthStyle {
			return fmt.Errorf("%s: expected auto, none or oblique-only", name)
		}
		return fmt.Errorf("%s: expected auto or none", name)
	}
}

// expandFontSynthesis is none, or the faces that may be made up, each
// once in any order, oblique-only standing for style; each longhand
// left out is none.
func expandFontSynthesis(v []Component, out map[string][]Component) error {
	errSynthesis := fmt.Errorf("font-synthesis: expected none, or weight, style or oblique-only, small-caps " +
		"and position, each once")
	for _, l := range synthesisLonghands {
		out[l.name] = []Component{word(kwNone)}
	}
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	var seen []string
	for _, c := range v {
		w := strings.ToLower(c.Text)
		value := kwAuto
		if w == kwObliqueOnly {
			w, value = fnStyle, kwObliqueOnly
		}
		i := slices.IndexFunc(synthesisLonghands, func(l struct{ name, word string }) bool { return l.word == w })
		if c.Kind != Ident || i < 0 || slices.Contains(seen, w) {
			return errSynthesis
		}
		seen = append(seen, w)
		out[synthesisLonghands[i].name] = []Component{word(value)}
	}
	if len(seen) == 0 {
		return errSynthesis
	}
	return nil
}
