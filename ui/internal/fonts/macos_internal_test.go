package fonts

import (
	"runtime"
	"slices"
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/text/unicode/rangetable"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/shape"
)

const systemVersionPlist = `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0">
<dict>
	<key>ProductBuildVersion</key>
	<string>25G83</string>
	<key>ProductName</key>
	<string>macOS</string>
	<key>ProductUserVisibleVersion</key>
	<string>26.6.2</string>
	<key>ProductVersion</key>
	<string>26.6.2</string>
</dict>
</plist>`

func TestTheMacOSVersionIsReadFromItsSystemVersionFile(t *testing.T) {
	assert.Equal(t, "26.6.2", productVersion([]byte(systemVersionPlist)))
	assert.Equal(t, "", productVersion([]byte("<plist/>")), "nothing without the key")
}

func TestKanaWithoutALanguageCascadeToPingFangFromMacOS26_6(t *testing.T) {
	for version, want := range map[string]bool{
		"26.6.2": true,
		"26.6":   true,
		"27.0":   true,
		"26.4.1": false,
		"26.5.9": false,
		"15.7.1": false,
		"":       false,
		"beta":   false,
	} {
		assert.Equal(t, want, kanaCascadeToPingFang(version), "macOS %q", version)
	}
}

func TestTheMacFallbackSendsKanaWithoutALanguageWhereThePlatformDoes(t *testing.T) {
	older := preferredMacOn(false)
	newer := preferredMacOn(true)

	assert.Equal(t, "Hiragino Sans", older(tagKana, false, localeNone, classSans)[0].name)
	assert.Equal(t, "Hiragino Sans", older(tagHani, true, localeNone, classSans)[0].name, "the shared punctuation too")
	assert.Equal(t, "PingFang SC", newer(tagKana, false, localeNone, classSans)[0].name)
	assert.Equal(t, "PingFang SC", newer(tagHani, true, localeNone, classSans)[0].name, "the shared punctuation too")
	assert.Equal(t, "Hiragino Sans GB", newer(tagKana, false, localeNone, classSans)[1].name, "standing for PingFang")

	for _, on := range []func(shape.Tag, bool, locale, fallbackClass) []preferredFamily{
		older,
		newer,
	} {
		inJapanese := on(tagKana, false, localeJa, classSans)
		assert.Equal(t, "Hiragino Kaku Gothic ProN", inJapanese[0].name, "a language keeps its faces")
		assert.Equal(t, "Hiragino Mincho ProN", on(tagKana, false, localeJa, classSerif)[0].name)
		assert.Equal(t, "Hiragino Sans GB", lastOf(on(tagKana, true, localeJa, classSans)), "for what they lack")
		assert.Equal(t, "Hiragino Sans GB", lastOf(on(tagKana, true, localeKo, classSans)))
		assert.Equal(t, "Songti SC", lastOf(on(tagKana, true, localeJa, classSerif)))
		assert.Equal(t, "Songti SC", lastOf(on(tagKana, true, localeKo, classSerif)))
		inChinese := on(tagKana, false, localeZhHant, classSans)
		assert.Equal(t, "Hiragino Sans", inChinese[0].name, "kana in a Chinese page")
	}
}

func lastOf(families []preferredFamily) string {
	return families[len(families)-1].name
}

func TestTheSmallAndVerticalFormsAreSharedPunctuation(t *testing.T) {
	t.Parallel()

	for _, r := range "︐︕︰﹅﹐﹖﹙﹪﹫％" {
		assert.True(t, cjkCommon(r), "%c", r)
	}
	for _, r := range "%(,\uFE0F\uFE20\uFE70" {
		assert.False(t, cjkCommon(r), "%U", r)
	}
}

