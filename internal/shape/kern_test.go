package shape_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"

	"github.com/lantervale/ember/internal/fontfile"
	"github.com/lantervale/ember/internal/shape"
	"github.com/lantervale/ember/internal/shape/kerntest"
)

func TestAKernTableOfEitherVersionKernsItsPairs(t *testing.T) {
	src, err := fontfile.Parse(goregular.TTF)
	require.NoError(t, err)
	var buf sfnt.Buffer
	glyph := func(r rune) uint16 {
		g, glyphErr := src.GlyphIndex(&buf, r)
		require.NoError(t, glyphErr)
		return uint16(g)
	}
	pairs := []kerntest.Pair{
		{Left: glyph('T'), Right: glyph('e'), Value: -150},
		{Left: glyph('A'), Right: glyph('V'), Value: -81},
	}
	latn := shape.MakeTag("latn")
	plain := shape.Parse(src, goregular.TTF).Plan(latn, "").Shape(run(t, src, "TeAVeT"))

	tables := map[string][]byte{
		"version 0":   kerntest.Microsoft(pairs),
		"version 1.0": kerntest.Apple(pairs),
	}

	for name, table := range tables {
		p := shape.Parse(src, kerntest.With(goregular.TTF, table)).Plan(latn, "")
		assert.True(t, p.KernTable(), "%s: the font kerns by its table", name)
		got := p.Shape(run(t, src, "TeAVeT"))
		require.Len(t, got, 6)
		// HarfBuzz splits a pair's kerning: half the left glyph's advance, the rest the right
		// one's, drawn that much back, so an element's edge between them takes half of it
		assert.Equal(t, plain[0].Advance-75, got[0].Advance, "%s: T before e", name)
		assert.Equal(t, plain[1].Advance-75, got[1].Advance, "%s: e after T", name)
		assert.Equal(t, int32(-75), got[1].XOffset, "%s: e drawn back", name)
		assert.Equal(t, plain[2].Advance-41, got[2].Advance, "%s: A before V, the odd unit its", name)
		assert.Equal(t, plain[3].Advance-40, got[3].Advance, "%s: V after A", name)
		assert.Equal(t, int32(-40), got[3].XOffset, "%s: V drawn back", name)
		for _, i := range []int{4, 5} {
			assert.Equal(t, plain[i].Advance, got[i].Advance, "%s: no pair at %d", name, i)
			assert.Zero(t, got[i].XOffset, "%s: no pair at %d", name, i)
		}
	}
}

// TestATableOfMorePairsThanItsLengthCanSayKernsThemAll has 11,000 pairs, whose bytes are more than two
// bytes count, and the pair that the text has last.
func TestATableOfMorePairsThanItsLengthCanSayKernsThemAll(t *testing.T) {
	src, err := fontfile.Parse(goregular.TTF)
	require.NoError(t, err)
	var buf sfnt.Buffer
	left, err := src.GlyphIndex(&buf, 'T')
	require.NoError(t, err)
	right, err := src.GlyphIndex(&buf, 'e')
	require.NoError(t, err)

	var pairs []kerntest.Pair
	for i := range 11000 {
		pairs = append(pairs, kerntest.Pair{Left: uint16(20000 + i), Right: 1, Value: -10})
	}
	pairs = append(pairs, kerntest.Pair{Left: uint16(left), Right: uint16(right), Value: -150})
	latn := shape.MakeTag("latn")
	plain := shape.Parse(src, goregular.TTF).Plan(latn, "").Shape(run(t, src, "Te"))

	font := kerntest.With(goregular.TTF, kerntest.Microsoft(pairs))
	got := shape.Parse(src, font).Plan(latn, "").Shape(run(t, src, "Te"))

	assert.Equal(t, plain[0].Advance-75, got[0].Advance)
	assert.Equal(t, plain[1].Advance-75, got[1].Advance)
}

func TestAPairWrittenTwiceInASubtableIsKernedOnce(t *testing.T) {
	src, err := fontfile.Parse(goregular.TTF)
	require.NoError(t, err)
	text := run(t, src, "v.")
	pair := kerntest.Pair{Left: text[0].ID, Right: text[1].ID, Value: -270}
	twice := []kerntest.Pair{pair, pair}
	once := []kerntest.Pair{pair}
	latn := shape.MakeTag("latn")

	for _, c := range []struct {
		name  string
		table []byte
		want  int32
	}{
		{"version 0, twice in a subtable", kerntest.Microsoft(twice), -270},
		{"version 1.0, twice in a subtable", kerntest.Apple(twice), -270},
		{"version 0, in two subtables", kerntest.Microsoft(once, once), -540},
		{"version 1.0, in two subtables", kerntest.Apple(once, once), -540},
	} {
		font := shape.Parse(src, kerntest.With(goregular.TTF, c.table))
		got := font.Plan(latn, "").Shape(run(t, src, "v."))
		require.Len(t, got, 2)
		assert.Equal(t, c.want/2, got[1].XOffset, c.name)
	}
}

func TestTheTimesOfAMacIsKernedAsHarfBuzzKernsIt(t *testing.T) {
	const path = "/System/Library/Fonts/Times.ttc"
	file, err := os.ReadFile(path)
	if err != nil {
		t.Skip("no Times on this machine")
	}
	faces, err := sfnt.ParseCollection(file)
	require.NoError(t, err)
	times, err := faces.Font(0)
	require.NoError(t, err)
	src := &fontfile.Font{Font: times}

	forwards := shape.ParseFont(src, file, 0).Plan(shape.MakeTag("latn"), "")
	backwards := forwards.Backwards()
	assert.Same(t, backwards, forwards.Backwards(), "made once")

	// What hb-shape --font-size=2048 --script=latn --direction=… prints of it.
	for _, c := range []struct {
		name string
		text string
		plan *shape.Plan
		rtl  bool
		want string
	}{
		{"left to right", "Te T\u0301e A\u200dV", forwards, false,
			"[gid55=0+1179|gid72=1@-71,0+838|gid3=2+494|gid55=3@-18,0+1161|gid366=3@-898,545+0|" +
				"gid72=5@-71,0+838|gid3=6+456|gid36=7@-56,0+1291|gid3=7+0|gid57=9@-132,0+1347]"},
		{"right to left", "Te Te AV", backwards, true, "[gid57=7+1347|gid36=6@-132,0+1291|gid3=5@-56,0+456|gid72=4+909|" +
			"gid55=3+1233|gid3=2@-18,0+494|gid72=1+909|gid55=0+1251]"},
	} {
		got := hb(c.plan.Shape(run(t, src, c.text)), c.rtl)
		assert.Equal(t, c.want, got, c.name)
	}
}
