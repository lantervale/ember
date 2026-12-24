package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

func TestAKeywordIsReadInAnyCaseAndWrittenAsItsWord(t *testing.T) {
	t.Parallel()
	words := map[string]computed.BoxSizing{"border-box": computed.BorderBox, "content-box": computed.ContentBox}
	l := keywords(words)

	value, ok := l.read([]Component{word("Border-Box")})
	require.True(t, ok)
	assert.Equal(t, computed.BorderBox, value)
	assert.Equal(t, "border-box", l.write(value))

	p := l.prop()
	assert.Equal(t, "border-box", p.write(value), "the table writes as the language")
	assert.NotNil(t, p.late)
}

// The table's write is held to its read: a text that does not read back as
// the value it was written from is no text, and so is a value of another
// type.
func TestATableEntryWritesOnlyWhatReadsBackAsItself(t *testing.T) {
	t.Parallel()
	read := func(v []Component) (int, bool) {
		if len(v) == 0 || v[0].Kind != Number {
			return 0, false
		}

		return int(v[0].Num), true
	}
	halved := func(n int) string { return decimal(float32(n) / 2) }
	honest := reads(read).writtenAs(func(n int) string { return decimal(float32(n)) })

	assert.Equal(t, "4", honest.writeAny()(4), "a text that reads back as the value")
	assert.Equal(t, "", reads(read).writtenAs(halved).writeAny()(4), "a text that reads back as another value")
	assert.Equal(t, "", honest.writeAny()("4"), "a value of another type")
	assert.Equal(t, "", reads(read).writtenAs(func(int) string { return "" }).writeAny()(4), "a value with no text")
}

func TestTheTableReadsAsTheLanguageDoes(t *testing.T) {
	t.Parallel()
	read := func(v []Component) (int, bool) { return len(v), len(v) > 1 }
	p := reads(read).prop()

	value, ok := p.read([]Component{{}, {}, {}})
	assert.True(t, ok)
	assert.Equal(t, 3, value)

	value, ok = p.read([]Component{{}})
	assert.False(t, ok)
	assert.Equal(t, 1, value, "what reads as nothing keeps its value, which the engine places all the same")
}

// A value is written while it moves by its language, or by its type where
// the type alone says how.
func TestAMovingValueIsWrittenByTheLanguage(t *testing.T) {
	t.Parallel()
	read := func(v []Component) (int, bool) { return len(v), true }
	tens := reads(read).movingAs(func(value any) string {
		n, _ := value.(int)

		return decimal(float32(n) * 10)
	})
	assert.Equal(t, "30", tens.prop().moving(3), "written as its language says")
	assert.Empty(t, reads(read).prop().moving(3), "an int alone says nothing")

	assert.Equal(t, "12px", lengthLanguage().prop().moving(computed.Px(12)), "a length is written as one by its type")

	words := map[string]computed.BoxSizing{"border-box": computed.BorderBox, "content-box": computed.ContentBox}
	assert.Equal(t, "content-box", keywords(words).prop().moving(computed.ContentBox), "a keyword as its one word")
}
