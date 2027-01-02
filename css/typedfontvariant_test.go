package css_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// fontVariantDeclarations are the longhands of font-variant written in Go, by the
// text of each: several words in the order a text is written back.
func fontVariantDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"font-variant-caps: normal":          style.FontVariantCaps(style.FontVariantCapsNormal),
		"font-variant-caps: small-caps":      style.FontVariantCaps(style.FontVariantCapsSmallCaps),
		"font-variant-caps: all-small-caps":  style.FontVariantCaps(style.FontVariantCapsAllSmallCaps),
		"font-variant-caps: petite-caps":     style.FontVariantCaps(style.FontVariantCapsPetiteCaps),
		"font-variant-caps: all-petite-caps": style.FontVariantCaps(style.FontVariantCapsAllPetiteCaps),
		"font-variant-caps: unicase":         style.FontVariantCaps(style.FontVariantCapsUnicase),
		"font-variant-caps: titling-caps":    style.FontVariantCaps(style.FontVariantCapsTitlingCaps),
		"font-variant-caps: inherit":         style.FontVariantCaps(style.Inherit),

		"font-variant-ligatures: normal":           style.FontVariantLigatures(style.FontVariantLigaturesNormal),
		"font-variant-ligatures: none":             style.FontVariantLigatures(style.FontVariantLigaturesNone),
		"font-variant-ligatures: common-ligatures": style.FontVariantLigatures(style.FontVariantLigaturesCommon),
		"font-variant-ligatures: no-common-ligatures no-contextual": style.FontVariantLigatures(
			[]style.FontVariantLigaturesKind{style.FontVariantLigaturesNoContextual, style.FontVariantLigaturesNoCommon},
		),
		"font-variant-ligatures: discretionary-ligatures historical-ligatures contextual": style.FontVariantLigatures(
			[]style.FontVariantLigaturesKind{
				style.FontVariantLigaturesDiscretionary,
				style.FontVariantLigaturesHistorical,
				style.FontVariantLigaturesContextual,
			},
		),
		"font-variant-ligatures: no-discretionary-ligatures no-historical-ligatures": style.FontVariantLigatures(
			[]style.FontVariantLigaturesKind{
				style.FontVariantLigaturesNoHistorical,
				style.FontVariantLigaturesNoDiscretionary,
			},
		),
		"font-variant-ligatures: initial": style.FontVariantLigatures(style.Initial),

		"font-variant-numeric: normal":       style.FontVariantNumeric(style.FontVariantNumericNormal),
		"font-variant-numeric: tabular-nums": style.FontVariantNumeric(style.FontVariantNumericTabular),
		"font-variant-numeric: oldstyle-nums proportional-nums stacked-fractions ordinal slashed-zero": style.
			FontVariantNumeric([]style.FontVariantNumericKind{
				style.FontVariantNumericSlashedZero,
				style.FontVariantNumericOrdinal,
				style.FontVariantNumericStackedFractions,
				style.FontVariantNumericProportional,
				style.FontVariantNumericOldstyle,
			}),
		"font-variant-numeric: lining-nums diagonal-fractions": style.FontVariantNumeric(
			[]style.FontVariantNumericKind{style.FontVariantNumericLining, style.FontVariantNumericDiagonalFractions},
		),
		"font-variant-numeric: inherit": style.FontVariantNumeric(style.Inherit),

		"font-variant-east-asian: normal":      style.FontVariantEastAsian(style.FontVariantEastAsianNormal),
		"font-variant-east-asian: jis78":       style.FontVariantEastAsian(style.FontVariantEastAsianJIS78),
		"font-variant-east-asian: jis83":       style.FontVariantEastAsian(style.FontVariantEastAsianJIS83),
		"font-variant-east-asian: jis90":       style.FontVariantEastAsian(style.FontVariantEastAsianJIS90),
		"font-variant-east-asian: simplified":  style.FontVariantEastAsian(style.FontVariantEastAsianSimplified),
		"font-variant-east-asian: traditional": style.FontVariantEastAsian(style.FontVariantEastAsianTraditional),
		"font-variant-east-asian: jis04 full-width ruby": style.FontVariantEastAsian(
			[]style.FontVariantEastAsianKind{
				style.FontVariantEastAsianRuby,
				style.FontVariantEastAsianFullWidth,
				style.FontVariantEastAsianJIS04,
			},
		),
		"font-variant-east-asian: proportional-width": style.FontVariantEastAsian(
			style.FontVariantEastAsianProportionalWidth,
		),
		"font-variant-east-asian: unset": style.FontVariantEastAsian(style.Unset),

		"font-variant-alternates: normal": style.FontVariantAlternates(style.FontVariantAlternatesNormal),
		"font-variant-alternates: historical-forms": style.FontVariantAlternates(
			style.FontVariantAlternatesHistoricalForms,
		),
		"font-variant-alternates: inherit": style.FontVariantAlternates(style.Inherit),

		"font-variant-position: normal":  style.FontVariantPosition(style.FontVariantPositionNormal),
		"font-variant-position: sub":     style.FontVariantPosition(style.FontVariantPositionSub),
		"font-variant-position: super":   style.FontVariantPosition(style.FontVariantPositionSuper),
		"font-variant-position: initial": style.FontVariantPosition(style.Initial),

		"font-variant-emoji: normal":  style.FontVariantEmoji(style.FontVariantEmojiNormal),
		"font-variant-emoji: text":    style.FontVariantEmoji(style.FontVariantEmojiText),
		"font-variant-emoji: emoji":   style.FontVariantEmoji(style.FontVariantEmojiEmoji),
		"font-variant-emoji: unicode": style.FontVariantEmoji(style.FontVariantEmojiUnicode),
		"font-variant-emoji: inherit": style.FontVariantEmoji(style.Inherit),
	}
}