// The faces are Chrome 158's on macOS 26, by the picture each draws: beside Georgia alone,
// beside Verdana before the generic serif, and beside Georgia before it.
func TestTheMacFallbackKeepsToSerifFacesBesideANamedSerifFamily(t *testing.T) {
	const (
		myungjo  = "AppleMyungjo"
		neo      = "Apple SD Gothic Neo"
		songti   = "Songti SC"
		songtiTC = "Songti TC"
		pingFang = "PingFang SC"
		kaku     = "Hiragino Kaku Gothic ProN"
		mincho   = "Hiragino Mincho ProN"
	)
	on := preferredMacOn(true)
	for _, c := range []struct {
		script                                    shape.Tag
		cjk                                       bool
		loc                                       locale
		georgia, verdanaAndSerif, georgiaAndSerif string
	}{
		{tagHang, false, localeNone, myungjo, neo, myungjo},
		{tagHang, false, localeJa, myungjo, neo, myungjo},
		{tagHang, false, localeZhHans, myungjo, neo, myungjo},
		{tagHang, false, localeKo, neo, myungjo, myungjo},
		{tagHani, false, localeNone, songti, pingFang, songti},
		{tagHani, false, localeJa, kaku, mincho, mincho},
		{tagHani, false, localeKo, neo, myungjo, myungjo},
		{tagHani, false, localeZhHans, pingFang, songti, songti},
		{tagHani, false, localeZhHant, "PingFang TC", songtiTC, songtiTC},
		{tagKana, false, localeNone, songti, pingFang, songti},
		{tagKana, false, localeJa, kaku, mincho, mincho},
		{tagKana, false, localeZhHans, songti, songti, songti},
		{tagKana, false, localeZhHant, songti, songtiTC, songtiTC},
		{0, true, localeNone, songti, pingFang, songti},
		{0, true, localeZhHans, pingFang, songti, songti},
	} {
		first := func(class fallbackClass) string { return on(c.script, c.cjk, c.loc, class)[0].name }
		assert.Equal(t, c.georgia, first(classNamedSerif), "Georgia, %+v", c)
		assert.Equal(t, c.verdanaAndSerif, first(classSansBeforeSerif), "Verdana, serif, %+v", c)
		assert.Equal(t, c.georgiaAndSerif, first(classNamedSerifBeforeSerif), "Georgia, serif, %+v", c)
	}

	coptic := shape.MakeTag("copt")
	assert.Equal(t, "Times New Roman", on(coptic, false, localeNone, classNamedSerif)[0].name)
	assert.Equal(t, "Times New Roman", on(0, false, localeNone, classSerif)[0].name, "a sign of no script")
	assert.Equal(t, "Arial", on(coptic, false, localeNone, classSans)[0].name)
	assert.Empty(t, on(shape.MakeTag("tfng"), false, localeNone, classSans), "its family bears its name")
}

// TestNoScriptOfAMacIsLeftToTheFirstFontByName asks, for each script that more than one family of the
// machine has, that most of its letters are in one that the table or the script's own name says. Han is
// left out: its rarest letters, which are many, are in a few faces alone.
func TestNoScriptOfAMacIsLeftToTheFirstFontByName(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the families are the Mac's")
	}
	idx := ScanSystem().Wait()
	<-idx.coverage()
	families, _ := idx.covered()

	asked := 0
	for name, table := range unicode.Scripts {
		if table == unicode.Common || table == unicode.Inherited || table == unicode.Han {
			continue
		}
		for _, class := range []fallbackClass{classSans, classSerif, classMono} {
			several, said := 0, 0
			for _, r := range lettersOf(table) {
				if countHaving(families, r) < 2 {
					continue
				}
				several++
				if saysOne(idx, r, class) {
					said++
				}
			}
			if several == 0 {
				continue
			}
			asked++
			assert.Greater(t, 2*said, several, "%s, class %d: %d of %d letters", name, class, said, several)
		}
	}
	t.Logf("%d scripts and classes", asked)
}

// lettersOf are at most fifty letters of table, from all over it.
func lettersOf(table *unicode.RangeTable) []rune {
	var all []rune
	rangetable.Visit(table, func(r rune) {
		if unicode.IsLetter(r) {
			all = append(all, r)
		}
	})
	step := len(all)/50 + 1

	var some []rune
	for i := 0; i < len(all); i += step {
		some = append(some, all[i])
	}

	return some
}

