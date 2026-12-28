package layout //nolint:testpackage // reads the shown text of a run

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

// CasedText is a text in a language, and what text-transform shows it as.
type CasedText struct {
	Lang       string
	Case       computed.TextCase
	Text, Want string
}

// CasedByLanguage is held to Chrome by TestCaseChangesByLanguageAsInChrome.
func CasedByLanguage() []CasedText {
	return []CasedText{
		{"tr", computed.Uppercase, "istanbul ılık", "İSTANBUL ILIK"},
		{"tr-TR", computed.Lowercase, "İSTANBUL ILIK", "istanbul ılık"},
		{"tr-Latn", computed.Lowercase, "IST", "ıst"},
		{"AZ", computed.Uppercase, "iki", "İKİ"},
		{"en", computed.Uppercase, "istanbul", "ISTANBUL"},
		{"lt", computed.Uppercase, "i\u0307\u0300 j\u0307 x\u0307", "I\u0300 J X\u0307"},
		{"lt", computed.Lowercase, "I\u0300", "i\u0307\u0300"},
		{"el", computed.Uppercase, "καλημέρα αύριο", "ΚΑΛΗΜΕΡΑ ΑΥΡΙΟ"},
		{"el", computed.Uppercase, "θεϊκό", "ΘΕΪΚΟ"},
		{"el", computed.Uppercase, "ευφυΐα Νεράιδα", "ΕΥΦΥΪΑ ΝΕΡΑΪΔΑ"},
		{"el", computed.Uppercase, "ήσουν ή εγώ ή εσύ", "ΗΣΟΥΝ Ή ΕΓΩ Ή ΕΣΥ"},
		{"el", computed.Uppercase, "ᾳ ὤ straße", "ΑΙ Ω STRASSE"},
		{"el", computed.Uppercase, "α\u0302ι", "ΑΪ"},
		{"", computed.Uppercase, "ό", "Ό"},
		{"", computed.Capitalize, "ⅰⅰ 3rd", "Ⅰⅰ 3rd"},
		{"nl", computed.Capitalize, "ijsland", "Ijsland"},
		{"tr", computed.Capitalize, "istanbul", "Istanbul"},
	}
}

// casedUnlikeChrome is what the standard and WPT ask for and Chrome 158 does otherwise.
func casedUnlikeChrome() []CasedText {
	return []CasedText{
		{"", computed.Capitalize, "ⓐⓑ", "ⓐⓑ"},
		{"tr-Cyrl", computed.Lowercase, "IСТАНБУЛ", "iстанбул"},
	}
}

func TestCaseChangesInTheLanguageOfTheText(t *testing.T) {
	for _, c := range slices.Concat(CasedByLanguage(), casedUnlikeChrome()) {
		st := computed.Blank()
		st.TextTransform = computed.TextTransform{Case: c.Case}
		st.Font.Lang = c.Lang
		inWord := false

		assert.Equal(t, c.Want, shownText(c.Text, st, nil, &inWord), "%s in %q", c.Text, c.Lang)
	}
}
