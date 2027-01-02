package fonts

import (
	"os"
	"path/filepath"
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/internal/colourfont/colourtest"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/shape"
)

// withPictures is a set of a machine whose font Struck has pictures for its letters, beside Ja and Ar, whose
// letters are outlines.
func withPictures(t *testing.T) *Set {
	t.Helper()
	onPlatform(t)
	dir := t.TempDir()
	write := func(name string, ttf []byte) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), ttf, 0o644))
	}
	write("struck.ttf", colourtest.Sbix(true))
	write("ja.ttf", renamed(t, shapeTestdata+"go-han.ttf", "Ja"))
	write("ar.ttf", renamed(t, shapeTestdata+"go-arabic.ttf", "Ar"))

	s := Builtin()
	s.SetSystemFallback(true)
	s.SetInstalled(Scan(dir))
	s.Await()

	return s
}

func inList(families ...string) computed.Font {
	return computed.Font{Family: families, Size: 20, Weight: 400}
}

// drawnBy is the family of the machine that draws r where no font of f's first family has it.
func drawnBy(s *Set, f computed.Font, r rune) string {
	face, _ := s.systemGlyph(f, r)
	if face == nil {
		return ""
	}

	return face.Family
}

func TestACharacterIsLookedForInEveryFontOfItsList(t *testing.T) {
	s := withPictures(t)

	assert.Equal(t, "Struck", drawnBy(s, inList("Ja", "nope", "struck"), 'A'), "a font of pictures that the list names")
	assert.Equal(t, "Ar", drawnBy(s, inList("Ja", "Ar", "Struck"), 'A'), "the first that has it")
	assert.Equal(t, "Ar", drawnBy(s, inList("Ja"), 'A'), "no font of pictures where the list names none")
	assert.Equal(t, "Ja", drawnBy(s, inList("Struck", "Ja"), 'A'), "Struck is the font of the text")
}

func TestListsThatNameOtherFontsFallBackApart(t *testing.T) {
	s := withPictures(t)
	named, plain := inList("Ja", "Struck"), inList("Ja")
	drawnBy(s, named, 'A')
	drawnBy(s, plain, 'A')

	require.Len(t, s.SystemFaces(named), 1)
	assert.Equal(t, "Struck", s.SystemFaces(named)[0].Face.Family)
	require.Len(t, s.SystemFaces(plain), 1)
	assert.Equal(t, "Ar", s.SystemFaces(plain)[0].Face.Family)
	assert.NotEqual(t, s.FallbackContext(named), s.FallbackContext(plain))
}

func TestAnEmojiIsInTheMachinesFontOfThem(t *testing.T) {
	emoji, families := drawnAsEmoji, emojiFamilies
	t.Cleanup(func() { drawnAsEmoji, emojiFamilies = emoji, families })
	drawnAsEmoji, emojiFamilies = ranges('A', 'A'), []string{"nope", "Struck"}
	s := withPictures(t)

	assert.Equal(t, "Struck", drawnBy(s, inList("Ja"), 'A'))
	assert.Equal(t, "Struck", drawnBy(s, inList("Ja", "Ar"), 'A'), "before the other fonts of the list")
	assert.Equal(t, "Ar", drawnBy(s, inList("Ja"), 'B'), "B is no emoji")
}

// TestAFontOfPicturesWithoutOutlinesIsAMachinesToo has the emoji of Linux, whose font has no outline at all.
func TestAFontOfPicturesWithoutOutlinesIsAMachinesToo(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "emoji.ttf"), colourtest.CBDT(false), 0o600))
	idx := Scan(dir)
	require.True(t, idx.Has("Bitmapped"))
	s := Builtin()
	s.SetInstalled(idx)
	bitmapped := computed.Font{Family: []string{"Bitmapped"}, Size: 20, Weight: 400}

	assert.Equal(t, "Bitmapped", s.Face(bitmapped).Family)
	assert.Empty(t, s.Warnings())
	assert.Positive(t, s.Advance(bitmapped, "A"))
}

func TestASignIsNotInTheFontOfTheEmojiBesideIt(t *testing.T) {
	emoji, families := drawnAsEmoji, emojiFamilies
	t.Cleanup(func() { drawnAsEmoji, emojiFamilies = emoji, families })
	drawnAsEmoji, emojiFamilies = ranges('A', 'A'), []string{"Struck"}
	s := withPictures(t)

	assert.Equal(t, "Struck", drawnBy(s, inList("Ja"), 'A'))
	assert.Equal(t, "Ar", drawnBy(s, inList("Ja"), '+'), "a sign of no script, which Struck has too")
}

func TestWhatNoOtherFontHasIsInTheFontOfEmoji(t *testing.T) {
	families := emojiFamilies
	t.Cleanup(func() { emojiFamilies = families })
	emojiFamilies = []string{"Struck"}
	s := withPictures(t)
	onlyStruck := '■'
	for _, family := range []string{"Ja", "Ar"} {
		face := s.installed.family(family).faces[0]
		require.False(t, face.coverage().has(onlyStruck), "%s has it", family)
	}

	assert.Equal(t, "Struck", drawnBy(s, inList("Ja"), onlyStruck))
}

