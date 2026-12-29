package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedeclaredReplacesItsDeclarationAndKeepsTheRest(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ from, want string }{
		{"", "width: 140px;"},
		{"color: red", "color: red; width: 140px;"},
		{"WIDTH: 3em; color: red;", "width: 140px; color: red;"},
		{`background: url("a;b.png"); width: 1px`, `background: url("a;b.png"); width: 140px;`},
		{"font-family: 'x;y'; min-width: 4px", "font-family: 'x;y'; min-width: 4px; width: 140px;"},
	} {
		text, written := htmlText{}.Redeclared(c.from, "width", "140px")

		assert.True(t, written)
		assert.Equal(t, c.want, text, "from %q", c.from)
	}
}
