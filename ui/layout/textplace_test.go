package layout //nolint:testpackage // tests unexported internals

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAPlaceIsFoundFromAnyOther looks for characters of a few texts in a random order, and
// compares with the text cut into its characters.
func TestAPlaceIsFoundFromAnyOther(t *testing.T) {
	texts := []string{"", "words and more", "été à Noël", "كتب 中文 😀!", "a\xffb\xe2\x82c"}
	r := rand.New(rand.NewPCG(621, 1))
	var place textPlace

	for range 5_000 {
		text := texts[r.IntN(len(texts))]
		starts := []int{}
		for at := range text {
			starts = append(starts, at)
		}
		n := r.IntN(len(starts) + 3)
		want := len(text)
		if n < len(starts) {
			want = starts[n]
		}

		require.Equal(t, want, place.find(text, n), "character %d of %q", n, text)
	}
}

// TestLinesInOrderWalkTheirTextOnce asks for the two ends of each line of a long text, as a
// paragraph does as it is written.
func TestLinesInOrderWalkTheirTextOnce(t *testing.T) {
	const line, lines = 80, 20_000
	text := strings.Repeat("é", line*lines)
	var place textPlace
	walked := 0

	for from := 0; from < line*lines; from += line {
		for _, n := range []int{from, from + line} {
			before := place.char
			place.find(text, n)
			walked += max(place.char-before, before-place.char)
		}
	}

	require.LessOrEqual(t, walked, 2*line*lines)
}
