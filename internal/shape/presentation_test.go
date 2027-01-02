package shape_test

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/shape"
)

// What each says is Chrome 158's under font-variant-emoji: emoji.
func TestATextOfPicturesMakesAnEmojiOfEachSign(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]bool{
		"☺":             true,
		"☺a":            true,
		"☺☺":            true,
		"1":             true,
		"#":             true,
		"©":             true,
		"㊗":             true,
		"😀":             true,
		"1\u20e3":       true,
		"1\ufe0f\u20e3": true,
		"❤\u200d🔥":      true,
		"☺\U0001f3fb":   true,
		"☺\ufe0e":       false,
		"1\ufe0e\u20e3": false,
		"☺\u0301":       false,
		"→":             false,
		"a":             false,
		"漢":             false,
	} {
		r, size := utf8.DecodeRuneInString(text)

		assert.Equal(t, want, shape.AsPictures.AskedAsEmoji(r, text[size:]), "%q", text)
		assert.True(t, shape.AsPictures.MayAskForEmoji(text), "%q", text)
		assert.Equal(t, shape.AskedAsEmoji(r, text[size:]), shape.ByItself.AskedAsEmoji(r, text[size:]), "%q", text)
	}
}

// The 124 signs are those that Chrome 158 on macOS turns into emoji for font-variant-emoji: emoji, of the characters
// it draws as text otherwise.
func TestTheSignsThatMayBeEmojiAreThoseOfChrome(t *testing.T) {
	t.Parallel()
	const (
		turned = "#*0123456789©®‼⁉™ℹ↔↕↖↗↘↙↩↪⌨⏏⏭⏮⏯⏱⏲⏸⏹⏺Ⓜ▪▫▶◀◻◼☀☁☂☃☄☎☑☘☠☢☣☦☪☮☯☸☹☺♀♂♟♠♣♥♦♨♻♾⚒⚔⚕⚖⚗⚙⚛⚜⚠⚧⚰⚱" +
			"⛈⛏⛑⛓⛩⛰⛱⛴⛷⛸" +
			"✂✈✉✏✒✔✖✝✡✳✴❄❇❣❤➡⤴⤵⬅⬆⬇〰〽㊗㊙🅰🅱🅾🅿🈂🈷"
		always = "⌚⌛⏩⏪⏫⏬⏰⏳◽◾☔☕☝♈♉♊♋♌♍♎♏♐♑♒♓♿⚓⚡⚪⚫⚽⚾⛄⛅" +
			"⛎⛔⛪⛲⛳⛵⛹⛺⛽✅✊✋✌✍✨❌❎❓❔❕❗➕➖➗➰➿⬛⬜⭐⭕"
		lastSign = 0x1F000
	)
	said := map[rune]bool{}
	for _, r := range turned + always {
		said[r] = true
	}
	assert.Equal(t, 124, utf8.RuneCountInString(turned))

	for r := range rune(lastSign) {
		if shape.MayBeEmoji(r) != said[r] {
			t.Errorf("%c %U: %t, Chrome %t", r, r, shape.MayBeEmoji(r), said[r])
		}
	}
}
