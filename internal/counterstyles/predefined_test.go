package counterstyles_test

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/counterstyles"
)

//nolint:gochecknoglobals // a flag of the test run
var update = flag.Bool("update", false, "write testdata/predefined.txt again")

const recorded = "testdata/predefined.txt"

func TestThePredefinedStylesWriteWhatWasRecorded(t *testing.T) {
	written := markersOfPredefined()
	if *update {
		require.NoError(t, os.WriteFile(recorded, []byte(written), 0o644))
	}

	want, err := os.ReadFile(recorded)
	require.NoError(t, err)

	assert.Equal(t, string(want), written)
}

func TestOnlyTheStylesOfTheStandardArePredefined(t *testing.T) {
	for _, name := range predefinedNames() {
		assert.True(t, counterstyles.IsPredefined(name), name)
	}
	assert.False(t, counterstyles.IsPredefined("letters"))
	assert.False(t, counterstyles.IsPredefined("none"))
}

func predefinedNames() []string {
	return strings.Fields(`
		decimal decimal-leading-zero arabic-indic bengali cambodian khmer devanagari gujarati gurmukhi kannada
		lao malayalam mongolian myanmar oriya persian tamil telugu thai tibetan
		lower-alpha lower-latin upper-alpha upper-latin lower-greek
		hiragana hiragana-iroha katakana katakana-iroha
		armenian upper-armenian lower-armenian georgian hebrew lower-roman upper-roman
		disc circle square disclosure-open disclosure-closed
		cjk-decimal cjk-earthly-branch cjk-heavenly-stem cjk-ideographic
		japanese-informal japanese-formal korean-hangul-formal korean-hanja-informal korean-hanja-formal
		simp-chinese-informal simp-chinese-formal trad-chinese-informal trad-chinese-formal ethiopic-numeric`)
}

func markersOfPredefined() string {
	numbers := []int{-10000, -9999, -12, -1, 0}
	for n := 1; n <= 60; n++ {
		numbers = append(numbers, n)
	}
	for place := 10; place <= 1000; place *= 10 {
		for digit := 1; digit <= 9; digit++ {
			numbers = append(numbers, digit*place)
		}
	}
	numbers = append(numbers, 101, 110, 1010, 3999, 9999, 10000, 10999, 11000, 19999, 20000, 1000001, 100000000)

	predefined := counterstyles.Predefined()
	var b strings.Builder
	for _, name := range predefinedNames() {
		fmt.Fprintf(&b, "%s\n", name)
		for _, n := range numbers {
			fmt.Fprintf(&b, "\t%d %q\n", n, predefined.Marker(name, n))
		}
	}

	return b.String()
}
