package fonts

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// namesUpTo are the names of the families before and with last.
func namesUpTo(listed []preferredFamily, last string) []string {
	var names []string
	for _, family := range listed {
		names = append(names, family.name)
		if family.name == last {
			break
		}
	}

	return names
}

func TestTheMacPicksTheFaceOfASignByItsBlock(t *testing.T) {
	t.Parallel()
	on := preferredOn(goosDarwin)
	for _, c := range []struct {
		name  string
		sign  rune
		class fallbackClass
		want  []string
	}{
		{"mathematics", '∀', classSans, []string{"Helvetica", "Lucida Grande", "Apple Symbols"}},
		{"mathematics, serif", '∀', classSerif, []string{"Times", "Times New Roman", "Apple Symbols"}},
		{"a dingbat", '✂', classSans, []string{"Helvetica", "Lucida Grande", "Zapf Dingbats"}},
		{"a dingbat, serif", '✓', classSerif, []string{"Times", "Times New Roman", "Zapf Dingbats"}},
		{"a ballot box", '☑', classSans, []string{"Helvetica", "Lucida Grande", "Apple Symbols"}},
		{"a shape", '◆', classSans, []string{"Helvetica", "Lucida Grande", "Hiragino Sans"}},
		{"a shape, serif", '◆', classNamedSerif, []string{"Times", "Times New Roman", "Lucida Grande", "Songti SC"}},
		{"a box, monospaced", '─', classMono, []string{"Menlo"}},
		{"braille", '⠿', classSerif, []string{"Apple Braille"}},
	} {
		got := namesUpTo(on(c.sign, localeNone, c.class), c.want[len(c.want)-1])

		assert.Equal(t, c.want, got, c.name)
	}
}

func TestALetterAndASharedSignKeepTheirOwnFamiliesOnAMac(t *testing.T) {
	t.Parallel()
	on := preferredOn(goosDarwin)
	letters := byScript(preferredMacOn(kanaInPingFang))

	for _, r := range "Ωא漢。〒㈱ᾳ" {
		assert.Equal(t, letters(r, localeNone, classSans), on(r, localeNone, classSans), "%c", r)
	}
}
