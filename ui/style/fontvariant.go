package style

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// FontVariantCapsKind is what FontVariantCaps takes: which capitals a text is drawn
// in, by the font's own forms.
type FontVariantCapsKind = computed.FontCaps

// The capitals of a font.
const (
	FontVariantCapsNormal = computed.NormalCaps
	// FontVariantCapsSmallCaps draws the lowercase letters as small capitals.
	FontVariantCapsSmallCaps = computed.SmallCaps
	// FontVariantCapsAllSmallCaps draws every letter as a small capital.
	FontVariantCapsAllSmallCaps = computed.AllSmallCaps
	// FontVariantCapsPetiteCaps draws the lowercase letters as petite capitals,
	// smaller still.
	FontVariantCapsPetiteCaps = computed.PetiteCaps
	// FontVariantCapsAllPetiteCaps draws every letter as a petite capital.
	FontVariantCapsAllPetiteCaps = computed.AllPetiteCaps
	// FontVariantCapsUnicase draws the capitals as small capitals, the
	// lowercase as they are.
	FontVariantCapsUnicase = computed.Unicase
	// FontVariantCapsTitlingCaps draws the capitals made for a title.
	FontVariantCapsTitlingCaps = computed.TitlingCaps
)

// FontVariantCapsValue is what FontVariantCaps is given: a FontVariantCapsKind, a
// keyword of the cascade, or a late value.
type FontVariantCapsValue interface {
	FontVariantCapsKind | Keyword | *Late[FontVariantCapsKind]
}

// FontVariantCaps is which capitals an element's text is drawn in, which what it
// holds inherits. A font without the forms has them made from its capitals.
func FontVariantCaps[V FontVariantCapsValue](value V) Declaration {
	return declare[FontVariantCapsKind](computed.PropCaps, value)
}

// FontVariantLigaturesKind is a word of what FontVariantLigatures takes: which
// letters a text joins into one form.
type FontVariantLigaturesKind string

// The ligatures of a font. Normal and None stand alone; of the others, one of each
// pair at most.
const (
	// FontVariantLigaturesNormal leaves them to the font.
	FontVariantLigaturesNormal FontVariantLigaturesKind = "normal"
	// FontVariantLigaturesNone joins no letters, and draws no contextual forms.
	FontVariantLigaturesNone            FontVariantLigaturesKind = "none"
	FontVariantLigaturesCommon          FontVariantLigaturesKind = "common-ligatures"
	FontVariantLigaturesNoCommon        FontVariantLigaturesKind = "no-common-ligatures"
	FontVariantLigaturesDiscretionary   FontVariantLigaturesKind = "discretionary-ligatures"
	FontVariantLigaturesNoDiscretionary FontVariantLigaturesKind = "no-discretionary-ligatures"
	FontVariantLigaturesHistorical      FontVariantLigaturesKind = "historical-ligatures"
	FontVariantLigaturesNoHistorical    FontVariantLigaturesKind = "no-historical-ligatures"
	// FontVariantLigaturesContextual draws a letter by those beside it.
	FontVariantLigaturesContextual   FontVariantLigaturesKind = "contextual"
	FontVariantLigaturesNoContextual FontVariantLigaturesKind = "no-contextual"
)

// FontVariantLigaturesValue is what FontVariantLigatures is given: a word, several,
// a keyword of the cascade, or a late value.
type FontVariantLigaturesValue interface {
	FontVariantLigaturesKind | []FontVariantLigaturesKind | Keyword | *Late[[]FontVariantLigaturesKind]
}

// FontVariantLigatures is which letters of an element's text are joined into one
// form, which what it holds inherits.
func FontVariantLigatures[V FontVariantLigaturesValue](value V) Declaration {
	return declareWords[FontVariantLigaturesKind](computed.PropLigatures, value)
}

// FontVariantNumericKind is a word of what FontVariantNumeric takes: the forms of a
// text's figures.
type FontVariantNumericKind string

// The forms of figures. Normal stands alone; of the others, one of each pair at
// most.
const (
	// FontVariantNumericNormal leaves them to the font.
	FontVariantNumericNormal FontVariantNumericKind = "normal"
	// FontVariantNumericLining is figures of the capitals' height.
	FontVariantNumericLining FontVariantNumericKind = "lining-nums"
	// FontVariantNumericOldstyle is figures that rise and fall as lowercase does.
	FontVariantNumericOldstyle FontVariantNumericKind = "oldstyle-nums"
	// FontVariantNumericProportional is figures each as wide as its shape.
	FontVariantNumericProportional FontVariantNumericKind = "proportional-nums"
	// FontVariantNumericTabular is figures of one width, which line up in columns.
	FontVariantNumericTabular FontVariantNumericKind = "tabular-nums"
	// FontVariantNumericDiagonalFractions draws 1/2 as one fraction across a slash.
	FontVariantNumericDiagonalFractions FontVariantNumericKind = "diagonal-fractions"
	// FontVariantNumericStackedFractions draws 1/2 as one fraction over a bar.
	FontVariantNumericStackedFractions FontVariantNumericKind = "stacked-fractions"
	// FontVariantNumericOrdinal raises the letters after a number, as in 1st.
	FontVariantNumericOrdinal FontVariantNumericKind = "ordinal"
	// FontVariantNumericSlashedZero draws a zero apart from an O.
	FontVariantNumericSlashedZero FontVariantNumericKind = "slashed-zero"
)

