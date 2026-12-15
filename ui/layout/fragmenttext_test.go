package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTheTextRoundAFragmentIsFiveCharactersEachSideAcrossRuns(t *testing.T) {
	c := &inlineContent{runs: []*textRun{
		{text: "héllo "},
		{atomic: &atomicInline{}},
		{text: "wörld"},
		{text: "éa"},
	}}

	before, after := c.around(2, 1, 3)
	atStart, atEnd := c.around(0, 0, 6)
	past, _ := c.around(2, 9, 9)

	assert.Equal(t, "lo ￼w", before, "the characters before, an atomic inline as an object replacement")
	assert.Equal(t, "ldéa", after)
	assert.Equal(t, "", atStart)
	assert.Equal(t, "￼wörl", atEnd)
	assert.Equal(t, "wörld", past, "a character past the run's end reads from its end")
}

func TestTheTextOfARunOnALineIsItsWordsAndSpacesFromTheLeft(t *testing.T) {
	pieces := []piece{
		{kind: word, text: "ab", at: 0},
		{kind: edge},
		{kind: gap, text: " ", at: 2},
		{kind: word, text: "cd", at: 3},
	}
	var ltr, rtl strings.Builder

	fromLTR := textOf(&ltr, pieces, false)
	fromRTL := textOf(&rtl, pieces, true)

	assert.Equal(t, "ab cd", ltr.String())
	assert.Equal(t, int32(0), fromLTR)
	assert.Equal(t, "cd ab", rtl.String(), "a run shown right to left reads its text backwards")
	assert.Equal(t, int32(3), fromRTL)
}

func TestALineOfEvenLevelsAloneKeepsItsPiecesAndOrder(t *testing.T) {
	c := &inlineContent{reorders: true}
	even := []piece{{kind: word, level: 0}, {kind: word, level: 2}, {kind: word, level: 0}}
	mixed := []piece{{kind: word, level: 0}, {kind: word, level: 1}, {kind: word, level: 1}}

	shown, order := c.visual(even)
	reordered, mixedOrder := c.visual(mixed)

	assert.Same(t, &even[0], &shown[0], "nothing moves: the content's own pieces")
	assert.Nil(t, order)
	assert.NotSame(t, &mixed[0], &reordered[0])
	assert.Equal(t, []int{0, 2, 1}, mixedOrder, "the odd run shown reversed")
}
