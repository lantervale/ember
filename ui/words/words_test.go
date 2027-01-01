package words_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/internal/wordlist"
	"github.com/lantervale/ember/ui"
	_ "github.com/lantervale/ember/ui/words"
)

// TestTheListsHoldTheWordsOfTheirTextFiles counts the words of each list and sums them, against
// the text files they are made of, sorted, a word a line.
func TestTheListsHoldTheWordsOfTheirTextFiles(t *testing.T) {
	for _, c := range []struct {
		file  string
		words int
		sum   string
	}{
		{"thai.trie", 26383, "cf8726e7e95dc6a80fe235d8a15188d5c49d2abfd1603dd009f136d3c233c716"},
		{"lao.trie", 11206, "fb6a804a14926ce9a03c36c51dde92d4355def20d3e184074ea65f9de0e14783"},
		{"khmer.trie", 19625, "1b7cf71ee6bf02b5e4b0f995dcbe207c2fc9a4e2dafecca3f63501f4a980e637"},
		{"burmese.trie", 41120, "4ed2529071cf7fecbe458535b4fb4490bc3254fb7d9733227b0ff3cf328a3e03"},
	} {
		data, err := os.ReadFile(c.file)
		require.NoError(t, err)

		words := wordlist.New(wordlist.Thai, data).Words()

		sum := sha256.Sum256([]byte(strings.Join(words, "\n")))
		assert.Len(t, words, c.words, c.file)
		assert.Equal(t, c.sum, hex.EncodeToString(sum[:]), c.file)
	}
}

// TestALineBreaksBetweenWords sets each text in a box as narrow as its longest word: a word a line,
// the breaks being Chrome 158's.
func TestALineBreaksBetweenWords(t *testing.T) {
	for _, c := range []struct {
		about, text, style string
		lines              float64
	}{
		{"Thai", "ภาษาไทยไม่เว้นวรรคระหว่างคำ", "", 6},
		{"Thai, under keep-all", "ภาษาไทยไม่เว้นวรรคระหว่างคำ", "word-break: keep-all", 6},
		{"Thai, kept on a line", "ภาษาไทยไม่เว้นวรรคระหว่างคำ", "white-space: nowrap", 1},
		{"Burmese", "မြန်မာစာသည်စကားလုံး", "", 3},
		{"Latin", "unspaced", "", 1},
	} {
		d := usual.Document()
		box := html.Div(css.Style("width: min-content; font: 20px/20px sans-serif; "+c.style), ui.Text(c.text))
		d.Body().Append(box)

		d.Layout(geom.V2(800, 600))

		assert.InDelta(t, c.lines, d.BorderBox(box).H/20, 0.01, c.about)
	}
}
