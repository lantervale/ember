package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// variantGroups are, for each font-variant longhand kept as written, its
// keywords by group: a value takes at most one of each group, written
// back in this order.
//
//nolint:gochecknoglobals // a grammar table
var variantGroups = map[string][][]string{
	computed.PropLigatures: {{"common-ligatures", "no-common-ligatures"},
		{"discretionary-ligatures", "no-discretionary-ligatures"}, {"historical-ligatures", "no-historical-ligatures"},
		{"contextual", "no-contextual"}},
	computed.PropNumeric: {{"lining-nums", "oldstyle-nums"}, {"proportional-nums", "tabular-nums"},
		{"diagonal-fractions", "stacked-fractions"}, {"ordinal"}, {"slashed-zero"}},
	computed.PropEastAsian: {{"jis78", "jis83", "jis90", "jis04", "simplified", "traditional"},
		{"full-width", "proportional-width"}, {"ruby"}},
	computed.PropAlternates: {{"historical-forms"}},
	computed.PropPosition:   {{kwSub, kwSuper}},
}

// capsWords are font-variant-caps' keywords.
//
//nolint:gochecknoglobals // a grammar table
var capsWords = map[string]computed.FontCaps{kwNormal: computed.NormalCaps, kwSmallCaps: computed.SmallCaps,
	"all-small-caps": computed.AllSmallCaps, "petite-caps": computed.PetiteCaps, "all-petite-caps": computed.AllPetiteCaps,
	"unicase": computed.Unicase, "titling-caps": computed.TitlingCaps}

// variantGroup is the group of the longhand name word belongs to, -1 for
// none.
func variantGroup(name, word string) int {
	for g, ws := range variantGroups[name] {
		for _, w := range ws {
			if strings.EqualFold(w, word) {
				return g
			}
		}
	}
	return -1
}

// checkVariant is the check of a font-variant longhand kept as written:
// normal, none for the ligatures, or keywords of distinct groups.
func checkVariant(name string) check {
	return func(v []Component) error {
		if len(v) == 1 && (isWord(v[0], kwNormal) || name == computed.PropLigatures && isWord(v[0], kwNone)) {
			return nil
		}
		var seen []int
		for _, c := range v {
			g := -1
			if c.Kind == Ident {
				g = variantGroup(name, c.Text)
			}
			if g < 0 {
				return fmt.Errorf("%s: %q is not a keyword it takes", name, c.String())
			}
			for _, s := range seen {
				if s == g {
					return fmt.Errorf("%s: %q repeats a choice", name, c.String())
				}
			}
			seen = append(seen, g)
		}
		return nil
	}
}

// variantText is a longhand's value as Chrome writes it back: its
// keywords in their groups' order, "" for normal.
func variantText(name string, v []Component) string {
	if len(v) == 1 && isWord(v[0], kwNormal) {
		return ""
	}
	if len(v) == 1 && isWord(v[0], kwNone) {
		return kwNone
	}
	words := make([]string, len(variantGroups[name]))
	for _, c := range v {
		if g := variantGroup(name, c.Text); g >= 0 {
			words[g] = strings.ToLower(c.Text)
		}
	}
	var out []string
	for _, w := range words {
		if w != "" {
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

// expandVariant splits font-variant: normal, none (no ligatures), or
// each keyword given to the longhand that takes it.
func expandVariant(v []Component, out map[string][]Component) error {
	if len(v) == 1 && isWord(v[0], kwNormal, kwNone) {
		for _, l := range computed.VariantLonghands {
			out[l] = []Component{word(kwNormal)}
		}
		if isWord(v[0], kwNone) {
			out[computed.PropLigatures] = v
		}
		return nil
	}
	for _, c := range v {
		into := ""
		switch {
		case c.Kind != Ident:
		case capsWords[strings.ToLower(c.Text)] != computed.NormalCaps:
			if out[computed.PropCaps] != nil {
				return fmt.Errorf("font-variant: %q is a second capitals keyword", c.String())
			}
			into = computed.PropCaps
		default:
			for _, l := range computed.VariantLonghands {
				if variantGroup(l, c.Text) >= 0 {
					into = l
				}
			}
		}
		if into == "" {
			return fmt.Errorf("font-variant: %q is not a keyword it takes", c.String())
		}
		out[into] = append(out[into], c)
	}
	for _, l := range computed.VariantLonghands {
		if out[l] == nil {
			out[l] = []Component{word(kwNormal)}
		} else if err := checks[l](out[l]); err != nil {
			return err
		}
	}
	return nil
}

// variantLanguage is the language of name, a longhand of font-variant, kept as
// its text, "" for normal.
func variantLanguage(name string) language[string] {
	read := func(v []Component) string { return variantText(name, v) }
	write := func(text string) string {
		if text == "" {
			return kwNormal
		}

		return text
	}

	return plainly(read).writtenAs(write)
}
