package css_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

// writtenSheet is a sheet of many rules as a page's are, after a comment that says nothing
// of how close its tokens stand.
func writtenSheet() string {
	const (
		notice = "/* A library of components, under a licence that takes a few lines to say. */\n"
		rule   = `.card > .title:hover, #menu [type="text"] { margin: 0 auto 1.5rem; color: var(--ink); content: "—" }` + "\n"
	)

	return strings.Repeat(notice, 10) + strings.Repeat(rule, 2000)
}

// A page reads hundreds of kilobytes of sheets while it loads: their tokens are made once,
// and their names are parts of the sheet's text.
func TestTheTokensOfASheetAreMadeOnce(t *testing.T) {
	const (
		bytesAToken = 150 // 80 of its own, room for a few more, and the list before it grew
		few         = 10
	)
	src := writtenSheet()
	tokens := uint64(len(css.Tokenize(src)))

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	css.Tokenize(src)
	runtime.ReadMemStats(&after)

	assert.LessOrEqual(t, (after.TotalAlloc-before.TotalAlloc)/tokens, uint64(bytesAToken))
	assert.LessOrEqual(t, testing.AllocsPerRun(3, func() { css.Tokenize(src) }), float64(few))
}

// A font inside a sheet is one token, however long: it says nothing of those to come.
func TestALongTokenMakesNoRoomForOthers(t *testing.T) {
	const megabytes = 4 << 20
	short := strings.Repeat(".a { color: red }\n", 60)
	for name, src := range map[string]string{
		"a font":    short + "@font-face { src: url(data:font/woff2;base64," + strings.Repeat("A", megabytes) + ") }",
		"a comment": short + "/*" + strings.Repeat("A", megabytes) + "*/",
	} {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		css.Tokenize(src)
		runtime.ReadMemStats(&after)

		assert.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(1<<20), name)
	}
}

func TestATextIsReadTheSameWithAnEscapeInIt(t *testing.T) {
	t.Parallel()
	for src, want := range map[string]string{
		`name`:                `name`,
		`n\61 me`:             `name`,
		`\6e ame`:             `name`,
		"n\xffme":             "n\uFFFDme",
		"n\xff\xffme":         "n\uFFFD\uFFFDme",
		"n\x00me":             "n\uFFFDme",
		`"a text"`:            `a text`,
		`"a \"text\""`:        `a "text"`,
		"'a \\\ntext'":        `a text`,
		`"a text`:             `a text`,
		`"a text\`:            `a text`,
		"\"a t\xffxt\"":       "a t\uFFFDxt",
		`url( a.png )`:        `a.png`,
		`url(a\.png)`:         `a.png`,
		`url(a.png`:           `a.png`,
		"url(\xff.png)":       "\uFFFD.png",
		`url(日本.png)`:         `日本.png`,
		`url(a.png` + "\t\n)": `a.png`,
	} {
		assert.Equal(t, want, css.Tokenize(src)[0].Text, "%q", src)
	}
}
