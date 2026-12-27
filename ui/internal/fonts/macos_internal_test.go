package fonts

import (
	"testing"

	"github.com/stretchr/testify/assert"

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
