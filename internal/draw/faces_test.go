package draw //nolint:testpackage // white-box: reaches draw's unexported state

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAFaceDrawsOnlyTheCharactersOfItsRanges(t *testing.T) {
	latin := Bold.Only([]Range{{'a', 'z'}})
	f := latin.With([]*Face{Regular}, nil).Size(16)
	if g := f.glyph('b'); g.face != 0 {
		t.Errorf("b is drawn by face %d, want the ranged face", g.face)
	}
	if g := f.glyph('B'); g.face != 1 {
		t.Errorf("B, outside the ranges, is drawn by face %d, want the fallback", g.face)
	}
	if !latin.With([]*Face{Regular}, nil).Draws("aB") || latin.Draws("B") {
		t.Error("Draws: a face draws a character outside its ranges, or its fallback does not")
	}
}

func TestACharacterOnItsWayDrawsAsNothing(t *testing.T) {
	const icon = ''
	if g := Regular.Size(16).glyph(icon); g.advance == 0 {
		t.Fatal("a character no face has takes no room: it shows as '?'")
	}
	g := Regular.Blank([]Range{{0xe000, 0xf8ff}}).Size(16).glyph(icon)
	if g.advance != 0 || !g.rect.Empty() {
		t.Errorf("a character on its way takes %v of room and draws %v", g.advance, g.rect)
	}
	if other := Regular.Blank([]Range{{0xe000, 0xf8ff}}).Size(16).glyph('一'); other.advance == 0 {
		t.Error("a character outside the ranges on their way shows as nothing")
	}
}

// Layout measures a character no face has as the face's own missing glyph, glyph 0: the
// "?" standing for it takes that room, or the text after it would be drawn elsewhere
// than layout has it.
func TestACharacterNoFaceHasTakesTheRoomOfTheMissingGlyph(t *testing.T) {
	const lacked = "二"
	f := Regular.Size(16)
	missing := f.advance(0, 0)
	question := f.Measure("?").X
	require.NotEqual(t, missing, question, "Go's missing glyph and its question mark differ")

	assert.Equal(t, missing, f.Measure(lacked).X)
	assert.Equal(t, missing+f.Measure("a").X, f.Measure(lacked+"a").X)
	assert.Equal(t, 2*missing, f.Measure("\uFEDF\u200C\uFE8E").X, "where the face's layout shapes the run too")
	assert.Equal(t, question, f.Measure("?").X, "a question mark written keeps its own")
}

func TestAFaceKernedByGPOSDrawsItsPairsCloser(t *testing.T) {
	data, err := os.ReadFile("testdata/go-kerned.ttf")
	if err != nil {
		t.Fatal(err)
	}
	face, err := ParseFace("kerned", data)
	if err != nil {
		t.Fatal(err)
	}
	f := face.Size(20)
	a, v, b := f.Measure("A").X, f.Measure("V").X, f.Measure("B").X
	if got := f.Measure("AB").X; got != a+b {
		t.Errorf("AB is %v wide, want %v: the pair has no kerning", got, a+b)
	}
	// 200 units of 2048 closer, at 20 px.
	if got, want := f.Measure("AV").X, a+v-200.0/2048*20; got < want-0.01 || got > want+0.01 {
		t.Errorf("AV is %v wide, want %v: a pair GPOS does not hold must not hide the one it does", got, want)
	}
}

// HarfBuzz stands an em of nothing for an ideographic space a face lacks, as for an em
// space. Chrome has it drawn by another of the machine's faces, whose line is taller.
func TestAnIdeographicSpaceNoFaceHasIsAnEmOfNothing(t *testing.T) {
	const size = 16
	f := Regular.Size(size)

	g := f.glyph('\u3000')

	assert.InDelta(t, size, g.advance, 0.001)
	assert.True(t, g.rect.Empty(), "it draws %v", g.rect)
}
