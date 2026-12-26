package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const definingByWidth = `
@media (width >= 50px) {` + losingDefinitions + `}
@media (width >= 100px) {` + winningDefinitions + `}` + readingDefinitions

// A definition inside @media stands while the medium holds, and the page follows
// as it changes, as WPT's css-mixins/functions/function-in-media.html has it.
func TestADefinitionInsideMediaStandsWhileItHolds(t *testing.T) {
	t.Parallel()

	own := parsedAsBrowser(t, definingByWidth)
	joined, warnings := Join("t.css", "screen", []*Sheet{own})
	require.Empty(t, warnings)
	importing := parsedAsBrowser(t, `@import "a.css";`)

	for name, sheet := range map[string]*Sheet{
		"alone":    own,
		"joined":   joined,
		"imported": WithImports(importing, []*Sheet{own}),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			medium := Media{Width: 60, Height: 300}
			tr, size := sizesUnder(medium, sheet)
			assert.Equal(t, [2]string{"2px", "2px"}, size(), "the first holds")

			medium.Width = 100
			tr.SetMedia(medium)
			assert.Equal(t, [2]string{"1px", "1px"}, size(), "both hold, the last wins")

			medium.Width = 60
			tr.SetMedia(medium)
			assert.Equal(t, [2]string{"2px", "2px"}, size(), "the first alone again")
		})
	}
}

// Every @media round a definition is to hold.
func TestADefinitionInsideTwoMediaNeedsBoth(t *testing.T) {
	t.Parallel()

	sheet := parsedAsBrowser(t, losingDefinitions+`
@media (width >= 50px) { @media (height >= 50px) {`+winningDefinitions+`} }`+readingDefinitions)

	medium := Media{Width: 60, Height: 40}
	tr, size := sizesUnder(medium, sheet)
	assert.Equal(t, [2]string{"2px", "2px"}, size(), "the height does not hold")

	medium.Height = 60
	tr.SetMedia(medium)
	assert.Equal(t, [2]string{"1px", "1px"}, size())
}
