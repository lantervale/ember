package wordlist

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// listed is a list of the words กก, กกก and กข in Thai, the letters after one another: ก is 1.
func listed() *List {
	return New(Thai, []byte{
		0x10, 0x01, // ก, then one of two
		0x01, 0x01, 0x24, 0x02, 0x21, // ก, on to the word's end two bytes further, or ข, the end
		0x20, 0x10, 0x01, 0x21, // a word, and ก more makes another
	})
}

func TestTheWordsOfAList(t *testing.T) {
	assert.Equal(t, []string{"\x01\x01", "\x01\x01\x01", "\x01\x02"}, listed().Words())
}

// TestTheLongestWordThatOthersFollow reads กกกกขกข: กกก would leave a ก that begins กข, and the
// longest word is taken that two more words may follow.
func TestTheLongestWordThatOthersFollow(t *testing.T) {
	assert.Equal(t, []int{3, 5}, listed().Breaks([]rune("กกกกขกข")))
}

func TestFourLettersAreOneWordInThai(t *testing.T) {
	assert.Empty(t, listed().Breaks([]rune("กกกข")))
}

func TestATextOfNoListHasNoBreaks(t *testing.T) {
	BreaksIn("ภาษาไทยไม่เว้นวรรค, and Latin", func(at int) { t.Errorf("a break at %d", at) })
}

// TestBreaksAreFoundInTheMiddleOfAText finds them by the byte, between a Latin word and digits.
func TestBreaksAreFoundInTheMiddleOfAText(t *testing.T) {
	carried = []*List{listed()}
	defer func() { carried = nil }()
	var at []int

	BreaksIn("é กกกกขกข12", func(i int) { at = append(at, i) })

	assert.Equal(t, []int{3 + 3*3, 3 + 5*3}, at)
}
