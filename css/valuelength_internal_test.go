package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A value's written length is that of the text it is written back as, at any
// depth of its brackets.
func TestTheWrittenLengthIsTheTextsOwn(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		`1px solid red`,
		`calc(1px + (2em * 3)) , 50% / 12`,
		`"a string" 'another'`,
		`url(a.png) #fff @layer`,
		`{ a: b; c: [d e] }`,
		`f() g(h(i, j), k)`,
		``,
	} {
		value := parsedVar(text)

		assert.Equal(t, len(join(value)), writtenLength(value), text)
	}
}