func TestASelectorOrATonePutsAClusterInTheFontOfEmoji(t *testing.T) {
	families := emojiFamilies
	t.Cleanup(func() { emojiFamilies = families })
	emojiFamilies = []string{"Struck"}
	s := withPictures(t)
	f := inList("Go")
	plain := s.Advance(f, "A")

	assert.InDelta(t, f.Size, s.Advance(f, "A\ufe0f"), 0.01, "an em, as Struck has it")
	assert.InDelta(t, 2*plain+f.Size, s.Advance(f, "AA\ufe0fA"), 0.01, "the others stay in the font of the text")
	assert.InDelta(t, plain, s.Advance(f, "A\ufe0e"), 0.01, "the selector of text")

	faces := s.SystemFaces(f)
	require.Len(t, faces, 1)
	assert.Equal(t, "Struck", faces[0].Face.Family)
	assert.Equal(t, []Range{{Lo: shape.TheMachinesEmoji, Hi: shape.TheMachinesEmoji}}, faces[0].Ranges, "and not for A")
}

// TestAPagesFontOfPicturesDrawsWhatASelectorMakesAnEmoji is Chrome 159's: the first font of the list that has
// pictures and the whole cluster, whatever its unicode-range says of the selector, and the machine's after it.
func TestAPagesFontOfPicturesDrawsWhatASelectorMakesAnEmoji(t *testing.T) {
	families := emojiFamilies
	t.Cleanup(func() { emojiFamilies = families })
	emojiFamilies = []string{"Struck"}
	of := func(family string, ranges ...Range) Descriptors {
		return Descriptors{Family: family, Weight: 400, WeightMax: 400, Stretch: 100, StretchMax: 100, Ranges: ranges}
	}
	s := withPictures(t)
	outlines := loaded(t, s, of("Outlines"), goregular.TTF)
	pictures := loaded(t, s, of("Pictures"), colourtest.CBDT(true))
	ranged := loaded(t, s, of("Ranged", Range{Lo: 'A', Hi: 'A'}, Range{Lo: 0xFE0F, Hi: 0xFE0F}), colourtest.CBDT(true))
	asked := func(text string, families ...string) *Face {
		face, _ := s.asked(inList(families...), text, 0, 'A')

		return face
	}

	assert.Same(t, pictures, asked("A\ufe0f", "Outlines", "Pictures"), "outlines are passed over")
	assert.Same(t, ranged, asked("A\ufe0f", "Outlines", "Ranged", "Pictures"))
	assert.Equal(t, "Struck", asked("A\ufe0f", "Outlines").Family, "the machine's, where the page has none")
	assert.Equal(t, "Struck", asked("A\ufe0f\u20e3", "Pictures").Family, "Pictures has no frame of a keycap")
	assert.Nil(t, asked("A", "Pictures"))
	assert.NotNil(t, outlines)
}

func TestWhatASelectorMakesAnEmojiAsksForThePagesFont(t *testing.T) {
	s := withPictures(t)
	file := &File{}
	s.AddFace(Descriptors{Family: "Late", Weight: 400, WeightMax: 400, Stretch: 100, StretchMax: 100}, file)

	face, _ := s.asked(inList("Late"), "A\ufe0f", 0, 'A')

	assert.Nil(t, face, "until it has come")
	assert.Equal(t, []*File{file}, s.Wanted())
}

func TestATextHasItsSignsAsItsFontVariantEmojiSays(t *testing.T) {
	s := withPictures(t)
	plain := inList("Ja", "Struck")
	pictured, outlined := plain, plain
	pictured.Emoji, outlined.Emoji = computed.PictureEmoji, computed.TextEmoji

	face, end := s.asked(pictured, "1", 0, '1')
	require.NotNil(t, face)
	assert.Equal(t, "Struck", face.Family, "the font of pictures, for a digit too")
	assert.Equal(t, 1, end)

	for name, f := range map[string]computed.Font{"normal": plain, "text": outlined} {
		face, _ = s.asked(f, "1", 0, '1')
		assert.Nil(t, face, name)
	}
	assert.NotEqual(t, s.contextOf(plain), s.contextOf(pictured), "each has faces of its own")
	assert.NotEqual(t, keyOf(plain), keyOf(pictured))
}

// Drawing asks for a picture of the set's own for no character of one byte, whatever font-variant-emoji says.
func TestADigitIsNoPictureOfTheSetsOwn(t *testing.T) {
	t.Parallel()
	s := Builtin()
	s.SetEmoji(func(string) bool { return true })
	plain := inList("Go")
	pictured := plain
	pictured.Emoji = computed.PictureEmoji

	assert.InDelta(t, s.Advance(plain, "1"), s.Advance(pictured, "1"), 0)
	assert.InDelta(t, pictured.Size, s.Advance(pictured, "☺"), 0, "a sign of more bytes is")
}

func TestTheEmojiThatNoSelectorAsksFor(t *testing.T) {
	t.Parallel()
	for _, r := range "🌐😀✨⌛👍🏽👨🏴🇪🀄" {
		assert.True(t, unicode.Is(drawnAsEmoji, r), "%c", r)
	}
	for _, r := range "1#❤☺™©✓☀☎▶🏳✌aé漢" {
		assert.False(t, unicode.Is(drawnAsEmoji, r), "%c", r)
	}
}
