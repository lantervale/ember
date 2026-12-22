package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTheTextRoundAFragmentIsFiveCharactersEachSideAcrossRunsWhereLettersJoin(t *testing.T) {
	c := &inlineContent{runs: []*textRun{
		{text: "سلام "},
		{atomic: &atomicInline{}},
		{text: "كتاب"},
		{text: "ين"},
	}}

	before, after := c.around(2, 1, 3)
	atStart, atEnd := c.around(0, 0, 3)
	past, _ := c.around(2, 9, 9)

	assert.Equal(t, "ام \uFFFCك", before, "the characters before, an atomic inline as an object replacement")
	assert.Equal(t, "بين", after)
	assert.Equal(t, "", atStart)
	assert.Equal(t, "م \uFFFCكت", atEnd, "the text after, across an atomic inline, while the letter before it joins")
	assert.Equal(t, "\uFFFCكتاب", past, "a character past the run's end reads from its end")
}

func TestTheTextRoundAFragmentOfLettersThatJoinNothingIsNothingAndCostsNoAllocation(t *testing.T) {
	c := &inlineContent{runs: []*textRun{
		{text: "héllo "},
		{atomic: &atomicInline{}},
		{text: "wörld"},
		{text: "éa"},
	}}
	var before, after string

	allocs := testing.AllocsPerRun(100, func() { before, after = c.around(2, 1, 3) })

	assert.Equal(t, "", before, "Latin letters join nothing: shaping reads nothing round them")
	assert.Equal(t, "", after)
	assert.Zero(t, allocs)
}

func TestTheTextBesideAFragmentIsReadFromThePiecesWithoutCopyingThem(t *testing.T) {
	pieces := []piece{
		{kind: word, text: "longer\u00adword", whole: 1},
		{kind: gap, text: " ", whole: 1},
		{kind: word, text: "cut", whole: 1},
		{kind: breakHere, whole: 1},
		{kind: word, text: "here", whole: 1},
		{kind: edge},
		{kind: word, text: "apart", whole: 2},
		{kind: atomic},
	}
	var lead, before, trail, after string

	allocs := testing.AllocsPerRun(100, func() {
		lead, before = beside(pieces, 2, -1, 1)
		trail, after = beside(pieces, 2, 1, 1)
	})

	assert.Equal(t, "word ", lead, "the five characters shaped as one with the piece, the soft hyphen unshown")
	assert.Equal(t, "onger", before, "then the text beyond them, up to five")
	assert.Equal(t, "here", trail)
	assert.Equal(t, "apart", after, "the text of another shaping, then an object replacement, up to five")
	assert.LessOrEqual(t, allocs, 4.0, "the strings handed back and nothing else")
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
