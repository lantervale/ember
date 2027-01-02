package fonts

import (
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/fontconfig"
)

// sortedMachine is a set on a machine of two fonts with Arabic, Fa and Sb, by the names of their files,
// whose library sorts them as sorted says.
func sortedMachine(t *testing.T, sorted func(path func(string) fontconfig.Font, lang string) []fontconfig.Font) *Set {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"Fa", "Sb"} {
		font := renamed(t, shapeTestdata+"go-arabic.ttf", name)
		require.NoError(t, os.WriteFile(filepath.Join(dir, name+".ttf"), font, 0o600))
	}
	path := func(name string) fontconfig.Font {
		return fontconfig.Font{Path: filepath.Join(dir, name+".ttf")}
	}

	idx, found := scan([]string{dir})
	idx.orderedBy(fontLibrary{
		sorted: func(lang string) []fontconfig.Font { return sorted(path, lang) },
		match:  noMatch,
	}, found)
	s := Builtin()
	s.SetSystemFallback(true)
	s.SetInstalled(idx)
	s.Await()

	return s
}

func noMatch(string, string) (fontconfig.Font, bool) { return fontconfig.Font{}, false }

func familyIn(s *Set, lang string, r rune) string {
	f := computed.Font{Family: []string{"Go"}, Size: 16, Weight: 400, Lang: lang}
	face, _ := s.systemGlyph(f, r)
	if face == nil {
		return ""
	}

	return face.Family
}

func TestALetterIsInTheFirstFontOfTheLibrarysOrderForItsLanguage(t *testing.T) {
	asked := make(chan string, 8)
	s := sortedMachine(t, func(path func(string) fontconfig.Font, lang string) []fontconfig.Font {
		asked <- lang
		unknown := fontconfig.Font{Path: "/nowhere.ttf"}
		if lang == "fa" {
			return []fontconfig.Font{unknown, path("Sb"), path("Fa")}
		}

		return []fontconfig.Font{path("Fa"), path("Sb")}
	})

	assert.Empty(t, familyIn(s, "fa", 'ب'), "the library is asked off the frame")
	s.Await()
	require.True(t, s.Land(), "what waited is measured again")

	assert.Equal(t, "Sb", familyIn(s, "fa", 'ب'))
	assert.Equal(t, "Sb", familyIn(s, "fa", 'ت'))
	familyIn(s, "ar", 'ب')
	s.Await()
	s.Land()
	assert.Equal(t, "Fa", familyIn(s, "ar", 'ب'), "each language has its own order")
	assert.Len(t, asked, 2, "once for each language")
}

func TestALetterThatTheLibraryNamesNoFontForIsLookedForInEveryFont(t *testing.T) {
	s := sortedMachine(t, func(func(string) fontconfig.Font, string) []fontconfig.Font { return nil })
	familyIn(s, "ar", 'ب')
	s.Await()
	s.Land()

	assert.Equal(t, "Fa", familyIn(s, "ar", 'ب'))
}

func TestBoldTextIsInTheBoldFontOfTheFamilyTheLibraryNames(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, font []byte) string {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, font, 0o600))

		return path
	}
	regular := write("regular.ttf", goregular.TTF)
	write("bold.ttf", gobold.TTF)
	idx, found := scan([]string{dir})
	only := func(string) []fontconfig.Font { return []fontconfig.Font{{Path: regular}} }
	idx.orderedBy(fontLibrary{sorted: only, match: noMatch}, found)
	s := Builtin()
	s.SetInstalled(idx)
	s.Await()
	sorted := idx.order.in("")
	<-sorted.done

	assert.Equal(t, 400, s.inLibrarysOrder(sorted, 'a', fallbackContext{}).Weight)
	assert.Greater(t, s.inLibrarysOrder(sorted, 'a', fallbackContext{bold: true}).Weight, 400)
}