// FontVariantNumericValue is what FontVariantNumeric is given: a word, several, a
// keyword of the cascade, or a late value.
type FontVariantNumericValue interface {
	FontVariantNumericKind | []FontVariantNumericKind | Keyword | *Late[[]FontVariantNumericKind]
}

// FontVariantNumeric is the forms of the figures of an element's text, which what
// it holds inherits.
func FontVariantNumeric[V FontVariantNumericValue](value V) Declaration {
	return declareWords[FontVariantNumericKind](computed.PropNumeric, value)
}

// FontVariantEastAsianKind is a word of what FontVariantEastAsian takes: the forms
// of a text's Chinese, Japanese and Korean characters.
type FontVariantEastAsianKind string

// The forms of East Asian characters. Normal stands alone; of the others, one of
// the standards and one of the widths at most.
const (
	// FontVariantEastAsianNormal leaves them to the font.
	FontVariantEastAsianNormal FontVariantEastAsianKind = "normal"
	// FontVariantEastAsianJIS78 and the three after it are the forms of a Japanese
	// standard, by its year.
	FontVariantEastAsianJIS78       FontVariantEastAsianKind = "jis78"
	FontVariantEastAsianJIS83       FontVariantEastAsianKind = "jis83"
	FontVariantEastAsianJIS90       FontVariantEastAsianKind = "jis90"
	FontVariantEastAsianJIS04       FontVariantEastAsianKind = "jis04"
	FontVariantEastAsianSimplified  FontVariantEastAsianKind = "simplified"
	FontVariantEastAsianTraditional FontVariantEastAsianKind = "traditional"
	// FontVariantEastAsianFullWidth draws each character as wide as a square.
	FontVariantEastAsianFullWidth FontVariantEastAsianKind = "full-width"
	// FontVariantEastAsianProportionalWidth draws each character as wide as its
	// shape.
	FontVariantEastAsianProportionalWidth FontVariantEastAsianKind = "proportional-width"
	// FontVariantEastAsianRuby is the forms made for a ruby's small text.
	FontVariantEastAsianRuby FontVariantEastAsianKind = "ruby"
)

// FontVariantEastAsianValue is what FontVariantEastAsian is given: a word, several,
// a keyword of the cascade, or a late value.
type FontVariantEastAsianValue interface {
	FontVariantEastAsianKind | []FontVariantEastAsianKind | Keyword | *Late[[]FontVariantEastAsianKind]
}

// FontVariantEastAsian is the forms of the Chinese, Japanese and Korean characters
// of an element's text, which what it holds inherits.
func FontVariantEastAsian[V FontVariantEastAsianValue](value V) Declaration {
	return declareWords[FontVariantEastAsianKind](computed.PropEastAsian, value)
}

// FontVariantAlternatesKind is what FontVariantAlternates takes: whether a text is
// drawn in the font's other forms.
type FontVariantAlternatesKind string

// The other forms of a font.
const (
	FontVariantAlternatesNormal FontVariantAlternatesKind = "normal"
	// FontVariantAlternatesHistoricalForms is the forms of old, such as the long s.
	FontVariantAlternatesHistoricalForms FontVariantAlternatesKind = "historical-forms"
)

// FontVariantAlternatesValue is what FontVariantAlternates is given: a
// FontVariantAlternatesKind, a keyword of the cascade, or a late value.
type FontVariantAlternatesValue interface {
	FontVariantAlternatesKind | Keyword | *Late[FontVariantAlternatesKind]
}

// FontVariantAlternates is whether an element's text is drawn in the font's other
// forms, which what it holds inherits.
func FontVariantAlternates[V FontVariantAlternatesValue](value V) Declaration {
	return declareWord[FontVariantAlternatesKind](computed.PropAlternates, value)
}

// FontVariantPositionKind is what FontVariantPosition takes: whether a text is drawn
// in the font's forms below or above the line.
type FontVariantPositionKind string

// The places of a font's forms.
const (
	FontVariantPositionNormal FontVariantPositionKind = "normal"
	// FontVariantPositionSub is the font's subscript forms, a smaller text lowered
	// where it has none.
	FontVariantPositionSub FontVariantPositionKind = computed.WordSub
	// FontVariantPositionSuper is the font's superscript forms, a smaller text
	// raised where it has none.
	FontVariantPositionSuper FontVariantPositionKind = computed.WordSuper
)

// FontVariantPositionValue is what FontVariantPosition is given: a
// FontVariantPositionKind, a keyword of the cascade, or a late value.
type FontVariantPositionValue interface {
	FontVariantPositionKind | Keyword | *Late[FontVariantPositionKind]
}

