package main

import (
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/wordlist"
)

// TestTheWordsOfATrieComeOutAgain makes tries of words chosen so that every form of a node is
// there: runs longer than one holds, branches of up to 200 ways, jumps of one, two and three bytes.
func TestTheWordsOfATrieComeOutAgain(t *testing.T) {
	for _, c := range []struct{ words, letters, longest int }{
		{1, 1, 1},
		{1, 200, 60},
		{40, 3, 6},
		{3000, 200, 4},
		{60000, 60, 12},
	} {
		dice := rand.New(rand.NewPCG(uint64(c.words), uint64(c.letters)))
		in := map[string]bool{}
		for range c.words {
			word := make([]byte, 1+dice.IntN(c.longest))
			for i := range word {
				word[i] = byte(dice.IntN(c.letters))
			}
			in[string(word)] = true
		}
		var want []string
		for word := range in {
			want = append(want, word)
		}
		slices.Sort(want)

		got := wordlist.New(wordlist.Thai, makeTrie(want)).Words()

		assert.Equal(t, want, got, "%d words of %d letters", c.words, c.letters)
	}
}

// TestTheWordsOfATextFile reads a file as ICU writes them: a mark at its start, comments, blank
// lines, and what follows a tab.
func TestTheWordsOfATextFile(t *testing.T) {
	words := wordsIn([]byte("\ufeff  # a comment\nกก\n\nกง\t12\nกฎ # another\n"))

	assert.Equal(t, []string{"กก", "กง", "กฎ"}, words)
}

func TestACharacterOfAnotherScriptIsRefused(t *testing.T) {
	_, err := lettersOf([]string{"กa"}, 0x0E00)

	assert.ErrorContains(t, err, "U+0061 is not of the script")
}

func TestAFileOfChromiumsServerIsInBase64(t *testing.T) {
	const address = "https://chromium.googlesource.com/words.txt"

	encoded, err := io.ReadAll(plain(address+"?format=TEXT", strings.NewReader("4LiB4LiB")))
	require.NoError(t, err)
	asWritten, err := io.ReadAll(plain(address, strings.NewReader("กก")))
	require.NoError(t, err)

	assert.Equal(t, "กก", string(encoded))
	assert.Equal(t, "กก", string(asWritten))
}

func TestAnotherTextFileThanTheOneNamedIsRefused(t *testing.T) {
	file := filepath.Join(t.TempDir(), "words.txt")
	require.NoError(t, os.WriteFile(file, []byte("กก"), 0o600))

	err := run(file, "0123", 0x0E00, filepath.Join(t.TempDir(), "words.trie"))

	assert.ErrorContains(t, err, "not 0123")
}
