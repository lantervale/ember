package fonts

import (
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/internal/computed"
)

// byGeneric has the platform fall back by the generic family behind a named one, or not, for the test.
func byGeneric(t *testing.T, on bool) {
	t.Helper()
	was := classesByGeneric
	classesByGeneric = on
	t.Cleanup(func() { classesByGeneric = was })
}

// windowsNames are the families of Windows for r, the first of them as many as wanted.
func windowsNames(r rune, loc locale, class fallbackClass, wanted int) []string {
	var names []string
	for _, family := range preferredWindows(r, loc, class) {
		names = append(names, family.name)
	}

	return names[:min(wanted, len(names))]
}

func TestWindowsAsksTheFontsOfTheLanguageThenThoseOfTheScript(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		r     rune
		loc   locale
		class fallbackClass
		want  []string
	}{
		{'ب', localeNone, classSans, []string{"Arial", "Times New Roman", "Tahoma"}},
		{'ب', localeNone, classSerif, []string{"Times New Roman", "Times New Roman", "Tahoma"}},
		{'ب', localeNone, classMono, []string{"Consolas", "Times New Roman", "Courier New"}},
		{'ب', localeNone, classNamedAlone, []string{"Times New Roman", "Tahoma"}},
		{'ก', localeJa, classSans, []string{"Yu Gothic", "Yu Gothic", "Tahoma"}},
		{'漢', localeZhHans, classSerif, []string{"SimSun", "Microsoft YaHei"}},
		{'漢', localeZhHant, classMono, []string{"MingLiU", "Microsoft JhengHei"}},
		{'漢', localeKo, classNamedAlone, []string{"Malgun Gothic", "Noto Sans KR"}},
		{'क', localeNone, classNamedAlone, []string{"Times New Roman", "Nirmala UI"}},
		{'ᚠ', localeNone, classNamedAlone, []string{"Times New Roman", "Segoe UI Historic"}},
		{'∀', localeNone, classNamedAlone, []string{"Times New Roman", "Cambria Math", "Segoe UI Symbol"}},
		{'⤴', localeNone, classNamedAlone, []string{"Times New Roman", "Segoe UI Symbol"}},
		{'㈱', localeNone, classNamedAlone, []string{"Times New Roman", "Lucida Sans Unicode", "MS PGothic"}},
		{'✓', localeNone, classNamedAlone, []string{"Times New Roman", "Segoe UI Symbol"}},
		{'▶', localeNone, classNamedAlone, []string{"Times New Roman", "Segoe UI Symbol"}},
		{'😀', localeJa, classSans, []string{"Segoe UI Emoji"}},
		{'⌛', localeNone, classSans, []string{"Segoe UI Emoji"}},
		{'𠮷', localeJa, classSans, []string{"Yu Gothic", "Yu Gothic", "SimSun-ExtB"}},
		{'𰀀', localeNone, classNamedAlone, []string{"Times New Roman", "SimSun-ExtG"}},
		{'ー', localeNone, classNamedAlone, []string{"Times New Roman", "Noto Sans JP"}},
		{'。', localeNone, classNamedAlone, []string{"Times New Roman", "Noto Sans SC"}},
		{'｡', localeNone, classNamedAlone, []string{"Times New Roman", "Lucida Sans Unicode", "MS PGothic"}},
	} {
		assert.Equal(t, c.want, windowsNames(c.r, c.loc, c.class, len(c.want)), "%c in %d, class %d", c.r, c.loc, c.class)
	}
}

func TestNoScriptOfWindowsIsInTwoRowsOfItsTable(t *testing.T) {
	t.Parallel()
	rows := map[*unicode.RangeTable]int{}
	for at, row := range windowsByScript {
		require.NotEmpty(t, row.families)
		for _, script := range row.scripts {
			first, twice := rows[script]
			assert.False(t, twice, "rows %d and %d", first, at)
			rows[script] = at
		}
	}
}

func TestOnWindowsTheGenericFamilyBehindANamedOneSaysTheClass(t *testing.T) {
	byGeneric(t, true)
	s := fallbackSet(t, true)
	require.NoError(t, s.Add("Georgia", 400, false, goregular.TTF))
	in := func(families ...string) fallbackClass {
		return s.contextOf(computed.Font{Family: families, Size: 20, Weight: 400}).class
	}

	assert.Equal(t, classNamedAlone, in("Georgia"))
	assert.Equal(t, classNamedAlone, in("Georgia", `"serif"`))
	assert.Equal(t, classSans, in("Georgia", "nope", "sans-serif", "serif"))
	assert.Equal(t, classSerif, in("Go", "serif"))
	assert.Equal(t, classMono, in("Go", "monospace"))
	assert.Equal(t, classNamedAlone, in("system-ui"))
	assert.Equal(t, classSans, in("system-ui", "sans-serif"))
	assert.Equal(t, classNamedAlone, in("nope"))
}