func TestTheFontBehindTheGenericFamilyComesBeforeTheLibrarysOrder(t *testing.T) {
	s := sortedMachine(t, func(path func(string) fontconfig.Font, _ string) []fontconfig.Font {
		return []fontconfig.Font{path("Fa"), path("Sb")}
	})
	second := s.installed.family("Sb").faces[0]
	s.installed.order.library.match = func(family, _ string) (fontconfig.Font, bool) {
		return fontconfig.Font{Path: second.path}, family == timesNewRoman
	}
	order := s.installed.order.in("ar")
	<-order.done
	in := func(class fallbackClass) string {
		return s.inLibrarysOrder(order, 'ب', fallbackContext{class: class, lang: "ar"}).Family
	}

	assert.Equal(t, "Sb", in(classSerif))
	assert.Equal(t, "Sb", in(classSans), "the standard font, where the sans-serif has none")
	assert.Equal(t, "Sb", in(classNamedAlone))
	s.installed.families["noto serif cjk jp"] = s.installed.family("Fa")
	order = s.installed.order.in("ja")
	<-order.done
	assert.Equal(t, "Fa", in(classSerif), "the font that Chrome names for the language")
	assert.Equal(t, "Sb", in(classSans), "and another where the machine lacks that")
}

func TestAFamilyThatTheMachineLacksIsDrawnInItsTwin(t *testing.T) {
	dir := t.TempDir()
	font := renamed(t, shapeTestdata+"go-arabic.ttf", "Ti")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "twin.ttf"), font, 0o600))
	idx, found := scan([]string{dir})
	twin := idx.family("Ti")
	idx.families["liberation sans"] = twin
	in := func(name string) string {
		s := Builtin()
		s.SetInstalled(idx)

		return s.Face(computed.Font{Family: []string{name}, Size: 16, Weight: 400}).Family
	}

	assert.Equal(t, "Go", in("Helvetica"), "no library, no twin")
	idx.orderedBy(fontLibrary{sorted: func(string) []fontconfig.Font { return nil }, match: noMatch}, found)

	assert.Equal(t, "Ti", in("Helvetica"))
	assert.Equal(t, "Ti", in("arial"))
	assert.Equal(t, "Go", in("Times"), "the machine has no twin of it")
	assert.Equal(t, "Go", in("Georgia"))
}

func TestTheLibraryIsAskedForOneLanguageAfterTheOtherAndEachLandsAlone(t *testing.T) {
	var asking, most atomic.Int32
	answer := make(chan struct{})
	s := sortedMachine(t, func(path func(string) fontconfig.Font, _ string) []fontconfig.Font {
		most.Store(max(most.Load(), asking.Add(1)))
		defer asking.Add(-1)
		<-answer

		return []fontconfig.Font{path("Sb")}
	})
	woken := make(chan struct{}, 300)
	s.SetWake(func() { woken <- struct{}{} })
	languages := make([]string, 300)
	for i := range languages {
		languages[i] = fmt.Sprintf("x-%d", i)
		assert.Empty(t, familyIn(s, languages[i], 'ب'))
		assert.Empty(t, familyIn(s, languages[i], 'ت'))
	}

	answer <- struct{}{}
	<-woken
	require.True(t, s.Land(), "the first lands while the others wait")
	assert.False(t, s.Land())
	assert.Equal(t, "Sb", familyIn(s, languages[0], 'ب'))
	assert.Empty(t, familyIn(s, languages[1], 'ب'))

	close(answer)
	for range languages[1:] {
		<-woken
	}
	require.True(t, s.Land())
	assert.Equal(t, "Sb", familyIn(s, languages[299], 'ب'))
	assert.Equal(t, int32(1), most.Load(), "one call at a time")
	assert.Empty(t, woken, "a frame is asked for once for each language, not for each letter")
}

func TestAMachineWhoseFontsNoTextAsksForReadsNoneOfThem(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "regular.ttf"), goregular.TTF, 0o600))
	idx, found := scan([]string{dir})

	idx.orderedBy(fontLibrary{sorted: func(string) []fontconfig.Font { return nil }, match: noMatch}, found)
	assert.Nil(t, idx.coverDone)

	<-idx.order.in("en").done
	assert.NotNil(t, idx.coverDone)
}
