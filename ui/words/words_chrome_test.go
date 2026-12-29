//go:build chrome

package words_test

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/internal/wordlist"
	"github.com/lantervale/ember/ui"
)

// sentences are count texts of words taken at random from the list in file, whose bytes count from
// first: some with a letter gone or written twice, some with a digit, a space or a Latin word.
func sentences(t *testing.T, file string, script wordlist.Script, first rune, count int) []string {
	t.Helper()
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	words := wordlist.New(script, data).Words()
	dice := rand.New(rand.NewPCG(1630, uint64(first)))

	texts := make([]string, count)
	for i := range texts {
		var letters []rune
		for range 1 + dice.IntN(8) {
			for _, letter := range []byte(words[dice.IntN(len(words))]) {
				letters = append(letters, first+rune(letter))
			}
		}
		at := 1 + dice.IntN(len(letters))
		head, tail := string(letters[:at]), string(letters[at:])
		switch dice.IntN(8) {
		case 0:
			head = string(letters[:at-1])
		case 1:
			head += string(letters[at-1])
		case 2:
			head += "12"
		case 3:
			head += " "
		case 4:
			head += "ember"
		case 5:
			head += string(first + 0x2F) // Thai's sign of an abbreviation
		case 6:
			head += string(first + 0x46) // Thai's sign of a repeat
		}
		texts[i] = head + tail
	}

	return texts
}

// cutBefore is the last place up to at where letters may be cut: not before a mark, nor before a
// vowel that goes with the letter before it.
func cutBefore(letters []rune, at int) int {
	for at > 0 && uniseg.GraphemeClusterCount(string(letters[at-1:at+1])) == 1 {
		at--
	}

	return at
}

// breaksAlikeFromEachLine reports a text whose breaks stay where they are when it is read again from
// one of them, as Chrome reads it for each line: the last four letters of a text are one word to it
// then, which shows only in a box narrower than a word, as this test's are.
func breaksAlikeFromEachLine(text string) bool {
	breaksFrom := func(from int) []int {
		var breaks []int
		wordlist.BreaksIn(text[from:], func(at int) { breaks = append(breaks, from+at) })

		return breaks
	}

	const stacked = "\u1039"
	all := breaksFrom(0)
	for i, at := range all {
		if strings.HasPrefix(text[at:], stacked) || strings.HasSuffix(text[:at], stacked) {
			return false // two Burmese letters drawn as one, which Chrome does not cut
		}
		if !slices.Equal(all[i+1:], breaksFrom(at)) {
			return false
		}
	}

	return true
}

// TestLinesBreakBetweenWordsAsInChrome gives each word of a text a line of its own, in one run or in
// two, under three values of word-break and line-break: those
// that break between letters are not of the lists: there are as many lines as in Chrome.
func TestLinesBreakBetweenWordsAsInChrome(t *testing.T) {
	for _, c := range []struct {
		file   string
		script wordlist.Script
		first  rune
	}{
		{"thai.trie", wordlist.Thai, 0x0E00},
		{"lao.trie", wordlist.Lao, 0x0E80},
		{"khmer.trie", wordlist.Khmer, 0x1780},
		{"burmese.trie", wordlist.Burmese, 0x1000},
	} {
		t.Run(strings.TrimSuffix(c.file, ".trie"), func(t *testing.T) {
			styles := []string{"", "word-break: keep-all", "line-break: loose"}
			d := usual.Document(css.CSS(`.box { width: 0; font: 20px/20px sans-serif; }`))
			var boxes []*ui.Node
			var about []string
			for i, text := range sentences(t, c.file, c.script, c.first, 1500) {
				if !breaksAlikeFromEachLine(text) {
					continue
				}
				style := styles[i%len(styles)]
				letters := []rune(text)
				half := len(letters)
				if i%3 == 0 {
					half = cutBefore(letters, half/2)
				}
				rest := html.Span(ui.Text(string(letters[half:])))
				box := html.Div(ui.Class("box"), css.Style(style), ui.Text(string(letters[:half])), rest)
				d.Body().Append(box)
				boxes = append(boxes, box)
				about = append(about, style+" | "+text)
			}

			size := geom.V2(800, 600)
			found, err := uichrome.Eval(d, size,
				`return [...document.querySelectorAll(".box")].map(box => box.getBoundingClientRect().height / 20);`)
			require.NoError(t, err)
			var want []float64
			require.NoError(t, json.Unmarshal(found, &want))
			require.Len(t, want, len(boxes))

			d.Layout(size)

			lines := 0.0
			for i, box := range boxes {
				assert.InDelta(t, want[i], d.BorderBox(box).H/20, 0.01, about[i])
				lines += want[i]
			}
			t.Logf("%d texts, %.0f lines", len(boxes), lines)
		})
	}
}