func countHaving(families []*installedFamily, r rune) int {
	having := 0
	for _, family := range families {
		if len(family.faces) > 0 && has(family, r) {
			having++
		}
	}

	return having
}

func has(family *installedFamily, r rune) bool {
	c := family.faces[0].coverage()

	return !skipped(family.name) && c.drawable && !c.pictures && c.has(r)
}

// saysOne reports whether a family with r is among those named for it beside a font of class.
func saysOne(idx *Installed, r rune, class fallbackClass) bool {
	return slices.ContainsFunc(preferred(r, localeNone, class), func(p preferredFamily) bool {
		family := idx.family(p.name)

		return family != nil && has(family, r)
	})
}

func TestArabicOnAMacIsInGeezaProBesideEveryFont(t *testing.T) {
	t.Parallel()
	on := preferredMacOn(true)

	for _, class := range []fallbackClass{classSans, classSerif, classMono} {
		assert.Equal(t, "Geeza Pro", on(tagArab, false, localeNone, class)[0].name)
	}
}

func TestTheMacNamesAFamilyBesideEachClassOfFont(t *testing.T) {
	t.Parallel()
	on := preferredMacOn(true)
	for _, c := range []struct{ script, sans, serif, mono string }{
		{"lao", "Lao Sangam MN", "Lao MN", "Lao Sangam MN"},
		{"khmr", "Khmer Sangam MN", "Khmer MN", "Khmer Sangam MN"},
		{"mymr", "Noto Sans Myanmar", "Noto Serif Myanmar", "Noto Sans Myanmar"},
		{"taml", "Tamil Sangam MN", "Tamil Sangam MN", "Tamil Sangam MN"},
		{"tibt", "Kailasa", "Kokonor", "Kailasa"},
		{"sinh", "Sinhala Sangam MN", "Sinhala MN", "Sinhala Sangam MN"},
		{"thai", "Thonburi", "Thonburi", "Ayuthaya"},
		{"hebr", "Lucida Grande", "Times New Roman", "Courier New"},
		{"deva", "Kohinoor Devanagari", "ITF Devanagari", "Kohinoor Devanagari"},
		{"yi", "Noto Sans Yi", "Songti SC", "Noto Sans Yi"},
	} {
		first := func(class fallbackClass) string {
			return on(shape.MakeTag(c.script), false, localeNone, class)[0].name
		}

		assert.Equal(t, c.sans, first(classSans), c.script)
		assert.Equal(t, c.serif, first(classSerif), c.script)
		assert.Equal(t, c.serif, first(classNamedSerif), c.script)
		assert.Equal(t, c.mono, first(classMono), c.script)
	}
}

func TestAFontStandsOnTheFirstFamilyTheMachineHasElseTheInitialOne(t *testing.T) {
	byGeneric(t, false)
	s := fallbackSet(t, true)
	require.NoError(t, s.Add("Georgia", 400, false, goregular.TTF))
	require.NoError(t, s.Add("Menlo", 400, false, goregular.TTF))
	in := func(families ...string) fallbackClass {
		return s.contextOf(computed.Font{Family: families, Size: 20, Weight: 400}).class
	}

	assert.Equal(t, classNamedSerif, in("nope", "Georgia", "sans-serif", "serif"))
	assert.Equal(t, classNamedSerifBeforeSerif, in("Georgia", "Go", "serif"))
	assert.Equal(t, classSansBeforeSerif, in("Go", "Serif", "sans-serif"))
	assert.Equal(t, classSans, in("Go", `"serif"`), "a family of that name")
	assert.Equal(t, classSans, in("Go", "Georgia"))
	assert.Equal(t, classMono, in("menlo"))
	assert.Equal(t, classMono, in("Menlo", "Georgia", "serif"), "whatever stands behind it")
	assert.Equal(t, classSans, in("Go", "Menlo", "monospace"))
	assert.Equal(t, classSans, in("nope"), "the initial family is ember's own")

	s.SetGenerics(Generics{Initial: []string{"Georgia"}})
	assert.Equal(t, classNamedSerif, in("nope"))
	assert.Equal(t, classNamedSerif, in())
}