// FontVariantPosition is whether an element's text is drawn in the font's forms
// below or above the line, which what it holds inherits.
func FontVariantPosition[V FontVariantPositionValue](value V) Declaration {
	return declareWord[FontVariantPositionKind](computed.PropPosition, value)
}

// FontVariantEmojiKind is what FontVariantEmoji takes: how the signs of a text that may
// be emoji are drawn.
type FontVariantEmojiKind = computed.FontEmoji

// The forms of a sign that may be an emoji, as a heart.
const (
	// FontVariantEmojiNormal leaves it to the fonts.
	FontVariantEmojiNormal = computed.NormalEmoji
	// FontVariantEmojiText draws it as text, in one colour.
	FontVariantEmojiText = computed.TextEmoji
	// FontVariantEmojiEmoji draws it as an emoji, in colours.
	FontVariantEmojiEmoji = computed.PictureEmoji
	// FontVariantEmojiUnicode draws it as Unicode says of the sign.
	FontVariantEmojiUnicode = computed.UnicodeEmoji
)

// FontVariantEmojiValue is what FontVariantEmoji is given: a FontVariantEmojiKind, a
// keyword of the cascade, or a late value.
type FontVariantEmojiValue interface {
	FontVariantEmojiKind | Keyword | *Late[FontVariantEmojiKind]
}

// FontVariantEmoji is how the signs of an element's text that may be emoji are drawn,
// which what it holds inherits. A selector behind a sign in the text wins over it.
func FontVariantEmoji[V FontVariantEmojiValue](value V) Declaration {
	return declare[FontVariantEmojiKind](computed.PropEmoji, value)
}

// FontVariantKind is what FontVariant takes: each of its longhands' values, the zero
// value of one its normal.
type FontVariantKind struct {
	Caps       FontVariantCapsKind
	Ligatures  []FontVariantLigaturesKind
	Numeric    []FontVariantNumericKind
	EastAsian  []FontVariantEastAsianKind
	Alternates FontVariantAlternatesKind
	Position   FontVariantPositionKind
	Emoji      FontVariantEmojiKind
}

// FontVariantValue is what FontVariant is given: a FontVariantKind, a keyword of the
// cascade, or a late value.
type FontVariantValue interface {
	FontVariantKind | Keyword | *Late[FontVariantKind]
}

// FontVariant is the forms of an element's text, all its longhands in one call, in
// the order a text writes them back.
func FontVariant[V FontVariantValue](value V) Group {
	return Group{
		declareFrom(computed.PropLigatures, value, func(v FontVariantKind) string {
			return variantWords(computed.PropLigatures, v.Ligatures)
		}),
		declareFrom(computed.PropCaps, value, func(v FontVariantKind) FontVariantCapsKind { return v.Caps }),
		declareFrom(computed.PropAlternates, value, func(v FontVariantKind) string {
			return variantWords(computed.PropAlternates, []FontVariantAlternatesKind{v.Alternates})
		}),
		declareFrom(computed.PropNumeric, value, func(v FontVariantKind) string {
			return variantWords(computed.PropNumeric, v.Numeric)
		}),
		declareFrom(computed.PropEastAsian, value, func(v FontVariantKind) string {
			return variantWords(computed.PropEastAsian, v.EastAsian)
		}),
		declareFrom(computed.PropPosition, value, func(v FontVariantKind) string {
			return variantWords(computed.PropPosition, []FontVariantPositionKind{v.Position})
		}),
		declareFrom(computed.PropEmoji, value, func(v FontVariantKind) FontVariantEmojiKind { return v.Emoji }),
	}
}

// declareWords gives name, a longhand of font-variant kept as its words, one word
// or several.
func declareWords[Word ~string](name string, value any) Declaration {
	if word, single := value.(Word); single {
		value = []Word{word}
	}

	return declareFrom(name, value, func(words []Word) string { return variantWords(name, words) })
}

// declareWord gives name, a longhand of font-variant kept as its word, one word.
func declareWord[Word ~string](name string, value any) Declaration {
	return declareFrom(name, value, func(word Word) string { return variantWords(name, []Word{word}) })
}

// variantWords are words as the longhand name holds them: "" for normal or for
// none of them, and the rest in the order of their groups, those it does not take
// after them, for the sheet to drop.
func variantWords[Word ~string](name string, words []Word) string {
	if len(words) == 0 || len(words) == 1 && words[0] == "" || len(words) == 1 && words[0] == "normal" {
		return ""
	}

	groups := computed.VariantGroups[name]
	var ordered []string
	for _, group := range groups {
		for _, word := range words {
			if slices.Contains(group, string(word)) {
				ordered = append(ordered, string(word))
			}
		}
	}
	for _, word := range words {
		taken := slices.ContainsFunc(groups, func(group []string) bool { return slices.Contains(group, string(word)) })
		if !taken {
			ordered = append(ordered, string(word))
		}
	}

	return strings.Join(ordered, " ")
}
