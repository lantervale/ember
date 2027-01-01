package fonts

import (
	"os"
	"path/filepath"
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
	idx.orderedBy(func(lang string) []fontconfig.Font { return sorted(path, lang) }, found)
	s := Builtin()
	s.SetSystemFallback(true)
	s.SetInstalled(idx)
	s.Await()

	return s
}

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
	idx.orderedBy(func(string) []fontconfig.Font { return []fontconfig.Font{{Path: regular}} }, found)
	s := Builtin()
	s.SetInstalled(idx)
	s.Await()
	idx.order.in("")
	idx.order.await()
	sorted, done := idx.order.in("")
	require.True(t, done)

	assert.Equal(t, 400, s.firstSorted(sorted, 'a', fallbackContext{}).Weight)
	assert.Greater(t, s.firstSorted(sorted, 'a', fallbackContext{bold: true}).Weight, 400)
}
