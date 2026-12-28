package fonts

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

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
	assert.Empty(t, on(coptic, false, localeNone, classSans))
}

func TestAFontStandsOnTheFirstFamilyTheMachineHasElseTheInitialOne(t *testing.T) {
	s := fallbackSet(t, true)
	require.NoError(t, s.Add("Georgia", 400, false, goregular.TTF))
	in := func(families ...string) fallbackClass {
		return s.contextOf(computed.Font{Family: families, Size: 20, Weight: 400}).class
	}

	assert.Equal(t, classNamedSerif, in("nope", "Georgia", "sans-serif", "serif"))
	assert.Equal(t, classNamedSerifBeforeSerif, in("Georgia", "Go", "serif"))
	assert.Equal(t, classSansBeforeSerif, in("Go", "Serif", "sans-serif"))
	assert.Equal(t, classSans, in("Go", `"serif"`), "a family of that name")
	assert.Equal(t, classSans, in("Go", "Georgia"))
	assert.Equal(t, classSans, in("nope"), "the initial family is ember's own")

	s.SetGenerics(Generics{Initial: []string{"Georgia"}})
	assert.Equal(t, classNamedSerif, in("nope"))
	assert.Equal(t, classNamedSerif, in())
}
