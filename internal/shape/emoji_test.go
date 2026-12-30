package shape_test

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/shape"
)

func TestWhatFollowsACharacterMayMakeAnEmojiOfIt(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]bool{
		"1\ufe0f\u20e3":  true,
		"❤\ufe0f":        true,
		"❤\ufe0f\u200d🔥": true,
		"✌🏻":             true,
		"❤":              false,
		"❤\ufe0e":        false,
		"12":             false,
		"❤🔥":             false,
		"👩\u200d🔥":       false,
		"ｱﾞ":             false,
	} {
		r, size := utf8.DecodeRuneInString(text)
		assert.Equal(t, want, shape.AskedAsEmoji(r, text[size:]), "%q", text)
		assert.True(t, !want || shape.MayAskForEmoji(text), "%q", text)
	}
}

func TestATextOfLettersAsksForNoEmoji(t *testing.T) {
	t.Parallel()
	for _, text := range []string{"", "plain", "naïve", "漢字", "한국어", "שלום", "❤ and ☎", "他说，好！真的？（是）", "ｱｲｳ", "😀🌐", "한국어，"} {
		assert.False(t, shape.MayAskForEmoji(text), "%q", text)
	}
}
