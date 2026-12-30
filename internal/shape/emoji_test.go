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
		"1\ufe0f\u20e3":   true,
		"❤\ufe0f":         true,
		"❤\ufe0f\u200d🔥": true,
		"✌🏻":              true,
		"❤":               false,
		"❤\ufe0e":         false,
		"12":              false,
		"❤🔥":              false,
		"👩\u200d🔥":       false,
		"ｱﾞ":              false,
	} {
		_, size := utf8.DecodeRuneInString(text)
		assert.Equal(t, want, shape.AskedAsEmoji(text[size:]), "%q", text)
	}
}
