package fontconfig_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/fontconfig"
)

func TestTheFontsOfTheMachineAreListedOnceEach(t *testing.T) {
	if !fontconfig.Installed() {
		assert.Empty(t, fontconfig.Sorted("en"))
		t.Skip("no font library here")
	}

	for _, lang := range []string{"", "en", "ja", "ar", "no language"} {
		seen := map[fontconfig.Font]bool{}
		for _, font := range fontconfig.Sorted(lang) {
			assert.True(t, filepath.IsAbs(font.Path), font.Path)
			assert.False(t, seen[font], "%v twice in %q", font, lang)
			seen[font] = true
		}
	}
}

func TestAGenericFamilyHasAFontOfTheMachine(t *testing.T) {
	font, ok := fontconfig.Match("monospace", "en")
	if len(fontconfig.Sorted("en")) == 0 {
		assert.False(t, ok)
		t.Skip("no font library here, or no font")
	}

	assert.True(t, ok)
	assert.True(t, filepath.IsAbs(font.Path), font.Path)
}

func TestTheLibraryIsAskedFromSeveralPlacesAtOnce(t *testing.T) {
	t.Parallel()
	want := fontconfig.Sorted("ja")
	for range 4 {
		t.Run("asked", func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, want, fontconfig.Sorted("ja"))
		})
	}
}
