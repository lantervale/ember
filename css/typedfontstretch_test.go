package css_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui/style"
)

// fontStretchDeclarations are the widths of letters written in Go, by the text of
// each: a width with a name is written as its percentage, as a script reads it.
func fontStretchDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"font-stretch: 50%":     style.FontStretch(style.FontStretchUltraCondensed),
		"font-stretch: 62.5%":   style.FontStretch(style.FontStretchExtraCondensed),
		"font-stretch: 75%":     style.FontStretch(style.FontStretchCondensed),
		"font-stretch: 87.5%":   style.FontStretch(style.FontStretchSemiCondensed),
		"font-stretch: 100%":    style.FontStretch(style.FontStretchNormal),
		"font-stretch: 112.5%":  style.FontStretch(style.FontStretchSemiExpanded),
		"font-stretch: 125%":    style.FontStretch(style.FontStretchExpanded),
		"font-stretch: 150%":    style.FontStretch(style.FontStretchExtraExpanded),
		"font-stretch: 200%":    style.FontStretch(style.FontStretchUltraExpanded),
		"font-stretch: 90%":     style.FontStretch(style.FontStretchPercent(90)),
		"font-stretch: 300%":    style.FontStretch(style.FontStretchPercent(300)),
		"font-stretch: inherit": style.FontStretch(style.Inherit),
		"font-stretch: initial": style.FontStretch(style.Initial),
	}
}

func TestTheWidthOfLettersWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, fontStretchDeclarations())
}

// A width with a name is the one of its word in a text.
func TestAWidthWithANameIsTheOneOfItsWord(t *testing.T) {
	t.Parallel()

	readsAsItsWord(t, map[string]style.Declaration{
		"font-stretch: ultra-condensed": style.FontStretch(style.FontStretchUltraCondensed),
		"font-stretch: extra-condensed": style.FontStretch(style.FontStretchExtraCondensed),
		"font-stretch: condensed":       style.FontStretch(style.FontStretchCondensed),
		"font-stretch: semi-condensed":  style.FontStretch(style.FontStretchSemiCondensed),
		"font-stretch: normal":          style.FontStretch(style.FontStretchNormal),
		"font-stretch: semi-expanded":   style.FontStretch(style.FontStretchSemiExpanded),
		"font-stretch: expanded":        style.FontStretch(style.FontStretchExpanded),
		"font-stretch: extra-expanded":  style.FontStretch(style.FontStretchExtraExpanded),
		"font-stretch: ultra-expanded":  style.FontStretch(style.FontStretchUltraExpanded),
	})
}

// readsAsItsWord holds each declaration written in Go to the value its text is read
// as, a text written otherwise than the Go one is.
func readsAsItsWord(t *testing.T, typed map[string]style.Declaration) {
	t.Helper()
	for text, declaration := range typed {
		written, warns := css.ParseInline(text)
		require.Empty(t, warns, text)
		require.Len(t, written, 1, text)

		value, _ := declaration.Specified()
		writtenValue, _ := written[0].Specified()
		assert.Equal(t, writtenValue, value, text)
	}
}

// refusedFontStretches are the widths the types let FontStretch be given that CSS
// has no text for, by what that text would be.
func refusedFontStretches() map[string]style.Declaration {
	return map[string]style.Declaration{
		"font-stretch: -10%":  style.FontStretch(style.FontStretchPercent(-10)),
		"font-stretch: NaN%":  style.FontStretch(style.FontStretchPercent(math.NaN())),
		"font-stretch: +Inf%": style.FontStretch(style.FontStretchPercent(math.Inf(1))),
	}
}

func TestASheetDropsFromGoAWidthOfLettersATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedFontStretches() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}