func TestTheFormsOfAFontWrittenInGoSayWhatTheirTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, fontVariantDeclarations())
}

// refusedFontVariants are the words the types let the longhands of font-variant be
// given that CSS has no text for, by what that text would be.
func refusedFontVariants() map[string]style.Declaration {
	return map[string]style.Declaration{
		"font-variant-caps: 7": style.FontVariantCaps(style.FontVariantCapsTitlingCaps + 1),
		"font-variant-ligatures: none common-ligatures": style.FontVariantLigatures(
			[]style.FontVariantLigaturesKind{style.FontVariantLigaturesNone, style.FontVariantLigaturesCommon},
		),
		"font-variant-ligatures: common-ligatures no-common-ligatures": style.FontVariantLigatures(
			[]style.FontVariantLigaturesKind{style.FontVariantLigaturesCommon, style.FontVariantLigaturesNoCommon},
		),
		"font-variant-ligatures: normal contextual": style.FontVariantLigatures(
			[]style.FontVariantLigaturesKind{style.FontVariantLigaturesNormal, style.FontVariantLigaturesContextual},
		),
		"font-variant-numeric: none": style.FontVariantNumeric(style.FontVariantNumericKind("none")),
		"font-variant-numeric: tabular-nums tabular-nums": style.FontVariantNumeric(
			[]style.FontVariantNumericKind{style.FontVariantNumericTabular, style.FontVariantNumericTabular},
		),
		"font-variant-numeric: lining-nums oldstyle-nums": style.FontVariantNumeric(
			[]style.FontVariantNumericKind{style.FontVariantNumericLining, style.FontVariantNumericOldstyle},
		),
		"font-variant-east-asian: jis78 simplified": style.FontVariantEastAsian(
			[]style.FontVariantEastAsianKind{style.FontVariantEastAsianJIS78, style.FontVariantEastAsianSimplified},
		),
		"font-variant-east-asian: wide": style.FontVariantEastAsian(style.FontVariantEastAsianKind("wide")),
		"font-variant-alternates: swash": style.FontVariantAlternates(
			style.FontVariantAlternatesKind("swash"),
		),
		"font-variant-emoji: 4":         style.FontVariantEmoji(style.FontVariantEmojiUnicode + 1),
		"font-variant-position: middle": style.FontVariantPosition(style.FontVariantPositionKind("middle")),
	}
}

func TestASheetDropsFromGoTheFormsOfAFontATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedFontVariants() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}

// No word of the cascade is left without its constant.
func TestEveryFormOfAFontHasAName(t *testing.T) {
	t.Parallel()
	declarations := fontVariantDeclarations()

	for name, groups := range computed.VariantGroups {
		for _, group := range groups {
			for _, word := range group {
				found := false
				for text := range declarations {
					found = found || saysWord(text, name, word)
				}
				assert.True(t, found, "no typed %s is held to %q", name, word)
			}
		}
	}
}

// saysWord reports whether text, a declaration, gives the property name word.
func saysWord(text, name, word string) bool {
	words, given := strings.CutPrefix(text, name+": ")

	return given && slices.Contains(strings.Fields(words), word)
}

// fontVariantShorthands are font-variant written in Go, by its text.
func fontVariantShorthands() map[string]style.Group {
	return map[string]style.Group{
		"normal": style.FontVariant(style.FontVariantKind{}),
		"none": style.FontVariant(style.FontVariantKind{
			Ligatures: []style.FontVariantLigaturesKind{style.FontVariantLigaturesNone},
		}),
		"small-caps": style.FontVariant(style.FontVariantKind{Caps: style.FontVariantCapsSmallCaps}),
		"no-common-ligatures small-caps historical-forms tabular-nums slashed-zero ruby super emoji": style.FontVariant(
			style.FontVariantKind{
				Ligatures:  []style.FontVariantLigaturesKind{style.FontVariantLigaturesNoCommon},
				Caps:       style.FontVariantCapsSmallCaps,
				Alternates: style.FontVariantAlternatesHistoricalForms,
				Numeric: []style.FontVariantNumericKind{
					style.FontVariantNumericTabular, style.FontVariantNumericSlashedZero,
				},
				EastAsian: []style.FontVariantEastAsianKind{style.FontVariantEastAsianRuby},
				Position:  style.FontVariantPositionSuper,
				Emoji:     style.FontVariantEmojiEmoji,
			},
		),
		"inherit": style.FontVariant(style.Inherit),
	}
}

// Each font-variant sets the longhands its text does.
func TestAFontVariantWrittenInGoIsTheOneOfItsText(t *testing.T) {
	t.Parallel()

	for text, given := range fontVariantShorthands() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			written, warns := css.ParseInline("font-variant: " + text)
			require.Empty(t, warns)
			require.Len(t, written, 1)
			require.Len(t, given, len(css.LonghandsOf("font-variant")))

			for _, setting := range given {
				longhand := setting.Settings()[0]
				value, _ := longhand.Specified()
				if longhand.Keyword() != style.NoKeyword {
					assert.Equal(t, written[0].Keyword(), longhand.Keyword(), longhand.Name())
					continue
				}
				want, read := written[0].SpecifiedFor(longhand.Name())
				require.True(t, read, longhand.Name())
				assert.Equal(t, want, value, longhand.Name())
			}

			inGo, warns := cascade.SheetOf("item", style.Rule(selector.Tag("p"), given))
			require.Empty(t, warns)
			inText, _ := css.Parse("item", "p { font-variant: "+text+"; }")
			for _, name := range computed.VariantLonghands {
				assert.Equal(t, computedUnder(inText, name), computedUnder(inGo, name), name)
			}
		})
	}
}
